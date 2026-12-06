package fleethttp

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/firewallmap"
	domainfleet "github.com/egeominotti/ometsuke/internal/domain/fleet"
	"github.com/egeominotti/ometsuke/internal/domain/forensics"
	"github.com/egeominotti/ometsuke/internal/domain/memmap"
)

// ForensicsStore persists and retrieves per-node DFIR & hardening summaries for the Fleet Hub.
type ForensicsStore interface {
	UpsertFleetForensics(ctx context.Context, f forensics.FleetNodeForensics) error
	ListFleetForensics(ctx context.Context) ([]forensics.FleetNodeForensics, error)
}

type nodeSnapshotHistoryStore interface {
	SaveDFIRSnapshotForNode(ctx context.Context, nodeID string, rep forensics.HostSweepReport) (forensics.SnapshotMeta, error)
}

// SetForensicsStore enables fleet-wide DFIR posture reporting and cross-node IOC hunting.
func (h *Handler) SetForensicsStore(s ForensicsStore) {
	h.forensics = s
}

func (h *Handler) serveAgentForensics(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSONError(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	if h.forensics == nil {
		writeJSONError(w, http.StatusServiceUnavailable, "fleet forensics store not configured")
		return
	}
	authNode, body, ok := h.decodeAgentPayload(w, r, "ometsuke-fleet-v1:agent:forensics")
	if !ok {
		return
	}
	var payload forensics.FleetNodeForensics
	if err := json.Unmarshal(body, &payload); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid fleet forensics json")
		return
	}
	if authNode != "" && payload.NodeID != string(authNode) {
		writeJSONError(w, http.StatusForbidden, "forensics node_id mismatch")
		return
	}
	if h.rejectLegacyForPQNode(w, r, authNode, domainfleet.NodeID(payload.NodeID)) {
		return
	}
	if h.pq != nil && !h.pq.AllowNodeForensics(domainfleet.NodeID(payload.NodeID)) {
		writeJSONError(w, http.StatusTooManyRequests, "node forensics rate limit exceeded")
		return
	}
	if err := h.forensics.UpsertFleetForensics(r.Context(), payload); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid fleet forensics payload")
		return
	}
	if hist, ok := h.forensics.(nodeSnapshotHistoryStore); ok && payload.NodeID != "" && !payload.Sweep.CapturedAt.IsZero() {
		_, _ = hist.SaveDFIRSnapshotForNode(r.Context(), payload.NodeID, payload.Sweep)
	}
	writeJSON(w, http.StatusAccepted, map[string]any{"status": "accepted", "node_id": payload.NodeID})
}

// ServeNodesForensics handles GET /api/v1/nodes/forensics for operators.
func (h *Handler) ServeNodesForensics(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSONError(w, http.StatusMethodNotAllowed, "GET required")
		return
	}
	if h.forensics == nil {
		writeJSON(w, http.StatusOK, map[string]any{"nodes": []any{}})
		return
	}
	list, err := h.forensics.ListFleetForensics(r.Context())
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "failed to load fleet forensics")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"nodes": list, "count": len(list)})
}

// ServeNodesIOCHunt handles GET /api/v1/nodes/ioc-hunt across all nodes' reported DFIR sweeps.
func (h *Handler) ServeNodesIOCHunt(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSONError(w, http.StatusMethodNotAllowed, "GET required")
		return
	}
	if h.forensics == nil {
		writeJSON(w, http.StatusOK, map[string]any{"nodes_scanned": 0, "total_matches": 0, "results": []any{}})
		return
	}
	nodes, err := h.forensics.ListFleetForensics(r.Context())
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "failed to load fleet forensics")
		return
	}
	q := forensics.IOCQuery{
		IPs:            splitParam(r.URL.Query().Get("ips")),
		Patterns:       splitParam(r.URL.Query().Get("patterns")),
		IncludeBuiltin: r.URL.Query().Get("builtin") != "false",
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
		scan := forensics.RunIOCScan(now, n.Hostname, q, nil, memmap.HostOverview{}, firewallmap.Snapshot{}, n.Sweep, nil)
		total += scan.TotalMatches
		results = append(results, nodeHit{
			NodeID:       n.NodeID,
			Hostname:     n.Hostname,
			RiskScore:    n.DFIRRiskScore,
			TotalMatches: scan.TotalMatches,
			Matches:      scan.Matches,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"scanned_at":    now,
		"nodes_scanned": len(nodes),
		"total_matches": total,
		"results":       results,
	})
}

func splitParam(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	var out []string
	for p := range strings.SplitSeq(raw, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}
