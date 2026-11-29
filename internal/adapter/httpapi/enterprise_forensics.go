package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/audit"
	"github.com/egeominotti/ometsuke/internal/domain/firewallmap"
	domainfleet "github.com/egeominotti/ometsuke/internal/domain/fleet"
	"github.com/egeominotti/ometsuke/internal/domain/forensics"
	"github.com/egeominotti/ometsuke/internal/domain/hardening"
)

// NodeSnapshotStore optionally scopes DFIR and hardening snapshot history to remote node IDs.
type NodeSnapshotStore interface {
	SaveDFIRSnapshotForNode(ctx context.Context, nodeID string, rep forensics.HostSweepReport) (forensics.SnapshotMeta, error)
	ListDFIRSnapshotsForNode(ctx context.Context, nodeID string, limit int) ([]forensics.SnapshotMeta, error)
	LatestDFIRSnapshotForNode(ctx context.Context, nodeID string) (*forensics.HostSweepReport, error)
	SaveHardeningSnapshotForNode(ctx context.Context, nodeID string, now time.Time, hostname string, rep hardening.Report) (forensics.HardeningSnapshotMeta, error)
	ListHardeningSnapshotsForNode(ctx context.Context, nodeID string, limit int) ([]forensics.HardeningSnapshotMeta, error)
}

// EnterpriseStore provides SQLite persistence for audit verification, DFIR history, IOC watchlists, and fleet forensics.
type EnterpriseStore interface {
	VerifyAuditChain(ctx context.Context) (audit.ChainReport, error)
	SaveDFIRSnapshot(ctx context.Context, rep forensics.HostSweepReport) (forensics.SnapshotMeta, error)
	ListDFIRSnapshots(ctx context.Context, limit int) ([]forensics.SnapshotMeta, error)
	LoadDFIRSnapshot(ctx context.Context, id int64) (forensics.HostSweepReport, bool, error)
	LatestDFIRSnapshot(ctx context.Context) (*forensics.HostSweepReport, error)
	SaveHardeningSnapshot(ctx context.Context, now time.Time, hostname string, rep hardening.Report) (forensics.HardeningSnapshotMeta, error)
	ListHardeningSnapshots(ctx context.Context, limit int) ([]forensics.HardeningSnapshotMeta, error)
	ListWatchlist(ctx context.Context) ([]forensics.WatchlistItem, error)
	UpsertWatchlist(ctx context.Context, items []forensics.WatchlistItem) ([]forensics.WatchlistItem, error)
	DeleteWatchlistItem(ctx context.Context, id int64) (bool, error)
	ListFleetForensics(ctx context.Context) ([]forensics.FleetNodeForensics, error)
}

// FIMReader gathers read-only critical binary SHA-256 digests and container overlayfs drift.
type FIMReader func(baseline map[string]string) forensics.FIMReport

func (s *server) registerEnterpriseRoutes(mux *http.ServeMux, exposeMetrics bool) {
	mux.HandleFunc("GET /api/v1/audit/verify", s.handleAuditVerify)
	mux.HandleFunc("GET /api/v1/forensics/bundle", s.handleEvidenceBundle)
	mux.HandleFunc("GET /api/v1/forensics/history", s.handleForensicsHistory)
	mux.HandleFunc("GET /api/v1/forensics/diff", s.handleForensicsDiff)
	mux.HandleFunc("POST /api/v1/forensics/snapshot", s.handleForensicsSnapshot)
	mux.HandleFunc("GET /api/v1/forensics/fim", s.handleForensicsFIM)
	mux.HandleFunc("GET /api/v1/forensics/dns", s.handleForensicsDNS)
	mux.HandleFunc("GET /api/v1/forensics/watchlist", s.handleWatchlist)
	mux.HandleFunc("POST /api/v1/forensics/watchlist", s.handleWatchlist)
	mux.HandleFunc("DELETE /api/v1/forensics/watchlist/{id}", s.handleWatchlistItem)
	mux.HandleFunc("GET /api/v1/nodes/forensics", s.handleFleetNodesForensics)
	mux.HandleFunc("GET /api/v1/nodes/ioc-hunt", s.handleFleetNodesIOCHunt)
	if exposeMetrics {
		mux.HandleFunc("GET /metrics", s.handlePromMetrics)
	}
}

