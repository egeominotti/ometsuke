package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	appfleet "github.com/egeominotti/ometsuke/internal/app/fleet"
	"github.com/egeominotti/ometsuke/internal/domain/aiagent"
	"github.com/egeominotti/ometsuke/internal/domain/audit"
	domainauth "github.com/egeominotti/ometsuke/internal/domain/auth"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	domainfleet "github.com/egeominotti/ometsuke/internal/domain/fleet"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

func (s *server) registerGovernanceRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/ai-agents", s.handleAIAgents)
	mux.HandleFunc("GET /api/v1/nodes/lateral-movement", s.handleLateralMovement)
	mux.HandleFunc("POST /api/v1/nodes/policy-rollout", s.handleFleetPolicyRollout)
	mux.HandleFunc("GET /api/v1/seals/approvals", s.handleListFourEyes)
	mux.HandleFunc("POST /api/v1/seals/approvals", s.handleCreateFourEyes)
	mux.HandleFunc("POST /api/v1/seals/approvals/{id}/cosign", s.handleCosignFourEyes)
	mux.HandleFunc("POST /api/v1/seals/approvals/{id}/reject", s.handleRejectFourEyes)
	mux.HandleFunc("GET /api/v1/compliance/posture", s.handleCompliancePosture)
	mux.HandleFunc("GET /api/v1/compliance/export", s.handleComplianceExport)
	mux.HandleFunc("GET /api/v1/gitops/export", s.handleGitOpsExport)
	mux.HandleFunc("GET /api/v1/audit/worm-archive", s.handleWORMArchive)
	mux.HandleFunc("GET /api/v1/audit/worm-status", s.handleWORMStatus)
	mux.HandleFunc("POST /api/v1/audit/worm-push", s.handleWORMPush)
	mux.HandleFunc("GET /api/v1/admin/ledger-snapshot", s.handleAdminLedgerSnapshot)
	mux.HandleFunc("GET /api/v1/policies/{name}/blast-radius", s.handlePolicyBlastRadius)
}

func (s *server) handleAIAgents(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	nodeID := strings.TrimSpace(r.URL.Query().Get("node"))
	q := ledger.Query{Limit: ledger.MaxLimit}
	allowed, scoped := s.allowedNodeSet(ctx)
	if nodeID != "" {
		if err := domainfleet.ValidateNodeID(domainfleet.NodeID(nodeID)); err != nil {
			writeEnterpriseErr(w, http.StatusBadRequest, err.Error())
			return
		}
		if err := s.checkNodeAccess(ctx, domainfleet.NodeID(nodeID)); err != nil {
			s.writeClusterScopeErr(w, err)
			return
		}
		q.Node = nodeID
	} else if scoped {
		q.AllowedNodes = allowedNodesList(allowed)
	}
	var entries []ledger.Entry
	if s.viewer != nil {
		if page, err := s.viewer.Entries(ctx, q); err == nil {
			entries = page.Entries
		}
	}
	if scoped {
		entries = filterEntriesByAllowedNodes(entries, allowed)
	}
	writeEnterpriseJSON(w, http.StatusOK, aiagent.Detect(time.Now().UTC(), entries))
}

func (s *server) handleLateralMovement(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	window := 15 * time.Minute
	if raw := strings.TrimSpace(r.URL.Query().Get("window_sec")); raw != "" {
		if sec, err := strconv.Atoi(raw); err == nil && sec >= 30 && sec <= 86400 {
			window = time.Duration(sec) * time.Second
		}
	}
	var nodes []domainfleet.Node
	if s.fleetSvc != nil {
		if list, err := s.fleetSvc.ListNodes(ctx); err == nil {
			nodes = filterNodesByScope(ctx, list)
		}
	}
	now := time.Now().UTC()
	var entries []ledger.Entry
	allowed, scoped := s.allowedNodeSet(ctx)
	if s.viewer != nil {
		q := ledger.Query{From: now.Add(-window), Limit: ledger.MaxLimit}
		if scoped {
			q.AllowedNodes = allowedNodesList(allowed)
		}
		if page, err := s.viewer.Entries(ctx, q); err == nil {
			entries = page.Entries
		}
	}
	if scoped {
		entries = filterEntriesByAllowedNodes(entries, allowed)
	}
	writeEnterpriseJSON(w, http.StatusOK, domainfleet.CorrelateLateralMovement(now, nodes, entries, window))
}

