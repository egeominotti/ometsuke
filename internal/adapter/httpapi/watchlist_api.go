package httpapi

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/firewallmap"
	"github.com/egeominotti/ometsuke/internal/domain/forensics"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
	"github.com/egeominotti/ometsuke/internal/domain/memmap"
)

func (s *server) handleWatchlist(w http.ResponseWriter, r *http.Request) {
	if !s.requireGlobalScope(w, r, "tenant cluster scope forbids accessing the global IOC watchlist") {
		return
	}
	if s.enterprise == nil {
		writeEnterpriseErr(w, http.StatusServiceUnavailable, "watchlist store not configured")
		return
	}
	switch r.Method {
	case http.MethodGet:
		items, err := s.enterprise.ListWatchlist(r.Context())
		if err != nil {
			s.log.ErrorContext(r.Context(), "list watchlist failed", "err", err)
			writeEnterpriseErr(w, http.StatusInternalServerError, "Failed to list IOC watchlist.")
			return
		}
		writeEnterpriseJSON(w, http.StatusOK, map[string]any{"items": items, "count": len(items)})
	case http.MethodPost:
		var req struct {
			Kind     string `json:"kind"`
			Value    string `json:"value"`
			Label    string `json:"label"`
			Severity string `json:"severity"`
			MITRE    string `json:"mitre"`
			Source   string `json:"source"`
			Format   string `json:"format"`  // optional bulk import: csv | stix | json
			Content  string `json:"content"` // optional bulk import body
		}
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil {
			writeEnterpriseErr(w, http.StatusBadRequest, "invalid JSON body")
			return
		}
		var toSave []forensics.WatchlistItem
		var err error
		if strings.TrimSpace(req.Content) != "" {
			toSave, err = forensics.ParseWatchlistImport(req.Format, req.Content, req.Source)
			if err != nil {
				writeEnterpriseErr(w, http.StatusBadRequest, err.Error())
				return
			}
		} else {
			item, verr := forensics.ValidateWatchlistItem(forensics.WatchlistItem{
				Kind: req.Kind, Value: req.Value, Label: req.Label,
				Severity: req.Severity, MITRE: req.MITRE, Source: req.Source,
			})
			if verr != nil {
				writeEnterpriseErr(w, http.StatusBadRequest, verr.Error())
				return
			}
			toSave = []forensics.WatchlistItem{item}
		}
		saved, err := s.enterprise.UpsertWatchlist(r.Context(), toSave)
		if err != nil {
			writeEnterpriseErr(w, http.StatusBadRequest, err.Error())
			return
		}
		writeEnterpriseJSON(w, http.StatusCreated, map[string]any{"saved": saved, "count": len(saved)})
	default:
		writeEnterpriseErr(w, http.StatusMethodNotAllowed, "GET or POST required")
	}
}

func (s *server) handleWatchlistItem(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		writeEnterpriseErr(w, http.StatusMethodNotAllowed, "DELETE required")
		return
	}
	if !s.requireGlobalScope(w, r, "tenant cluster scope forbids modifying the global IOC watchlist") {
		return
	}
	if s.enterprise == nil {
		writeEnterpriseErr(w, http.StatusServiceUnavailable, "watchlist store not configured")
		return
	}
	rawID := strings.TrimPrefix(r.URL.Path, "/api/v1/forensics/watchlist/")
	id, err := strconv.ParseInt(rawID, 10, 64)
	if err != nil || id <= 0 {
		writeEnterpriseErr(w, http.StatusBadRequest, "invalid watchlist id")
		return
	}
	deleted, err := s.enterprise.DeleteWatchlistItem(r.Context(), id)
	if err != nil {
		s.log.ErrorContext(r.Context(), "delete watchlist item failed", "err", err)
		writeEnterpriseErr(w, http.StatusInternalServerError, "Failed to delete IOC watchlist item.")
		return
	}
	if !deleted {
		writeEnterpriseErr(w, http.StatusNotFound, "watchlist item not found")
		return
	}
	writeEnterpriseJSON(w, http.StatusOK, map[string]any{"deleted": id})
}

func (s *server) handleFleetNodesForensics(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeEnterpriseErr(w, http.StatusMethodNotAllowed, "GET required")
		return
	}
	if s.enterprise == nil {
		writeEnterpriseJSON(w, http.StatusOK, map[string]any{"nodes": []any{}, "count": 0})
		return
	}
	list, err := s.enterprise.ListFleetForensics(r.Context())
	if err != nil {
		s.log.ErrorContext(r.Context(), "list fleet forensics failed", "err", err)
		writeEnterpriseErr(w, http.StatusInternalServerError, "Failed to list fleet forensics.")
		return
	}
	if allowed, scoped := s.allowedNodeSet(r.Context()); scoped {
		filtered := make([]forensics.FleetNodeForensics, 0, len(list))
		for _, item := range list {
			if allowed[item.NodeID] {
				filtered = append(filtered, item)
			}
		}
		list = filtered
	}
	writeEnterpriseJSON(w, http.StatusOK, map[string]any{"nodes": list, "count": len(list)})
}

