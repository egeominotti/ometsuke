package bootstrap

import (
	"context"
	"crypto/rand"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/alertdelivery"
	curatedcatalog "github.com/egeominotti/ometsuke/internal/adapter/catalog"
	"github.com/egeominotti/ometsuke/internal/adapter/hostinfo"
	"github.com/egeominotti/ometsuke/internal/adapter/httpapi"
	"github.com/egeominotti/ometsuke/internal/adapter/mcp"
	"github.com/egeominotti/ometsuke/internal/adapter/policyschema"
	"github.com/egeominotti/ometsuke/internal/adapter/web"
	"github.com/egeominotti/ometsuke/internal/adapter/webhook"
	"github.com/egeominotti/ometsuke/internal/app/alerts"
	"github.com/egeominotti/ometsuke/internal/app/assist"
	"github.com/egeominotti/ometsuke/internal/app/audits"
	"github.com/egeominotti/ometsuke/internal/app/cases"
	"github.com/egeominotti/ometsuke/internal/app/healths"
	"github.com/egeominotti/ometsuke/internal/app/ingest"
	"github.com/egeominotti/ometsuke/internal/app/live"
	"github.com/egeominotti/ometsuke/internal/app/policies"
	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/app/proposals"
	"github.com/egeominotti/ometsuke/internal/app/view"
	domainfleet "github.com/egeominotti/ometsuke/internal/domain/fleet"
)

const (
	// shutdownGrace is how long in-flight requests get to finish once the
	// server shuts down; what is still open then is closed. It is kept short
	// because net/http treats a connection that was opened but never sent a
	// request as busy for 5 seconds, which would hold a graceful shutdown for
	// that long.
	shutdownGrace     = 2 * time.Second
	readHeaderTimeout = 5 * time.Second
	// hubBuffer is how many entries each live viewer may fall behind before
	// it is reset. Ingest publishes a stored batch in one tight loop, so a
	// viewer that reads normally must hold several whole batches.
	hubBuffer = 4 * ingest.DefaultBatchSize
)

// Run listens on cfg.Listen and serves until ctx ends or a component fails.
// The console's one-time link goes to the configured private file or to link.
func Run(ctx context.Context, cfg Config, log *slog.Logger, link io.Writer) error {
	if err := validateListenWithAuth(cfg.Listen, cfg.Auth); err != nil {
		return err
	}
	ln, err := net.Listen("tcp", cfg.Listen)
	if err != nil {
		return fmt.Errorf("listen: %w", err)
	}
	ln, err = wrapTLS(ln, cfg.Auth)
	if err != nil {
		_ = ln.Close()
		return err
	}
	return Serve(ctx, cfg, ln, log, link)
}

