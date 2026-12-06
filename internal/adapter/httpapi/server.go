// Package httpapi serves the ledger over HTTP: the operations of
// api/openapi.yaml through the generated strict server, and the live stream
// of new entries as server-sent events. Every path outside /api goes to the
// console handler it is given, behind the same Host check and with the same
// security headers.
package httpapi

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/shared/apitypes"
	"github.com/egeominotti/ometsuke/internal/app"
	"github.com/egeominotti/ometsuke/internal/app/actions"
	"github.com/egeominotti/ometsuke/internal/app/alerts"
	"github.com/egeominotti/ometsuke/internal/app/assist"
	"github.com/egeominotti/ometsuke/internal/app/egresscontrol"
	appfleet "github.com/egeominotti/ometsuke/internal/app/fleet"
	"github.com/egeominotti/ometsuke/internal/app/policies"
	"github.com/egeominotti/ometsuke/internal/app/settings"
	"github.com/egeominotti/ometsuke/internal/app/spend"
	"github.com/egeominotti/ometsuke/internal/domain/audit"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	domainfleet "github.com/egeominotti/ometsuke/internal/domain/fleet"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

// Deps is everything the API serves. Each later task of the plan adds the
// field of its area; an operation whose field is nil answers
// errs.NotConfigured("Not built yet", …).
type Deps struct {
	EgressSource apitypes.EgressDataSource
	Egress       *egresscontrol.Service
	Alerts       *alerts.Service
	Usage        *spend.Meter
	Autonomy     *policies.Autonomy
	Protection   *policies.Service
	Assistant    *assist.Service
	Providers    settings.ProviderEditor
	// MCP serves the optional read-only agent tools on the loopback listener.
	MCP      http.Handler
	Desk     app.Desk
	Graphs   app.Graphs
	Settings app.Settings
	Viewer   app.Viewer
	Feed     app.Feed
	// Agent is the connection to Tetragon: getAgent and connectAgent.
	Agent app.AgentControl
	// Health is how the connection to Tetragon is doing: getStatus,
	// getHealth and getHealthOverview.
	Health app.Health
	// Audit is the audit log: listAudit and exportAudit.
	Audit     app.Audit
	Policies  app.Policies
	Proposals app.Proposals
	// Shutdown, when closed, ends the open streams, which only the stream
	// watches, so the server's other requests keep their grace; nil never
	// fires.
	Shutdown <-chan struct{}
	// Log is where the API logs; nil means slog.Default().
	Log *slog.Logger
	// Console answers every path outside /api; nil serves the API only.
	Console http.Handler
	// Token is this run's mutation token, which every request that changes
	// something must carry; with none, no such request is accepted.
	Token string
	// Auth enables OIDC/token authentication and RBAC when non-nil.
	Auth AuthHandler
	// AllowedHosts lists non-loopback Host headers permitted when Auth is set.
	AllowedHosts []string
	// Fleet serves node-agent endpoints (/api/v1/fleet/*) when non-nil.
	Fleet http.Handler
	// FleetService serves operator fleet endpoints (/api/v1/nodes*) when non-nil.
	FleetService *appfleet.Service
	// Actions executes explicitly sealed E-7 response actions when non-nil.
	Actions *actions.Service
	// Catalog serves built-in policy and decision graph templates when non-nil.
	Catalog Catalog
	// Posture reads CIS/KSPP host kernel posture checks when non-nil.
	Posture PostureReader
	// Allowlist synthesizes fail-closed matchBinaries NoPost selectors when non-nil.
	Allowlist AllowlistBuilder
	// KernelLive captures real-time kernel-space and user-space process snapshots when non-nil.
	KernelLive KernelLiveReader
	// LiveSockets reads live host sockets from /proc/net when non-nil.
	LiveSockets LiveSocketReader
	// MemoryScan scans Ring 3 processes for VMA forensics when non-nil.
	MemoryScan MemoryScanner
	// MemoryProc reads detailed VMA maps for one PID when non-nil.
	MemoryProc ProcessMemoryReader
	// ForensicsSweep performs read-only host-wide DFIR sweeps when non-nil.
	ForensicsSweep ForensicsSweeper
	// Enterprise provides SQLite storage for audit hash verification, DFIR history, IOC watchlist, and fleet forensics.
	Enterprise EnterpriseStore
	// FIM reads critical binary SHA-256 digests and overlayfs upperdir drift when non-nil.
	FIM FIMReader
	// SigningSeed is an optional 32-byte Ed25519 seed used to sign forensic evidence bundles.
	SigningSeed []byte
	// ExposeMetrics enables GET /metrics in Prometheus exposition format on the loopback listener.
	ExposeMetrics bool
	// RequireFourEyes requires a single-use cosigned Four-Eyes approval ID for policy enforce and response actions.
	RequireFourEyes bool
	// WORMPusher optionally pushes Ed25519-signed WORM audit archives to S3 Object Lock storage.
	WORMPusher WORMPusher
	// FleetPQ, FleetBroker, SSHDeploy, AllowSSHDeploy and HubPublicURL power Post-Quantum multi-node management.
	FleetPQ        *appfleet.HubSecurity
	FleetBroker    *appfleet.Broker
	SSHDeploy      SSHDeployer
	AllowSSHDeploy bool
	HubPublicURL   string
	FleetAudit     func(ctx context.Context, rec audit.Record)
	// Operator is the default operator name when Auth is disabled.
	Operator string
}