func (s *server) handleAuditVerify(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeEnterpriseErr(w, http.StatusMethodNotAllowed, "GET required")
		return
	}
	if s.enterprise == nil {
		writeEnterpriseJSON(w, http.StatusOK, audit.ChainReport{Valid: true, HeadHash: audit.GenesisHash, Reason: "Audit store unavailable."})
		return
	}
	rep, err := s.enterprise.VerifyAuditChain(r.Context())
	if err != nil {
		writeEnterpriseErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeEnterpriseJSON(w, http.StatusOK, rep)
}

func (s *server) handleForensicsHistory(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeEnterpriseErr(w, http.StatusMethodNotAllowed, "GET required")
		return
	}
	if s.enterprise == nil {
		writeEnterpriseJSON(w, http.StatusOK, map[string]any{"dfir": []any{}, "hardening": []any{}})
		return
	}
	nodeID := strings.TrimSpace(r.URL.Query().Get("node"))
	var (
		dfirList []forensics.SnapshotMeta
		hardList []forensics.HardeningSnapshotMeta
		err      error
	)
	if ns, ok := s.enterprise.(NodeSnapshotStore); ok {
		dfirList, err = ns.ListDFIRSnapshotsForNode(r.Context(), nodeID, 50)
		if err == nil {
			hardList, err = ns.ListHardeningSnapshotsForNode(r.Context(), nodeID, 50)
		}
	} else {
		dfirList, err = s.enterprise.ListDFIRSnapshots(r.Context(), 50)
		if err == nil {
			hardList, err = s.enterprise.ListHardeningSnapshots(r.Context(), 50)
		}
	}
	if err != nil {
		writeEnterpriseErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeEnterpriseJSON(w, http.StatusOK, map[string]any{"dfir": dfirList, "hardening": hardList})
}

func (s *server) handleForensicsDiff(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeEnterpriseErr(w, http.StatusMethodNotAllowed, "GET required")
		return
	}
	ctx := r.Context()
	now := time.Now().UTC()
	nodeID := strings.TrimSpace(r.URL.Query().Get("node"))
	var curr forensics.HostSweepReport
	if nodeID != "" {
		if s.fleetBroker == nil {
			writeEnterpriseErr(w, http.StatusServiceUnavailable, "remote fleet RPC broker unavailable")
			return
		}
		rep, err := s.fleetBroker.Call(ctx, domainfleet.NodeID(nodeID), domainfleet.RPCForensicsSweep, nil)
		if err != nil {
			writeEnterpriseErr(w, http.StatusServiceUnavailable, err.Error())
			return
		}
		if rep.Status >= 400 {
			writeEnterpriseErr(w, rep.Status, rep.Error)
			return
		}
		if err := json.Unmarshal(rep.Payload, &curr); err != nil {
			writeEnterpriseErr(w, http.StatusBadGateway, "invalid remote dfir sweep payload")
			return
		}
	} else {
		entries, _, err := s.memoryLedgerContext(ctx)
		if err != nil {
			writeEnterpriseErr(w, http.StatusInternalServerError, err.Error())
			return
		}
		curr = s.captureSweepReport(ctx, now, entries)
	}
	var prev *forensics.HostSweepReport
	if s.enterprise != nil {
		if fromStr := r.URL.Query().Get("from"); fromStr != "" {
			if id, err := strconv.ParseInt(fromStr, 10, 64); err == nil && id > 0 {
				if loaded, ok, lerr := s.enterprise.LoadDFIRSnapshot(ctx, id); lerr == nil && ok {
					prev = &loaded
				}
			}
		} else if ns, ok := s.enterprise.(NodeSnapshotStore); ok {
			prev, _ = ns.LatestDFIRSnapshotForNode(ctx, nodeID)
		} else {
			prev, _ = s.enterprise.LatestDFIRSnapshot(ctx)
		}
		if toStr := r.URL.Query().Get("to"); toStr != "" {
			if id, err := strconv.ParseInt(toStr, 10, 64); err == nil && id > 0 {
				if loaded, ok, lerr := s.enterprise.LoadDFIRSnapshot(ctx, id); lerr == nil && ok {
					curr = loaded
				}
			}
		}
	}
	writeEnterpriseJSON(w, http.StatusOK, forensics.DiffSweeps(prev, curr))
}

