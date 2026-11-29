package bootstrap

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"strings"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/docker"
	"github.com/egeominotti/ometsuke/internal/adapter/replay"
	"github.com/egeominotti/ometsuke/internal/adapter/tetragon"
	"github.com/egeominotti/ometsuke/internal/app/agent"
	"github.com/egeominotti/ometsuke/internal/app/ingest"
	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

// source is where the events come from: the recording -replay names, or
// the live agent, from -tetragon, from the socket an earlier Connect kept,
// or none until the first run connects.
type source struct {
	cfg Config
	rec *replay.Replay // nil for the live agent
}

// openSource opens the recording, if there is one. It runs before the data
// directory and the store exist, so a bad recording leaves nothing behind.
func openSource(cfg Config, log *slog.Logger) (*source, error) {
	if cfg.Replay == "" {
		return &source{cfg: cfg}, nil
	}
	rec, err := replay.Open(cfg.Replay, replay.Options{Speed: cfg.ReplaySpeed, Logger: log})
	if err != nil {
		return nil, fmt.Errorf("open replay: %w", err)
	}
	return &source{cfg: cfg, rec: rec}, nil
}

// wired is the source joined to the store and the live hub.
type wired struct {
	// agent answers the API about the connection: replay while replaying.
	agent *agent.Supervisor
	// run is what supervise runs beside the server: ingest of the recording,
	// or the supervisor, which keeps the agent connected until ctx ends.
	run func(ctx context.Context) error
	// finished is called when run ends without an error, which only a
	// replay does.
	finished func()
	// dockerAvailable is captured once, when the directory adapter is selected.
	dockerAvailable bool
	// changes inspects container overlay diffs against base OCI images when Docker is enabled.
	changes port.ContainerChanges
}

// wire builds what reads src into store and publishes to pub. connected,
// when set, runs on each new connection of the live agent, once it is
// connected and before its stream opens.
func (src *source) wire(store port.UnitOfWork, pub port.Publisher, log *slog.Logger, connected func(context.Context, port.Agent)) wired {
	if src.rec != nil {
		ingestor := ingest.New(src.rec, src.rec, store, pub, ingest.Config{}, log)
		return wired{
			agent: agent.New(nil, store, nil, time.Now, agent.Options{Replaying: true}, log),
			run:   ingestor.Run,
			finished: func() {
				log.Info("replay finished", "stored", ingestor.Stored(), "skipped", src.rec.Skipped())
			},
		}
	}
	// Each connection gets its own ingest, which stores what it read before
	// the next connection opens. Tetragon resends nothing on a new stream,
	// and an entry stored already is not stored again (EntryRepository.Add).
	// The connections share one container directory, and so its cache.
	containers, dockerAvailable := containerDirectory(src.cfg, log)
	var changes port.ContainerChanges
	if ch, ok := containers.(port.ContainerChanges); ok {
		changes = ch
	}
	run := func(ctx context.Context, a port.Agent) error {
		return ingest.New(a, containers, store, pub, ingest.Config{}, log).Run(ctx)
	}
	o := agent.Options{Socket: src.cfg.Tetragon, Filter: src.cfg.TetragonFilter, Operator: src.cfg.Operator}
	o.OnConnect = connected
	sup := agent.New(tetragon.Dialer{Filter: src.cfg.TetragonFilter, Log: log}, store, run, time.Now, o, log)
	return wired{agent: sup, run: func(ctx context.Context) error {
		err := sup.Run(ctx)
		if errors.Is(err, tetragon.ErrRefused) {
			return fmt.Errorf("Tetragon refused the event filter (-tetragon-filter); correct it and start Ometsuke again: %w", err)
		}
		return err
	}, finished: func() {}, dockerAvailable: dockerAvailable, changes: changes}
}

// containerDirectory names the live agent's containers: Docker does, when
// -docker names a socket that exists; otherwise none is named, and one log
// line says why.
func containerDirectory(cfg Config, log *slog.Logger) (port.ContainerDirectory, bool) {
	if cfg.Docker == "" || cfg.Docker == "off" {
		log.Info("container names are off", "why", "-docker is off")
		return noContainers{}, false
	}
	path := strings.TrimPrefix(cfg.Docker, "unix://")
	info, err := os.Stat(path)
	if err != nil {
		why := fmt.Sprintf("the Docker socket at %s cannot be read: %v", path, err)
		if errors.Is(err, fs.ErrNotExist) {
			why = "no Docker socket at " + path + "; start Docker, or set -docker off"
		}
		log.Info("container names are off", "why", why)
		return noContainers{}, false
	}
	if info.Mode()&os.ModeSocket == 0 {
		log.Info("container names are off", "why", "not a Docker socket at "+path)
		return noContainers{}, false
	}
	return docker.New(cfg.Docker, log), true
}

// noContainers is the container directory of the live agent without
// Docker: it knows none.
type noContainers struct{}

func (noContainers) Lookup(_ context.Context, id ledger.ContainerID) (ledger.Container, error) {
	return ledger.Container{}, fmt.Errorf("container %q: %w", id, errs.ErrNotFound)
}
