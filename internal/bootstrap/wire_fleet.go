package bootstrap

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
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
		procs := make([]ledger.Process, 0, len(entries))
		for _, e := range entries {
			inserted, err := r.Entries().Add(ctx, e)
			if err != nil {
				return err
			}
			if inserted {
				stored = append(stored, e)
			}
			if e.Process.ExecID != "" {
				procs = append(procs, ledger.Process{
					ExecID:     e.Process.ExecID,
					Parent:     e.Process.Parent,
					PID:        e.Process.PID,
					UID:        e.Process.UID,
					Binary:     e.Process.Binary,
					Args:       e.Process.Args,
					Container:  e.Process.Container,
					InInitTree: e.Process.InInitTree,
					Started:    e.Process.Started,
				})
			}
		}
		if len(procs) > 0 {
			_ = r.Processes().Upsert(ctx, procs)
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
	return fleetWiring{
		svc:         svc,
		handler:     h,
		pq:          pqSec,
		broker:      broker,
		sshDeploy:   sshDeployAdapter{r: sshdeploy.NewRunner(nil)},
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
	if raw, err := os.ReadFile(path); err == nil {
		var seeds pqc.IdentitySeeds
		if err := json.Unmarshal(raw, &seeds); err == nil {
			if id, err := pqc.IdentityFromSeeds(seeds); err == nil {
				return id, nil
			}
		}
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
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		return nil, err
	}
	return id, nil
}

func wireActions(cfg Config, store *sqlite.Store) *actions.Service {
	exec := response.New(cfg.Docker)
	if rt := cri.Detect(cfg.Enterprise.CRI); rt != nil {
		exec.SetCRIRuntime(rt)
	}
	return actions.New(exec, store, cfg.Operator, time.Now)
}