func (s *server) handleForensicsSnapshot(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeEnterpriseErr(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	if s.enterprise == nil {
		writeEnterpriseErr(w, http.StatusServiceUnavailable, "enterprise snapshot store not configured")
		return
	}
	ctx := r.Context()
	now := time.Now().UTC()
	host, _ := os.Hostname()
	entries, _, err := s.memoryLedgerContext(ctx)
	if err != nil {
		writeEnterpriseErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	prev, _ := s.enterprise.LatestDFIRSnapshot(ctx)
	curr := s.captureSweepReport(ctx, now, entries)
	diff := forensics.DiffSweeps(prev, curr)
	meta, err := s.enterprise.SaveDFIRSnapshot(ctx, curr)
	if err != nil {
		writeEnterpriseErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	var hMeta forensics.HardeningSnapshotMeta
	if s.posture != nil {
		hMeta, _ = s.enterprise.SaveHardeningSnapshot(ctx, now, host, s.posture())
	}
	writeEnterpriseJSON(w, http.StatusCreated, map[string]any{
		"dfir_snapshot":      meta,
		"hardening_snapshot": hMeta,
		"diff":               diff,
	})
}

func (s *server) handleForensicsFIM(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeEnterpriseErr(w, http.StatusMethodNotAllowed, "GET required")
		return
	}
	host, _ := os.Hostname()
	if s.fimReader == nil {
		writeEnterpriseJSON(w, http.StatusOK, forensics.BuildFIMReport(time.Now().UTC(), host, false, nil, nil))
		return
	}
	writeEnterpriseJSON(w, http.StatusOK, s.fimReader(nil))
}

func (s *server) handleForensicsDNS(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeEnterpriseErr(w, http.StatusMethodNotAllowed, "GET required")
		return
	}
	entries, _, err := s.memoryLedgerContext(r.Context())
	if err != nil {
		writeEnterpriseErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	nodeFilter := strings.TrimSpace(r.URL.Query().Get("node"))
	agg := map[string]*firewallmap.DNSObservation{}
	for _, e := range entries {
		if nodeFilter != "" && e.Node != nodeFilter {
			continue
		}
		blob := e.Process.Args + " " + strings.Join(e.Args, " ")
		for _, d := range firewallmap.ExtractDNSFromCommand(e.Process.Binary, blob) {
			obs, ok := agg[d]
			if !ok {
				ent, bad, tag, mitre := firewallmap.ClassifyDomain(d)
				obs = &firewallmap.DNSObservation{
					Domain: d, Process: e.Process.Binary, Entropy: ent, Suspicious: bad, SuspicionTag: tag, MITRE: mitre,
				}
				agg[d] = obs
			}
			obs.Hits++
		}
	}
	list := make([]firewallmap.DNSObservation, 0, len(agg))
	flagged := 0
	for _, v := range agg {
		if v.Suspicious {
			flagged++
		}
		list = append(list, *v)
	}
	writeEnterpriseJSON(w, http.StatusOK, map[string]any{
		"observed_domains": len(list),
		"flagged_domains":  flagged,
		"observations":     list,
	})
}

func writeEnterpriseJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeEnterpriseErr(w http.ResponseWriter, code int, msg string) {
	writeEnterpriseJSON(w, code, map[string]string{"error": msg})
}
