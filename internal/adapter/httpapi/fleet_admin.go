package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	appfleet "github.com/egeominotti/ometsuke/internal/app/fleet"
	"github.com/egeominotti/ometsuke/internal/domain/audit"
	domainauth "github.com/egeominotti/ometsuke/internal/domain/auth"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	domainfleet "github.com/egeominotti/ometsuke/internal/domain/fleet"
)

// SSHDeployer runs ephemeral, memory-only remote SSH onboarding jobs without persisting keys.
type SSHDeployer interface {
	StartJob(ctx context.Context, targets []string, jumpHost, privateKey, installURL, extraArgs, sealedBy, reason string) (any, error)
	GetJob(id string) (any, bool)
}

func (s *server) registerFleetAdminRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/nodes/page", s.handleNodesPage)
	mux.HandleFunc("GET /api/v1/nodes/tokens", s.handleListTokens)
	mux.HandleFunc("POST /api/v1/nodes/tokens", s.handleCreateToken)
	mux.HandleFunc("DELETE /api/v1/nodes/tokens/{id}", s.handleRevokeToken)
	mux.HandleFunc("POST /api/v1/nodes/ssh-deploy", s.handleStartSSHDeploy)
	mux.HandleFunc("GET /api/v1/nodes/ssh-deploy", s.handleGetSSHDeploy)
	mux.HandleFunc("DELETE /api/v1/nodes/{id}", s.handleDeleteNode)
	mux.HandleFunc("POST /api/v1/nodes/{id}/actions", s.handleRemoteNodeAction)
}

