// Package replay serves recorded Tetragon JSON events as the application's
// event source and container directory, standing in for live Tetragon.
package replay

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"iter"
	"log/slog"
	"os"
	"sync/atomic"
	"time"

	"github.com/cilium/tetragon/api/v1/tetragon"
	"google.golang.org/protobuf/encoding/protojson"

	"github.com/egeominotti/ometsuke/internal/adapter/shared/tetragonmap"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

// Options configures a Replay. Speed 0 replays as fast as possible; a positive
// Speed scales the recorded gaps between events by 1/Speed. A nil Logger means
// slog.Default().
type Options struct {
	Speed  float64
	Logger *slog.Logger
}

// Replay reads a recording of Tetragon JSON events, one per line, and the
// container descriptions stored beside it. It implements port.EventSource and
// port.ContainerDirectory.
type Replay struct {
	path       string
	speed      float64
	log        *slog.Logger
	containers map[ledger.ContainerID]ledger.Container
	skipped    atomic.Int64
}

// Open prepares a replay of the recording at path. It fails if the recording
// is missing, or if <path>.containers.json exists but is malformed.
func Open(path string, o Options) (*Replay, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open recording: %w", err)
	}
	info, err := f.Stat()
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return nil, fmt.Errorf("open recording: %w", err)
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("open recording %s: not a regular file", path)
	}
	containers, err := loadContainers(path + ".containers.json")
	if err != nil {
		return nil, err
	}
	log := o.Logger
	if log == nil {
		log = slog.Default()
	}
	return &Replay{path: path, speed: o.Speed, log: log, containers: containers}, nil
}

// loadContainers reads the container descriptions; a missing file means none.
func loadContainers(path string) (map[ledger.ContainerID]ledger.Container, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read containers: %w", err)
	}
	var raw map[string]struct {
		Name  string `json:"name"`
		Image string `json:"image"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("parse containers %s: %w", path, err)
	}
	out := make(map[ledger.ContainerID]ledger.Container, len(raw))
	for id, c := range raw {
		out[ledger.ContainerID(id)] = ledger.Container{ID: ledger.ContainerID(id), Name: c.Name, Image: c.Image}
	}
	return out, nil
}

// Lookup returns the recorded container, or errs.ErrNotFound.
func (r *Replay) Lookup(_ context.Context, id ledger.ContainerID) (ledger.Container, error) {
	c, ok := r.containers[id]
	if !ok {
		return ledger.Container{}, fmt.Errorf("container %q: %w", id, errs.ErrNotFound)
	}
	return c, nil
}

// Skipped counts the lines, across all Events calls, that were too long, did
// not parse or were not process events. It is safe for concurrent use.
func (r *Replay) Skipped() int { return int(r.skipped.Load()) }

// Events replays the recording from its first line. The sequence ends without
// an error when ctx ends or the consumer stops; an I/O failure is yielded
// once and ends it.
func (r *Replay) Events(ctx context.Context) iter.Seq2[ledger.Entry, error] {
	return func(yield func(ledger.Entry, error) bool) {
		f, err := os.Open(r.path)
		if err != nil {
			yield(ledger.Entry{}, fmt.Errorf("open recording: %w", err))
			return
		}
		defer f.Close()
		r.stream(ctx, f, yield)
	}
}

// stream yields the entries read from src. A line that is too long, does
// not parse or is not a process event is skipped, counted and logged with
// its line number.
func (r *Replay) stream(ctx context.Context, src io.Reader, yield func(ledger.Entry, error) bool) {
	lines := newLineReader(src)
	skips := skipLog{log: r.log}
	defer skips.summarize()
	var prev time.Time
	for n := 1; ; n++ {
		if ctx.Err() != nil {
			return
		}
		line, err := lines.next()
		switch {
		case errors.Is(err, io.EOF):
			return
		case errors.Is(err, errLineTooLong):
			r.skipped.Add(1)
			skips.add(n, err)
			continue
		case err != nil:
			yield(ledger.Entry{}, fmt.Errorf("read recording: %w", err))
			return
		case len(line) == 0:
			continue
		}
		e, err := parse(line)
		if err != nil {
			r.skipped.Add(1)
			skips.add(n, err)
			continue
		}
		if !prev.IsZero() && !wait(ctx, r.gap(prev, e.At)) {
			return
		}
		prev = e.At
		if !yield(e, nil) {
			return
		}
	}
}

// parse decodes one line into an entry; it fails for a line that is not a
// process event.
func parse(line []byte) (ledger.Entry, error) {
	ev := &tetragon.GetEventsResponse{}
	if err := (protojson.UnmarshalOptions{DiscardUnknown: true}).Unmarshal(line, ev); err != nil {
		return ledger.Entry{}, err
	}
	return tetragonmap.Entry(ev)
}

// gap is the time to wait between two recorded entries at the configured speed.
func (r *Replay) gap(prev, at time.Time) time.Duration {
	if r.speed <= 0 {
		return 0
	}
	return max(0, time.Duration(float64(at.Sub(prev))/r.speed))
}

// wait sleeps for d and reports false if ctx ended first.
func wait(ctx context.Context, d time.Duration) bool {
	if d <= 0 {
		return true
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-t.C:
		return true
	}
}
