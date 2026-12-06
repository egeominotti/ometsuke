package bootstrap

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/cri"
	"github.com/egeominotti/ometsuke/internal/adapter/fleethttp"
	"github.com/egeominotti/ometsuke/internal/adapter/httpapi"
	"github.com/egeominotti/ometsuke/internal/adapter/response"
	"github.com/egeominotti/ometsuke/internal/adapter/sqlite"
	"github.com/egeominotti/ometsuke/internal/adapter/sshdeploy"
	"github.com/egeominotti/ometsuke/internal/app/actions"
	appfleet "github.com/egeominotti/ometsuke/internal/app/fleet"
	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/audit"
	domainfleet "github.com/egeominotti/ometsuke/internal/domain/fleet"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
	"github.com/egeominotti/ometsuke/internal/domain/pqc"
)

type fleetEntrySink struct {
	store *sqlite.Store
	pub   port.Publisher
}

func (s fleetEntrySink) RecordBatch(ctx context.Context, entries []ledger.Entry) error {
	var stored []ledger.Entry
	err := s.store.Do(ctx, func(r port.Repos) error {
		for _, e := range entries {
			inserted, err := r.Entries().Add(ctx, e)
			if err != nil {
				return err
			}
			if inserted {
				stored = append(stored, e)
			}
		}
		if procs := ledger.ProcessUpdates(entries); len(procs) > 0 {
			if err := r.Processes().Upsert(ctx, procs); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	for _, e := range stored {
		s.pub.Publish(e)
	}
	return nil
}

func (s fleetEntrySink) RecordContainers(ctx context.Context, nodeID string, containers []domainfleet.ContainerMeta) error {
	for _, c := range containers {
		if err := s.store.UpsertRemoteContainer(ctx, nodeID, c); err != nil {
			return err
		}
	}
	return nil
}

type fleetWiring struct {
	svc         *appfleet.Service
	handler     http.Handler
	pq          *appfleet.HubSecurity
	broker      *appfleet.Broker
	sshDeploy   httpapi.SSHDeployer
	closeSSH    func()
	auditFn     func(ctx context.Context, rec audit.Record)
	ed25519Seed []byte
}

type sshDeployAdapter struct{ r *sshdeploy.Runner }

func (a sshDeployAdapter) StartJob(ctx context.Context, targets []string, jumpHost, privateKey, installURL, extraArgs, sealedBy, reason string) (any, error) {
	return a.r.Start(ctx, sshdeploy.JobRequest{
		Targets:    targets,
		JumpHost:   jumpHost,
		PrivateKey: privateKey,
		InstallURL: installURL,
		ExtraArgs:  extraArgs,
		SealedBy:   sealedBy,
		Reason:     reason,
	})
}

func (a sshDeployAdapter) GetJob(id string) (any, bool) { return a.r.Get(id) }

func wireFleet(cfg Config, store *sqlite.Store, pub port.Publisher) (fleetWiring, error) {
	hubID, err := loadOrCreateHubPQIdentity(cfg.DataDir)
	if err != nil {
		return fleetWiring{}, fmt.Errorf("init fleet post-quantum hub identity: %w", err)
	}
	broker := appfleet.NewBroker(15 * time.Second)
	pqSec := appfleet.NewHubSecurity(hubID, store, broker, time.Now)
	svc := appfleet.New(store, fleetEntrySink{store: store, pub: pub}, time.Now)
	h := fleethttp.New(svc, cfg.FleetNodeToken.Reveal(), cfg.Operator)
	h.SetForensicsStore(store)
	h.SetPostQuantum(pqSec, broker, cfg.Enterprise.AgentBinDir)
	h.SetEnrollAuditHook(func(ctx context.Context, nodeID domainfleet.NodeID, hostname, tlsKex string) {
		detail := pqc.SuiteCompositeV1
		if tlsKex != "" {
			detail += " · " + tlsKex
		}
		_ = store.Do(ctx, func(r port.Repos) error {
			_, err := r.Audit().Append(ctx, audit.ByOmetsuke(time.Now().UTC(), audit.ActFleetEnroll, string(nodeID), detail, "Enrolled "+hostname))
			return err
		})
	})
	var defaultSeed []byte
	if seeds, serr := hubID.Seeds(); serr == nil {
		if raw, derr := base64.RawURLEncoding.DecodeString(seeds.Ed25519); derr == nil {
			defaultSeed = raw
		}
	}
	sshRunner := sshdeploy.NewRunner(nil)
	return fleetWiring{
		svc:         svc,
		handler:     h,
		pq:          pqSec,
		broker:      broker,
		sshDeploy:   sshDeployAdapter{r: sshRunner},
		closeSSH:    sshRunner.Close,
		ed25519Seed: defaultSeed,
		auditFn: func(ctx context.Context, rec audit.Record) {
			_ = store.Do(ctx, func(r port.Repos) error {
				_, err := r.Audit().Append(ctx, rec)
				return err
			})
		},
	}, nil
}

func loadOrCreateHubPQIdentity(dataDir string) (*pqc.Identity, error) {
	if dataDir == "" {
		return pqc.GenerateIdentity()
	}
	path := filepath.Join(dataDir, "fleet-hub.key")
	info, err := os.Stat(path)
	if err == nil {
		if info.Mode().Perm()&0o077 != 0 {
			return nil, fmt.Errorf("hub PQ key %s has insecure permissions %o; run chmod 600", path, info.Mode().Perm())
		}
		raw, rerr := os.ReadFile(path)
		if rerr != nil {
			return nil, fmt.Errorf("read hub PQ key %s: %w", path, rerr)
		}
		var seeds pqc.IdentitySeeds
		if jerr := json.Unmarshal(raw, &seeds); jerr != nil {
			return nil, fmt.Errorf("parse hub PQ key %s: %w", path, jerr)
		}
		return pqc.IdentityFromSeeds(seeds)
	}
	if !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("stat hub PQ key %s: %w", path, err)
	}
	id, err := pqc.GenerateIdentity()
	if err != nil {
		return nil, err
	}
	seeds, err := id.Seeds()
	if err != nil {
		return nil, err
	}
	raw, err := json.MarshalIndent(seeds, "", "  ")
	if err != nil {
		return nil, err
	}
	f, err := os.CreateTemp(dataDir, ".fleet-hub-*.key.tmp")
	if err != nil {
		return nil, err
	}
	tmp := f.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmp)
		}
	}()
	if err := f.Chmod(0o600); err != nil {
		_ = f.Close()
		return nil, err
	}
	if _, err := f.Write(raw); err != nil {
		_ = f.Close()
		return nil, err
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		return nil, err
	}
	if err := f.Close(); err != nil {
		return nil, err
	}
	if err := os.Rename(tmp, path); err != nil {
		return nil, err
	}
	cleanup = false
	return id, nil
}

func wireActions(cfg Config, store *sqlite.Store) *actions.Service {
	dockerSock := ""
	if cfg.Docker != "" && cfg.Docker != "off" {
		rawPath := strings.TrimPrefix(cfg.Docker, "unix://")
		if fi, err := os.Stat(rawPath); err == nil && fi.Mode()&os.ModeSocket != 0 {
			dockerSock = cfg.Docker
		}
	}
	exec := response.New(dockerSock)
	if rt := cri.Detect(cfg.Enterprise.CRI); rt != nil {
		exec.SetCRIRuntime(rt)
	}
	return actions.New(exec, store, cfg.Operator, time.Now)
}