func (s *server) handleFleetPolicyRollout(w http.ResponseWriter, r *http.Request) {
	if s.fleetSvc == nil {
		writeEnterpriseErr(w, http.StatusServiceUnavailable, "Fleet service unavailable.")
		return
	}
	var body struct {
		Cluster       string               `json:"cluster"`
		NodeIDs       []domainfleet.NodeID `json:"node_ids"`
		CanaryPercent int                  `json:"canary_percent"`
		Mode          string               `json:"mode"`
		PackID        string               `json:"pack_id"`
		PolicyIDs     []string             `json:"policy_ids"`
		Reason        string               `json:"reason"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&body); err != nil {
		writeEnterpriseErr(w, http.StatusBadRequest, "Invalid JSON payload.")
		return
	}
	targetCluster := strings.TrimSpace(body.Cluster)
	if allowed := domainauth.ContextAllowedClusters(r.Context()); len(allowed) > 0 {
		if targetCluster != "" {
			if err := s.checkClusterAccess(r.Context(), targetCluster); err != nil {
				s.writeClusterScopeErr(w, err)
				return
			}
		} else if len(body.NodeIDs) == 0 {
			writeEnterpriseErr(w, http.StatusForbidden, "tenant cluster scope requires specifying an allowed cluster or node_ids")
			return
		}
		for _, nid := range body.NodeIDs {
			if err := s.checkNodeAccess(r.Context(), nid); err != nil {
				s.writeClusterScopeErr(w, err)
				return
			}
		}
	}
	pols, err := s.resolveRolloutPolicies(body.PackID, body.PolicyIDs)
	if err != nil {
		writeEnterpriseErr(w, http.StatusBadRequest, err.Error())
		return
	}
	actor := domainauth.OperatorName(r.Context(), s.operator)
	res, err := s.fleetSvc.RolloutMonitorPolicies(r.Context(), appfleet.RolloutRequest{
		Cluster:       strings.TrimSpace(body.Cluster),
		NodeIDs:       body.NodeIDs,
		CanaryPercent: body.CanaryPercent,
		Mode:          body.Mode,
		Policies:      pols,
		SealedBy:      actor,
		Reason:        strings.TrimSpace(body.Reason),
	})
	if err != nil {
		code := http.StatusBadRequest
		if errors.Is(err, errs.ErrSealRequired) {
			code = http.StatusForbidden
		}
		writeEnterpriseErr(w, code, err.Error())
		return
	}
	s.recordGovernanceAudit(r.Context(), actor, audit.Approved, audit.ActFleetRollout,
		firstNonEmpty(body.PackID, body.Cluster, "fleet"),
		fmt.Sprintf("nodes=%d/%d canary=%d%% assignments=%d", res.TargetedNodes, res.EligibleNodes, res.CanaryPercent, res.Assignments),
		body.Reason)
	writeEnterpriseJSON(w, http.StatusOK, res)
}

func (s *server) resolveRolloutPolicies(packID string, policyIDs []string) ([]appfleet.RolloutPolicy, error) {
	if s.catalog == nil {
		return nil, errors.New("policy catalog unavailable")
	}
	want := make(map[string]bool)
	for _, id := range policyIDs {
		if id = strings.TrimSpace(id); id != "" {
			want[id] = true
		}
	}
	if pid := strings.TrimSpace(packID); pid != "" {
		foundPack := false
		for _, pk := range s.catalog.Packs() {
			if pk.ID == pid {
				foundPack = true
				for _, id := range pk.PolicyIDs {
					want[id] = true
				}
			}
		}
		if !foundPack {
			return nil, fmt.Errorf("unknown starter pack %q", pid)
		}
	}
	if len(want) == 0 {
		return nil, errors.New("specify pack_id or policy_ids")
	}
	var out []appfleet.RolloutPolicy
	for _, p := range s.catalog.Policies() {
		if want[p.ID] || want[p.Name] {
			out = append(out, appfleet.RolloutPolicy{Name: p.Name, YAML: p.YAML})
		}
	}
	if len(out) == 0 {
		return nil, errors.New("no matching policies found in catalog")
	}
	return out, nil
}

func (s *server) recordGovernanceAudit(ctx context.Context, actor string, verdict audit.Verdict, act audit.Action, subject, detail, reason string) {
	if s.fleetAudit == nil {
		return
	}
	if strings.TrimSpace(reason) == "" {
		reason = "Governance operation recorded."
	}
	sl, err := audit.NewSeal(audit.Operator(actor), time.Now().UTC(), verdict, reason, "")
	if err != nil {
		return
	}
	s.fleetAudit(ctx, audit.Sealed(sl, act, subject, detail))
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}
