package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/audit"
	domainauth "github.com/egeominotti/ometsuke/internal/domain/auth"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	domainfleet "github.com/egeominotti/ometsuke/internal/domain/fleet"
	"github.com/egeominotti/ometsuke/internal/domain/seal"
)

// FourEyesStore optionally persists Four-Eyes cryptographic seal approvals.
type FourEyesStore interface {
	CreateFourEyesApproval(ctx context.Context, a seal.Approval) error
	GetFourEyesApproval(ctx context.Context, id string) (seal.Approval, error)
	ListFourEyesApprovals(ctx context.Context, status string, limit int) ([]seal.Approval, error)
	UpdateFourEyesApproval(ctx context.Context, a seal.Approval) error
}

func (s *server) fourEyesStore() (FourEyesStore, bool) {
	if s.enterprise == nil {
		return nil, false
	}
	st, ok := s.enterprise.(FourEyesStore)
	return st, ok
}

// resolveFourEyesActor binds authenticated requests strictly to the verified identity,
// ignoring untrusted body.Actor so one user cannot spoof a second operator to self-approve.
// In unauthenticated local loopback mode, body.Actor falls back to the configured operator.
func (s *server) resolveFourEyesActor(ctx context.Context, bodyActor string) string {
	if id, ok := domainauth.FromContext(ctx); ok {
		return firstNonEmpty(id.AuditName(), id.Subject)
	}
	return firstNonEmpty(strings.TrimSpace(bodyActor), s.operator)
}

func (s *server) checkFourEyesScope(ctx context.Context, nodeID string) error {
	nid := strings.TrimSpace(nodeID)
	if nid == "" {
		if len(domainauth.ContextAllowedClusters(ctx)) > 0 {
			return fmt.Errorf("%w: tenant cluster scope forbids global Four-Eyes approvals", errs.ErrSealRequired)
		}
		return nil
	}
	return s.checkNodeAccess(ctx, domainfleet.NodeID(nid))
}