// server implements the generated strict server interface and the stream.
type server struct {
	egressSource apitypes.EgressDataSource
	egress       *egresscontrol.Service
	alerts       *alerts.Service
	usage        *spend.Meter
	autonomy     *policies.Autonomy
	protection   *policies.Service
	assistant    *assist.Service
	providers    settings.ProviderEditor
	desk         app.Desk
	graphs       app.Graphs
	settings     app.Settings
	viewer       app.Viewer
	feed         app.Feed
	agent        app.AgentControl
	health       app.Health
	audit        app.Audit
	policies     app.Policies
	proposals    app.Proposals
	shutdown     <-chan struct{}
	log          *slog.Logger
	// token is this run's mutation token, which guarded requires.
	token string
	// refusals limits the guard's log lines.
	refusals        *refusals
	auth            AuthHandler
	allowedHosts    []string
	fleetSvc        *appfleet.Service
	actions         *actions.Service
	catalog         Catalog
	catCache        catalogCache
	posture         PostureReader
	allowlist       AllowlistBuilder
	kernelLive      KernelLiveReader
	liveSockets     LiveSocketReader
	memoryScan      MemoryScanner
	memoryProc      ProcessMemoryReader
	forensicsSweep  ForensicsSweeper
	enterprise      EnterpriseStore
	fimReader       FIMReader
	signingSeed     []byte
	fleetPQ         *appfleet.HubSecurity
	fleetBroker     *appfleet.Broker
	sshDeploy       SSHDeployer
	allowSSHDeploy  bool
	hubPublicURL    string
	fleetAudit      func(ctx context.Context, rec audit.Record)
	operator        string
	requireFourEyes bool
	wormPusher      WORMPusher
	metricsChain    metricsChainCache
}

var _ apitypes.StrictServerInterface = (*server)(nil)