func (s *server) handleNodesPage(w http.ResponseWriter, r *http.Request) {
	if s.fleetSvc == nil {
		writeEnterpriseJSON(w, http.StatusOK, domainfleet.NodePage{Nodes: []domainfleet.Node{}})
		return
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	cluster := strings.TrimSpace(r.URL.Query().Get("cluster"))
	if cluster != "" {
		if err := s.checkClusterAccess(r.Context(), cluster); err != nil {
			s.writeClusterScopeErr(w, err)
			return
		}
	}
	q := domainfleet.NodeQuery{
		Q:               r.URL.Query().Get("q"),
		Cluster:         cluster,
		AllowedClusters: domainauth.ContextAllowedClusters(r.Context()),
		Status:          r.URL.Query().Get("status"),
		Cursor:          r.URL.Query().Get("cursor"),
		Limit:           limit,
	}
	var tunnels map[domainfleet.NodeID]bool
	if s.fleetBroker != nil {
		tunnels = s.fleetBroker.OnlineTunnels()
	}
	page, err := s.fleetSvc.QueryNodesPage(r.Context(), q, tunnels)
	if err != nil {
		s.log.ErrorContext(r.Context(), "query fleet nodes page failed", "err", err)
		writeEnterpriseErr(w, http.StatusInternalServerError, "Failed to query fleet nodes.")
		return
	}
	writeEnterpriseJSON(w, http.StatusOK, s.filterNodesPageByScope(r.Context(), page))
}

func (s *server) handleListTokens(w http.ResponseWriter, r *http.Request) {
	if s.fleetPQ == nil {
		writeEnterpriseJSON(w, http.StatusOK, map[string]any{"tokens": []any{}, "hub_public_url": s.hubPublicURL, "ssh_deploy_allowed": s.sshAllowed(r)})
		return
	}
	list, err := s.fleetPQ.ListEnrollmentTokens(r.Context())
	if err != nil {
		s.log.ErrorContext(r.Context(), "list enrollment tokens failed", "err", err)
		writeEnterpriseErr(w, http.StatusInternalServerError, "Failed to list enrollment tokens.")
		return
	}
	list = filterTokensByScope(r.Context(), list)
	writeEnterpriseJSON(w, http.StatusOK, map[string]any{
		"tokens":             list,
		"hub_public_url":     s.hubPublicURL,
		"ssh_deploy_allowed": s.sshAllowed(r),
		"crypto_suite":       "composite-ed25519-mldsa65-v1 + hpke-mlkem768x25519",
	})
}

func (s *server) handleCreateToken(w http.ResponseWriter, r *http.Request) {
	if s.fleetPQ == nil {
		writeEnterpriseErr(w, http.StatusServiceUnavailable, "Post-Quantum fleet security not configured")
		return
	}
	var body struct {
		Label              string            `json:"label"`
		Cluster            string            `json:"cluster"`
		Labels             map[string]string `json:"labels"`
		MaxUses            int               `json:"max_uses"`
		TTLHours           int               `json:"ttl_hours"`
		HubURL             string            `json:"hub_url"`
		AllowRemoteActions bool              `json:"allow_remote_actions"`
		InsecureAllowHTTP  bool              `json:"insecure_allow_http"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeEnterpriseErr(w, http.StatusBadRequest, "invalid json body")
		return
	}
	cluster := strings.TrimSpace(body.Cluster)
	if id, ok := domainauth.FromContext(r.Context()); ok && id.ClusterScoped() {
		if cluster == "" {
			writeEnterpriseErr(w, http.StatusForbidden, "tenant cluster scope requires specifying an allowed cluster for enrollment tokens")
			return
		}
		if err := s.checkClusterAccess(r.Context(), cluster); err != nil {
			s.writeClusterScopeErr(w, err)
			return
		}
	}
	const badShell = "'\"`$;|&#\r\n\t <>()*?\\"
	validHubURL := func(raw string) bool {
		u, uerr := url.Parse(raw)
		return uerr == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != "" && !strings.ContainsAny(raw, badShell)
	}
	hubURL := strings.TrimRight(strings.TrimSpace(body.HubURL), "/")
	if hubURL == "" {
		hubURL = strings.TrimRight(s.hubPublicURL, "/")
	}
	if hubURL == "" {
		scheme := "https"
		if r.TLS == nil && loopbackHost(r.Host) {
			scheme = "http"
		}
		hubURL = scheme + "://" + r.Host
	}
	if !validHubURL(hubURL) {
		writeEnterpriseErr(w, http.StatusBadRequest, "hub_url must be a valid http:// or https:// URL without shell metacharacters")
		return
	}
	ttl := time.Duration(body.TTLHours) * time.Hour
	if ttl <= 0 {
		ttl = 24 * time.Hour
	}
	op := domainauth.OperatorName(r.Context(), s.operator)
	rawTok, meta, err := s.fleetPQ.CreateEnrollmentToken(r.Context(), appfleet.CreateTokenInput{
		Label:     body.Label,
		Cluster:   cluster,
		Labels:    body.Labels,
		MaxUses:   body.MaxUses,
		TTL:       ttl,
		CreatedBy: op,
	})
	if err != nil {
		writeEnterpriseErr(w, http.StatusBadRequest, err.Error())
		return
	}
	installURL := hubURL + "/api/v1/fleet/install.sh?token=" + url.QueryEscape(rawTok)
	if cluster != "" {
		installURL += "&cluster=" + url.QueryEscape(cluster)
	}
	extra := ""
	if body.AllowRemoteActions {
		extra += " --allow-remote-actions"
	}
	if body.InsecureAllowHTTP || strings.HasPrefix(hubURL, "http://") {
		extra += " --insecure-allow-http"
	}
	cmd := "curl -fsS '" + installURL + "' | sudo sh"
	if extra != "" {
		cmd = "curl -fsS '" + installURL + "' | sudo sh -s --" + extra
	}
	s.recordFleetAudit(r.Context(), op, audit.ActFleetToken, "token:"+strconv.FormatInt(meta.ID, 10), "created "+meta.Label, "Minted Post-Quantum fleet enrollment token")
	writeEnterpriseJSON(w, http.StatusCreated, map[string]any{
		"token":           rawTok,
		"metadata":        meta,
		"install_url":     installURL,
		"install_command": cmd,
	})
}

func (s *server) handleRevokeToken(w http.ResponseWriter, r *http.Request) {
	if s.fleetPQ == nil {
		writeEnterpriseErr(w, http.StatusServiceUnavailable, "fleet security unavailable")
		return
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeEnterpriseErr(w, http.StatusBadRequest, "invalid token id")
		return
	}
	if !s.verifyTokenRevokeScope(w, r, id) {
		return
	}
	if err := s.fleetPQ.RevokeEnrollmentToken(r.Context(), id); err != nil {
		if errors.Is(err, errs.ErrNotFound) {
			writeEnterpriseErr(w, http.StatusNotFound, "token not found or already revoked")
			return
		}
		s.log.ErrorContext(r.Context(), "revoke enrollment token failed", "err", err)
		writeEnterpriseErr(w, http.StatusInternalServerError, "Failed to revoke enrollment token.")
		return
	}
	op := domainauth.OperatorName(r.Context(), s.operator)
	s.recordFleetAudit(r.Context(), op, audit.ActFleetToken, "token:"+strconv.FormatInt(id, 10), "revoked", "Revoked fleet enrollment token")
	writeEnterpriseJSON(w, http.StatusOK, map[string]any{"revoked": true, "id": id})
}

func (s *server) handleDeleteNode(w http.ResponseWriter, r *http.Request) {
	if s.fleetPQ == nil {
		writeEnterpriseErr(w, http.StatusServiceUnavailable, "fleet security unavailable")
		return
	}
	nodeID := domainfleet.NodeID(r.PathValue("id"))
	if err := s.checkNodeAccess(r.Context(), nodeID); err != nil {
		s.writeClusterScopeErr(w, err)
		return
	}
	if err := s.fleetPQ.RevokeNode(r.Context(), nodeID); err != nil {
		if errors.Is(err, errs.ErrNotFound) {
			writeEnterpriseErr(w, http.StatusNotFound, "node not found")
			return
		}
		writeEnterpriseErr(w, http.StatusBadRequest, err.Error())
		return
	}
	op := domainauth.OperatorName(r.Context(), s.operator)
	s.recordFleetAudit(r.Context(), op, audit.ActFleetRevoke, string(nodeID), "revoked credentials and closed tunnel", "Revoked managed fleet node")
	writeEnterpriseJSON(w, http.StatusOK, map[string]any{"revoked": true, "node_id": nodeID})
}