func (s *server) handleListFourEyes(w http.ResponseWriter, r *http.Request) {
	st, ok := s.fourEyesStore()
	if !ok {
		writeEnterpriseJSON(w, http.StatusOK, map[string]any{
			"require_four_eyes": s.requireFourEyes,
			"approvals":         []seal.Approval{},
		})
		return
	}
	wantStatus := strings.TrimSpace(r.URL.Query().Get("status"))
	list, err := st.ListFourEyesApprovals(r.Context(), wantStatus, 100)
	if err != nil {
		writeEnterpriseErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	if allowed, scoped := s.allowedNodeSet(r.Context()); scoped {
		filtered := make([]seal.Approval, 0, len(list))
		for _, a := range list {
			if nid := strings.TrimSpace(a.NodeID); nid != "" && allowed[nid] {
				filtered = append(filtered, a)
			}
		}
		list = filtered
	}
	now := time.Now().UTC()
	out := make([]seal.Approval, 0, len(list))
	for _, a := range list {
		a.Status = a.EffectiveStatus(now)
		if wantStatus != "" && string(a.Status) != wantStatus {
			continue
		}
		out = append(out, a)
	}
	writeEnterpriseJSON(w, http.StatusOK, map[string]any{
		"require_four_eyes": s.requireFourEyes,
		"approvals":         out,
	})
}

func (s *server) handleCreateFourEyes(w http.ResponseWriter, r *http.Request) {
	st, ok := s.fourEyesStore()
	if !ok {
		writeEnterpriseErr(w, http.StatusServiceUnavailable, "Four-Eyes seal store unavailable.")
		return
	}
	var body struct {
		Kind       string `json:"kind"`
		Subject    string `json:"subject"`
		NodeID     string `json:"node_id"`
		Payload    string `json:"payload"`
		Reason     string `json:"reason"`
		Actor      string `json:"actor"`
		TTLMinutes int    `json:"ttl_minutes"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&body); err != nil {
		writeEnterpriseErr(w, http.StatusBadRequest, "Invalid JSON payload.")
		return
	}
	if err := s.checkFourEyesScope(r.Context(), body.NodeID); err != nil {
		s.writeClusterScopeErr(w, err)
		return
	}
	actor := s.resolveFourEyesActor(r.Context(), body.Actor)
	ttl := time.Duration(body.TTLMinutes) * time.Minute
	a, err := seal.NewApproval(time.Now().UTC(), seal.CreateRequest{
		Kind: body.Kind, Subject: body.Subject, NodeID: body.NodeID,
		Payload: body.Payload, Reason: body.Reason, RequestedBy: actor, TTL: ttl,
	})
	if err != nil {
		writeEnterpriseErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := st.CreateFourEyesApproval(r.Context(), a); err != nil {
		writeEnterpriseErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	s.recordGovernanceAudit(r.Context(), actor, audit.Approved, audit.ActFourEyesRequest, a.Subject, a.ID, a.Reason)
	writeEnterpriseJSON(w, http.StatusCreated, a)
}

func (s *server) handleCosignFourEyes(w http.ResponseWriter, r *http.Request) {
	st, ok := s.fourEyesStore()
	if !ok {
		writeEnterpriseErr(w, http.StatusServiceUnavailable, "Four-Eyes seal store unavailable.")
		return
	}
	id := strings.TrimSpace(r.PathValue("id"))
	existing, err := st.GetFourEyesApproval(r.Context(), id)
	if err != nil {
		code := http.StatusInternalServerError
		if errors.Is(err, errs.ErrNotFound) {
			code = http.StatusNotFound
		}
		writeEnterpriseErr(w, code, err.Error())
		return
	}
	if err := s.checkFourEyesScope(r.Context(), existing.NodeID); err != nil {
		s.writeClusterScopeErr(w, err)
		return
	}
	var body struct {
		Actor        string `json:"actor"`
		Reason       string `json:"reason"`
		SignatureAlg string `json:"signature_alg"`
		PublicKeyHex string `json:"public_key_hex"`
		SignatureHex string `json:"signature_hex"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&body); err != nil {
		writeEnterpriseErr(w, http.StatusBadRequest, "Invalid JSON payload.")
		return
	}
	actor := s.resolveFourEyesActor(r.Context(), body.Actor)
	updated, err := existing.Cosign(time.Now().UTC(), seal.CosignRequest{
		CosignedBy: actor, Reason: body.Reason,
		SignatureAlg: body.SignatureAlg, PublicKeyHex: body.PublicKeyHex, SignatureHex: body.SignatureHex,
	})
	if err != nil {
		writeEnterpriseErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := st.UpdateFourEyesApproval(r.Context(), updated); err != nil {
		code := http.StatusInternalServerError
		if errors.Is(err, errs.ErrConflict) {
			code = http.StatusConflict
		}
		writeEnterpriseErr(w, code, err.Error())
		return
	}
	s.recordGovernanceAudit(r.Context(), actor, audit.Approved, audit.ActFourEyesCosign, updated.Subject,
		fmt.Sprintf("%s crypto=%v", updated.ID, updated.VerifiedCrypto), updated.CosignReason)
	writeEnterpriseJSON(w, http.StatusOK, updated)
}

func (s *server) handleRejectFourEyes(w http.ResponseWriter, r *http.Request) {
	st, ok := s.fourEyesStore()
	if !ok {
		writeEnterpriseErr(w, http.StatusServiceUnavailable, "Four-Eyes seal store unavailable.")
		return
	}
	existing, err := st.GetFourEyesApproval(r.Context(), strings.TrimSpace(r.PathValue("id")))
	if err != nil {
		code := http.StatusInternalServerError
		if errors.Is(err, errs.ErrNotFound) {
			code = http.StatusNotFound
		}
		writeEnterpriseErr(w, code, err.Error())
		return
	}
	if err := s.checkFourEyesScope(r.Context(), existing.NodeID); err != nil {
		s.writeClusterScopeErr(w, err)
		return
	}
	var body struct {
		Actor  string `json:"actor"`
		Reason string `json:"reason"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&body); err != nil {
		writeEnterpriseErr(w, http.StatusBadRequest, "Invalid JSON payload.")
		return
	}
	actor := s.resolveFourEyesActor(r.Context(), body.Actor)
	updated, err := existing.Reject(time.Now().UTC(), actor, body.Reason)
	if err != nil {
		writeEnterpriseErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := st.UpdateFourEyesApproval(r.Context(), updated); err != nil {
		code := http.StatusInternalServerError
		if errors.Is(err, errs.ErrConflict) {
			code = http.StatusConflict
		}
		writeEnterpriseErr(w, code, err.Error())
		return
	}
	s.recordGovernanceAudit(r.Context(), actor, audit.Rejected, audit.ActFourEyesReject, updated.Subject, updated.ID, updated.CosignReason)
	writeEnterpriseJSON(w, http.StatusOK, updated)
}