// New returns the HTTP API: the contract's operations and GET /api/v1/stream
// on one mux, and d.Console for every path outside /api. Both are behind one
// check that the request names a loopback host, and every response carries
// the security headers. A request that changes something passes guarded,
// which requires d.Token, the per-run token that only the one-time link
// Ometsuke prints carries, and its JSON body may name no property the
// operation does not have.
func New(d Deps) http.Handler {
	log := d.Log
	if log == nil {
		log = slog.Default()
	}
	s := &server{egress: d.Egress, egressSource: d.EgressSource, alerts: d.Alerts, usage: d.Usage, autonomy: d.Autonomy, protection: d.Protection, assistant: d.Assistant, providers: d.Providers, policies: d.Policies, proposals: d.Proposals, desk: d.Desk, graphs: d.Graphs, settings: d.Settings, viewer: d.Viewer, feed: d.Feed, agent: d.Agent, health: d.Health, audit: d.Audit, shutdown: d.Shutdown, log: log, token: d.Token, refusals: newRefusals(time.Now), auth: d.Auth, allowedHosts: d.AllowedHosts, fleetSvc: d.FleetService, actions: d.Actions, catalog: d.Catalog, posture: d.Posture, allowlist: d.Allowlist, kernelLive: d.KernelLive, liveSockets: d.LiveSockets, memoryScan: d.MemoryScan, memoryProc: d.MemoryProc, forensicsSweep: d.ForensicsSweep, enterprise: d.Enterprise, fimReader: d.FIM, signingSeed: d.SigningSeed, fleetPQ: d.FleetPQ, fleetBroker: d.FleetBroker, sshDeploy: d.SSHDeploy, allowSSHDeploy: d.AllowSSHDeploy, hubPublicURL: d.HubPublicURL, fleetAudit: d.FleetAudit, operator: d.Operator, requireFourEyes: d.RequireFourEyes, wormPusher: d.WORMPusher}
	console := d.Console
	mux := http.NewServeMux()
	strict := apitypes.NewStrictHandlerWithOptions(s, []apitypes.StrictMiddlewareFunc{exactBody}, apitypes.StrictHTTPServerOptions{
		RequestErrorHandlerFunc:  s.badRequest,
		ResponseErrorHandlerFunc: s.writeError,
	})
	apitypes.HandlerWithOptions(strict, apitypes.StdHTTPServerOptions{
		BaseRouter:       mux,
		Middlewares:      []apitypes.MiddlewareFunc{trackStart},
		ErrorHandlerFunc: s.badRequest,
	})
	// Without a method in the pattern, so that the handler, not the mux's
	// GET-also-matches-HEAD rule, decides: only GET subscribes.
	mux.HandleFunc("/api/v1/stream", s.stream)
	s.registerEnterpriseRoutes(mux, d.ExposeMetrics)
	s.registerFleetAdminRoutes(mux)
	s.registerGovernanceRoutes(mux)
	if d.Fleet != nil {
		mux.Handle("/api/v1/fleet/", d.Fleet)
	}
	return secured(s.loopbackOnly(s.authMiddleware(s.mcpRoute(d.MCP, s.guarded(routed(s.remoteNodeProxy(mux), console, d.ExposeMetrics))))))
}

// ListEntries answers listEntries. Errors go to the strict server's error
// handler, writeError.
func (s *server) ListEntries(ctx context.Context, req apitypes.ListEntriesRequestObject) (apitypes.ListEntriesResponseObject, error) {
	q, err := apitypes.ToQuery(req.Params)
	if err != nil {
		return nil, err
	}
	allowed, scoped := s.allowedNodeSet(ctx)
	if scoped {
		if strings.TrimSpace(q.Node) != "" {
			if err := s.checkNodeAccess(ctx, domainfleet.NodeID(strings.TrimSpace(q.Node))); err != nil {
				return nil, err
			}
		}
		q.AllowedNodes = allowedNodesList(allowed)
	}
	page, err := s.viewer.Entries(ctx, q)
	if err != nil {
		return nil, err
	}
	if scoped {
		page.Entries = filterEntriesByAllowedNodes(page.Entries, allowed)
		if len(page.Entries) == 0 {
			page.Next = nil
		}
	}
	return apitypes.ListEntries200JSONResponse(apitypes.FromPage(page)), nil
}

// GetEntry answers getEntry.
func (s *server) GetEntry(ctx context.Context, req apitypes.GetEntryRequestObject) (apitypes.GetEntryResponseObject, error) {
	d, err := s.viewer.Entry(ctx, ledger.EntryID(req.ID))
	if err != nil {
		return nil, err
	}
	if allowed, scoped := s.allowedNodeSet(ctx); scoped && !allowed[strings.TrimSpace(d.Entry.Node)] {
		return nil, fmt.Errorf("%w: tenant cluster scope forbids access to entry %s", errs.ErrSealRequired, req.ID)
	}
	return apitypes.GetEntry200JSONResponse(apitypes.FromDetail(d)), nil
}

// GetContainerTree answers getContainerTree.
func (s *server) GetContainerTree(ctx context.Context, req apitypes.GetContainerTreeRequestObject) (apitypes.GetContainerTreeResponseObject, error) {
	if err := s.requireGlobalCtx(ctx, "tenant cluster scope forbids unscoped container tree lookups"); err != nil {
		return nil, err
	}
	tree, err := s.viewer.Tree(ctx, ledger.ContainerID(req.ID))
	if err != nil {
		return nil, err
	}
	return apitypes.GetContainerTree200JSONResponse(apitypes.FromTree(tree)), nil
}
