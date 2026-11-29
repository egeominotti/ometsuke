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
	q := domainfleet.NodeQuery{
		Q:       r.URL.Query().Get("q"),
		Cluster: r.URL.Query().Get("cluster"),
		Status:  r.URL.Query().Get("status"),
		Cursor:  r.URL.Query().Get("cursor"),
		Limit:   limit,
	}
	var tunnels map[domainfleet.NodeID]bool
	if s.fleetBroker != nil {
		tunnels = s.fleetBroker.OnlineTunnels()
	}
	page, err := s.fleetSvc.QueryNodesPage(r.Context(), q, tunnels)
	if err != nil {
		writeEnterpriseErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeEnterpriseJSON(w, http.StatusOK, page)
}

func (s *server) handleListTokens(w http.ResponseWriter, r *http.Request) {
	if s.fleetPQ == nil {
		writeEnterpriseJSON(w, http.StatusOK, map[string]any{"tokens": []any{}, "hub_public_url": s.hubPublicURL, "ssh_deploy_allowed": s.sshAllowed(r)})
		return
	}
	list, err := s.fleetPQ.ListEnrollmentTokens(r.Context())
	if err != nil {
		writeEnterpriseErr(w, http.StatusInternalServerError, err.Error())
		return
	}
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
	ttl := time.Duration(body.TTLHours) * time.Hour
	if ttl <= 0 {
		ttl = 24 * time.Hour
	}
	op := domainauth.OperatorName(r.Context(), s.operator)
	rawTok, meta, err := s.fleetPQ.CreateEnrollmentToken(r.Context(), appfleet.CreateTokenInput{
		Label:     body.Label,
		Cluster:   body.Cluster,
		Labels:    body.Labels,
		MaxUses:   body.MaxUses,
		TTL:       ttl,
		CreatedBy: op,
	})
	if err != nil {
		writeEnterpriseErr(w, http.StatusBadRequest, err.Error())
		return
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
	installURL := hubURL + "/api/v1/fleet/install.sh?token=" + url.QueryEscape(rawTok)
	if body.Cluster != "" {
		installURL += "&cluster=" + url.QueryEscape(body.Cluster)
	}
	extra := ""
	if body.AllowRemoteActions {
		extra += " --allow-remote-actions"
	}
	if body.InsecureAllowHTTP || strings.HasPrefix(hubURL, "http://") {
		extra += " --insecure-allow-http"
	}
	cmd := "curl -fsSL '" + installURL + "' | sudo sh"
	if extra != "" {
		cmd = "curl -fsSL '" + installURL + "' | sudo sh -s --" + extra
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
	if err := s.fleetPQ.RevokeEnrollmentToken(r.Context(), id); err != nil {
		if errors.Is(err, errs.ErrNotFound) {
			writeEnterpriseErr(w, http.StatusNotFound, "token not found or already revoked")
			return
		}
		writeEnterpriseErr(w, http.StatusInternalServerError, err.Error())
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

func (s *server) handleStartSSHDeploy(w http.ResponseWriter, r *http.Request) {
	if s.sshDeploy == nil {
		writeEnterpriseErr(w, http.StatusServiceUnavailable, "SSH deploy runner unavailable")
		return
	}
	if !s.sshAllowed(r) {
		writeEnterpriseErr(w, http.StatusForbidden, "SSH deploy is disabled on non-loopback hubs unless -allow-ssh-deploy is enabled")
		return
	}
	var body struct {
		Targets    []string `json:"targets"`
		JumpHost   string   `json:"jump_host"`
		PrivateKey string   `json:"private_key"`
		InstallURL string   `json:"install_url"`
		ExtraArgs  string   `json:"extra_args"`
		Reason     string   `json:"reason"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeEnterpriseErr(w, http.StatusBadRequest, "invalid json body")
		return
	}
	if strings.TrimSpace(body.Reason) == "" {
		writeEnterpriseErr(w, http.StatusBadRequest, "operator seal reason is required for SSH deployment")
		return
	}
	op := domainauth.OperatorName(r.Context(), s.operator)
	job, err := s.sshDeploy.StartJob(context.WithoutCancel(r.Context()), body.Targets, body.JumpHost, body.PrivateKey, body.InstallURL, body.ExtraArgs, op, body.Reason)
	if err != nil {
		writeEnterpriseErr(w, http.StatusBadRequest, err.Error())
		return
	}
	s.recordFleetAudit(r.Context(), op, audit.ActFleetSSHDeploy, strconv.Itoa(len(body.Targets))+" host(s)", strings.Join(body.Targets, ","), body.Reason)
	writeEnterpriseJSON(w, http.StatusAccepted, job)
}

func (s *server) handleGetSSHDeploy(w http.ResponseWriter, r *http.Request) {
	if s.sshDeploy == nil {
		writeEnterpriseErr(w, http.StatusServiceUnavailable, "SSH deploy runner unavailable")
		return
	}
	job, ok := s.sshDeploy.GetJob(r.URL.Query().Get("job_id"))
	if !ok {
		writeEnterpriseErr(w, http.StatusNotFound, "ssh deploy job not found")
		return
	}
	writeEnterpriseJSON(w, http.StatusOK, job)
}

func (s *server) handleRemoteNodeAction(w http.ResponseWriter, r *http.Request) {
	if s.fleetBroker == nil {
		writeEnterpriseErr(w, http.StatusServiceUnavailable, "reverse rpc broker unavailable")
		return
	}
	nodeID := domainfleet.NodeID(r.PathValue("id"))
	var body domainfleet.RemoteActionRequest
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeEnterpriseErr(w, http.StatusBadRequest, "invalid json body")
		return
	}
	if strings.TrimSpace(body.Reason) == "" {
		writeEnterpriseErr(w, http.StatusBadRequest, "operator seal reason is required")
		return
	}
	body.SealedBy = domainauth.OperatorName(r.Context(), s.operator)
	raw, _ := json.Marshal(body)
	rep, err := s.fleetBroker.Call(r.Context(), nodeID, domainfleet.RPCExecuteAction, raw)
	if err != nil {
		writeEnterpriseErr(w, http.StatusServiceUnavailable, err.Error())
		return
	}
	if rep.Status >= 400 {
		writeEnterpriseErr(w, rep.Status, rep.Error)
		return
	}
	s.recordFleetAudit(r.Context(), body.SealedBy, audit.ActFleetRemoteAction, string(nodeID), body.Kind, body.Reason)
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(rep.Payload)
}

func (s *server) recordFleetAudit(ctx context.Context, op string, act audit.Action, subject, detail, reason string) {
	if s.fleetAudit == nil {
		return
	}
	now := time.Now().UTC()
	if strings.TrimSpace(op) == "" {
		op = "operator"
	}
	if strings.TrimSpace(reason) == "" {
		reason = detail
	}
	if seal, err := audit.NewSeal(audit.Operator(op), now, audit.Approved, reason, ""); err == nil {
		s.fleetAudit(ctx, audit.Sealed(seal, act, subject, detail))
		return
	}
	s.fleetAudit(ctx, audit.ByOmetsuke(now, act, subject, detail, reason))
}

func (s *server) sshAllowed(r *http.Request) bool {
	if s.allowSSHDeploy {
		return true
	}
	return s.auth == nil && loopbackHost(r.Host)
}