func (s *server) handleFleetNodesIOCHunt(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeEnterpriseErr(w, http.StatusMethodNotAllowed, "GET required")
		return
	}
	if s.enterprise == nil {
		writeEnterpriseJSON(w, http.StatusOK, map[string]any{"nodes_scanned": 0, "total_matches": 0, "results": []any{}})
		return
	}
	nodes, err := s.enterprise.ListFleetForensics(r.Context())
	if err != nil {
		s.log.ErrorContext(r.Context(), "list fleet forensics for ioc hunt failed", "err", err)
		writeEnterpriseErr(w, http.StatusInternalServerError, "Failed to load fleet forensics.")
		return
	}
	allowed, scoped := s.allowedNodeSet(r.Context())
	if scoped {
		filtered := make([]forensics.FleetNodeForensics, 0, len(nodes))
		for _, n := range nodes {
			if allowed[n.NodeID] {
				filtered = append(filtered, n)
			}
		}
		nodes = filtered
	}
	ips := r.URL.Query().Get("ips")
	pats := r.URL.Query().Get("patterns")
	ports := r.URL.Query().Get("ports")
	hashes := r.URL.Query().Get("hashes")
	q := forensics.IOCQuery{
		IPs:            splitCSV(&ips),
		Hashes:         splitCSV(&hashes),
		Patterns:       splitCSV(&pats),
		Ports:          splitCSVInts(&ports),
		IncludeBuiltin: r.URL.Query().Get("builtin") != "false",
	}
	if !scoped {
		if wl, err := s.enterprise.ListWatchlist(r.Context()); err == nil {
			q = forensics.MergeWatchlistIntoQuery(q, wl)
		}
	}
	now := time.Now().UTC()
	type nodeHit struct {
		NodeID       string               `json:"node_id"`
		Hostname     string               `json:"hostname"`
		RiskScore    int                  `json:"dfir_risk_score"`
		TotalMatches int                  `json:"total_matches"`
		Matches      []forensics.IOCMatch `json:"matches"`
	}
	results := make([]nodeHit, 0, len(nodes))
	total := 0
	for _, n := range nodes {
		var nodeEntries []ledger.Entry
		if s.viewer != nil {
			if page, perr := s.viewer.Entries(r.Context(), ledger.Query{Node: n.NodeID, Limit: ledger.MaxLimit}); perr == nil {
				nodeEntries = page.Entries
			}
		}
		scan := forensics.RunIOCScan(now, n.Hostname, q, nodeEntries, memmap.HostOverview{}, firewallmap.Snapshot{}, n.Sweep, nil)
		total += scan.TotalMatches
		results = append(results, nodeHit{
			NodeID: n.NodeID, Hostname: n.Hostname, RiskScore: n.DFIRRiskScore,
			TotalMatches: scan.TotalMatches, Matches: scan.Matches,
		})
	}
	writeEnterpriseJSON(w, http.StatusOK, map[string]any{
		"scanned_at": now, "nodes_scanned": len(nodes), "total_matches": total, "results": results,
	})
}

func (s *server) captureSweepReport(ctx context.Context, now time.Time, entries []ledger.Entry) forensics.HostSweepReport {
	localHost, _ := os.Hostname()
	pids := make([]uint32, 0, len(entries))
	for _, e := range entries {
		if e.Process.PID > 0 && (e.Node == "" || e.Node == localHost) {
			pids = append(pids, e.Process.PID)
		}
	}
	var raw forensics.RawHostSweep
	if s.forensicsSweep != nil {
		raw = s.forensicsSweep(pids)
	}
	activePols := 0
	if s.policies != nil {
		if v, err := s.policies.View(ctx); err == nil {
			activePols = len(v.Rows)
		}
	}
	return forensics.BuildSweepReport(now, raw, activePols)
}

func (s *server) captureMemOverview(now time.Time, host string, entries []ledger.Entry, names map[ledger.ContainerID]string) memmap.HostOverview {
	var raw []memmap.RawProcess
	live := false
	if s.memoryScan != nil {
		raw, live = s.memoryScan()
	}
	return memmap.BuildHostOverview(now, host, live, raw, entries, names)
}

func (s *server) captureFirewallSnap(now time.Time, host string, entries []ledger.Entry, names map[ledger.ContainerID]string) firewallmap.Snapshot {
	var socks []firewallmap.SocketInfo
	live := false
	if s.liveSockets != nil {
		socks, live = s.liveSockets()
	}
	return firewallmap.BuildSnapshot(now, host, live, socks, nil, entries, names)
}