// Serve wires the adapters and use cases and serves the API and the console
// on ln, which must be bound to a loopback address. It opens the recording,
// if -replay names one, before it creates the data directory and the store,
// so a bad recording leaves nothing behind, and refuses a data directory
// another ometsuke holds. It logs "listening" only once it is about to
// serve. While serving it ingests the recording, and keeps serving after it
// ends, or keeps the live agent connected (wire_source.go): from -tetragon,
// from the socket an earlier connect kept, or from the first run screen.
// Both stop when ctx ends. Serve returns nil once ctx has ended and the server
// and ingest have stopped, or the error of the component that failed. The
// store is closed last, and ln is closed on every return. Once listening, it
// delivers the console URL through the configured operator channel. In
// standard-error mode a nil link suppresses delivery.
func Serve(ctx context.Context, cfg Config, ln net.Listener, log *slog.Logger, link io.Writer) (err error) {
	defer ln.Close()
	if !cfg.Auth.Enabled() {
		if err := boundToLoopback(ln.Addr()); err != nil {
			return err
		}
	}
	src, err := openSource(cfg, log)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(cfg.DataDir, 0o700); err != nil {
		return fmt.Errorf("create data directory: %w", err)
	}
	if cfg.PrivateOperatorLink {
		if err := requirePrivateDataDir(cfg.DataDir); err != nil {
			return err
		}
	}
	unlock, err := lockDataDir(cfg.DataDir)
	if err != nil {
		return err
	}
	defer unlock()
	store, closeStore, err := openDaemonLedger(cfg.DataDir, log)
	if err != nil {
		return fmt.Errorf("open store: %w", err)
	}
	defer func() {
		if cerr := closeStore(); cerr != nil && err == nil {
			err = fmt.Errorf("close store: %w", cerr)
		}
	}()
	if cfg.Demo {
		if err := seedDemoEgress(ctx, store, time.Now().UTC()); err != nil {
			return fmt.Errorf("prepare demo firewall records: %w", err)
		}
	}

	providers, err := openProviderStore(ctx, cfg, store)
	if err != nil {
		return err
	}
	cfg = providers.config()
	decisions, err := wireDecide(cfg, store, log)
	if err != nil {
		return err
	}
	if err := decisions.meter.RecoverCalls(ctx); err != nil {
		return err
	}
	egressService, err := wireEgress(cfg, store)
	if err != nil {
		return err
	}
	alertService := alerts.New(store, webhook.New(), cfg.Operator, log)
	channelSender := alertdelivery.New()
	if cfg.DevelopmentTelegramLoopback != "" {
		channelSender, err = alertdelivery.NewWithTelegramLoopback(cfg.DevelopmentTelegramLoopback)
		if err != nil {
			return err
		}
	}
	alertService.SetChannelSender(channelSender)
	hub := live.NewHub(hubBuffer)
	// The sampler takes a new connection's baseline at once; health is set
	// before the supervisor runs, so the hook always finds it.
	var health *healths.Service
	var policyService *policies.Service
	observations := new(policies.AutonomyFeed)
	publisher := decisionPublisher{live: hub, eval: decisions.evaluation}
	if src.rec == nil {
		publisher.scoped = observations
	}
	watchedPub := newWatchlistPublisher(publisher, store, log)
	events := src.wire(store, watchedPub, log, func(ctx context.Context, a port.Agent) {
		health.Wake()
		policyService.Reconcile(ctx, a)
	})
	decisions.evaluation.SetContainerChanges(events.changes)
	policyService = policies.New(events.agent.Agent, policyschema.New(), store, time.Now, policies.Options{Operator: cfg.Operator, Dir: cfg.PoliciesDir, Connection: events.agent.State}, log)
	delegated := policies.NewAutonomy(policyService, observations, func(ctx context.Context) (assist.AutonomousAssessment, error) {
		return assist.AssessAutonomous(ctx, decisions.cases)
	})
	if err := policyService.Import(ctx); err != nil {
		return err
	}
	viewer := view.New(store)
	desk := cases.NewDesk(decisions.cases, decisions.graphs, decisions.configured)
	decisions.evaluation.SetOnGraphSaved(desk.ReplaceGraph)
	settings := wireSettings(providers, ln.Addr().String(), events, decisions)
	providers.prepare = decisions.providerChange(desk, log)
	health, err = wireHealth(cfg, events.agent, store, viewer, policyService.Enforcing, log, desk.Status)
	if err != nil {
		return err
	}
	run := events.run
	if src.rec == nil {
		run = alongside(events.run, health.Run, log)
	}
	// Each start issues a fresh mutation token through one operator channel.
	token := rand.Text()
	audit := audits.New(store)
	proposalSvc := proposals.New(store, policyschema.New(), time.Now)
	catalog := policies.Console{Service: policyService}
	fleetWire, err := wireFleet(cfg, store, watchedPub)
	if err != nil {
		return err
	}
	curatedCatalog, err := curatedcatalog.Load()
	if err != nil {
		return fmt.Errorf("load curated catalog: %w", err)
	}
	var agentTools http.Handler
	if cfg.MCP {
		agentTools = mcp.Handler(mcp.Uses{
			Viewer: viewer, Policies: catalog, Desk: desk, Health: health, Audit: audit, Proposals: proposalSvc,
			KernelLive: hostinfo.ReadKernelLive, LiveSockets: hostinfo.ReadLiveSockets,
			MemoryScan: hostinfo.ScanHostMemory, MemoryProc: hostinfo.ReadProcessMemory,
			ForensicsSweep: hostinfo.RunForensicsSweep, Posture: hostinfo.ReadPosture,
			AuditVerify: store.VerifyAuditChain, LatestSweep: store.LatestDFIRSnapshot, FIM: hostinfo.ReadBinaryFIM,
			FleetNodes: func(ctx context.Context, q domainfleet.NodeQuery) (domainfleet.NodePage, error) {
				return fleetWire.svc.QueryNodesPage(ctx, q, fleetWire.broker.OnlineTunnels())
			},
			FleetRPC:     fleetWire.broker.Call,
			FourEyesList: store.ListFourEyesApprovals,
			GitOpsSpecs:  gitOpsSpecsFromCatalog(curatedCatalog),
		}, cfg.BuildVersion, log)
	}
	authn, err := wireAuth(cfg.Auth)
	if err != nil {
		return fmt.Errorf("configure auth: %w", err)
	}
	signSeed := signingSeedOrDefault(cfg.Enterprise.SigningKey, fleetWire.ed25519Seed)
	wormUp, wormHTTP := wireWORMPusher(cfg.Enterprise)
	srv := newServer(func(shutdown <-chan struct{}) http.Handler {
		if fleetWire.broker != nil {
			go func() {
				<-shutdown
				fleetWire.broker.Shutdown()
			}()
		}
		return httpapi.New(httpapi.Deps{
			Egress: egressService, EgressSource: egressSource(cfg), Alerts: alertService, Autonomy: delegated, Usage: decisions.meter, Protection: policyService, Assistant: wireAssistant(store, providers, events, decisions, policyService, delegated, alertService),
			Viewer: viewer, Feed: hub, Agent: events.agent, Health: health, Audit: audit, Policies: catalog, Proposals: proposalSvc, MCP: agentTools,
			Desk: desk, Graphs: decisions.evaluation, Settings: settings, Providers: providers,
			Shutdown: shutdown, Log: log, Console: web.Handler(), Token: token,
			Auth: authn, AllowedHosts: splitCSV(cfg.Auth.AllowedHosts),
			Fleet: fleetWire.handler, FleetService: fleetWire.svc, FleetPQ: fleetWire.pq, FleetBroker: fleetWire.broker, SSHDeploy: fleetWire.sshDeploy, AllowSSHDeploy: cfg.Enterprise.AllowSSHDeploy, HubPublicURL: cfg.Enterprise.HubPublicURL, FleetAudit: fleetWire.auditFn, Actions: wireActions(cfg, store),
			Catalog: curatedCatalog, Posture: hostinfo.ReadPosture, Allowlist: policyschema.AddBinaryAllowlist, KernelLive: hostinfo.ReadKernelLive, LiveSockets: hostinfo.ReadLiveSockets, MemoryScan: hostinfo.ScanHostMemory, MemoryProc: hostinfo.ReadProcessMemory, ForensicsSweep: hostinfo.RunForensicsSweep, Enterprise: store, FIM: hostinfo.ReadBinaryFIM, SigningSeed: signSeed, ExposeMetrics: cfg.Enterprise.ExposeMetrics, RequireFourEyes: cfg.Enterprise.RequireFourEyes, WORMPusher: wormHTTP, Operator: cfg.Operator,
		})
	})
	scheme := "http"
	if cfg.Auth.TLSCert != "" {
		scheme = "https"
	}
	operatorURL := fmt.Sprintf("%s://%s/#k=%s", scheme, ln.Addr(), token)
	if cfg.PrivateOperatorLink {
		removeLink, err := publishOperatorLink(cfg.DataDir, operatorURL)
		if err != nil {
			return fmt.Errorf("publish private operator link: %w", err)
		}
		defer removeLink()
		log.Info("console link saved", "file", filepath.Join(cfg.DataDir, operatorLinkName))
	} else if link != nil {
		if _, err := fmt.Fprintln(link, "Open the console:", operatorURL); err != nil {
			return fmt.Errorf("print operator link: %w", err)
		}
		log.Info("console link printed", "to", "standard error")
	}
	log.Info("listening", "addr", ln.Addr().String())
	// Replay can finish while its due evaluations still wait to settle.
	// Keep evaluating until the HTTP server stops, then join before closing the store.
	workerCtx, stopWorkers := context.WithCancel(ctx)
	var workers sync.WaitGroup
	workers.Go(func() { alertService.Run(workerCtx) })
	workers.Go(func() { egressService.Run(workerCtx) })
	workers.Go(func() { runEgressJournal(workerCtx, cfg, egressService) })
	workers.Go(func() { decisions.meter.RunRetention(workerCtx) })
	workers.Go(func() { policyService.RunProtection(workerCtx) })
	workers.Go(func() { delegated.Run(workerCtx) })
	workers.Go(func() { watchedPub.Run(workerCtx) })
	workers.Go(func() { runDFIRScheduler(workerCtx, cfg.Enterprise.DFIRInterval, store, log) })
	workers.Go(func() { runRetentionLoop(workerCtx, cfg.Enterprise.RetentionDays, store, log) })
	if wormUp != nil && cfg.Enterprise.WORMS3Interval > 0 {
		workers.Go(func() {
			wormUp.RunScheduler(workerCtx, cfg.Enterprise.WORMS3Interval, func(c context.Context) ([]byte, error) {
				st := wormUp.Status()
				return buildScheduledWORMArchive(c, audit, store, signSeed, st.LockMode, st.RetentionDays)
			}, log)
		})
	}
	workers.Go(func() {
		if err := decisions.evaluation.Run(workerCtx); err != nil && workerCtx.Err() == nil {
			log.Error("graph evaluations stopped", "err", err)
		}
	})
	workers.Go(func() {
		if err := decisions.cases.Run(workerCtx); err != nil && workerCtx.Err() == nil {
			log.Error("explanation workers stopped", "err", err)
		}
	})
	defer func() { stopWorkers(); workers.Wait(); fleetWire.closeSSH() }()
	return supervise(ctx, srv, ln, run, events.finished, log)
}

// boundToLoopback refuses a listener address that is not a loopback IP. The
// configured address was checked already, but a name such as localhost can
// resolve to anything.
func boundToLoopback(addr net.Addr) error {
	if tcp, ok := addr.(*net.TCPAddr); ok && tcp.IP.IsLoopback() {
		return nil
	}
	return fmt.Errorf("the listener is bound to %s, which is not loopback", addr)
}
