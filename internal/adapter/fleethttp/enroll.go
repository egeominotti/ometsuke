package fleethttp

import (
	"crypto/tls"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"strings"

	appfleet "github.com/egeominotti/ometsuke/internal/app/fleet"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	domainfleet "github.com/egeominotti/ometsuke/internal/domain/fleet"
	"github.com/egeominotti/ometsuke/internal/domain/pqc"
)

func (h *Handler) serveEnroll(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSONError(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	if h.pq == nil {
		writeJSONError(w, http.StatusServiceUnavailable, "Post-Quantum enrollment not configured")
		return
	}
	if !h.pq.AllowEnrollIP(clientIP(r)) {
		writeJSONError(w, http.StatusTooManyRequests, "enrollment rate limit exceeded")
		return
	}
	var in appfleet.EnrollInput
	if err := decodeJSON(r, &in); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid enrollment json")
		return
	}
	in.TLSKex = tlsCurveName(r.TLS)
	resp, err := h.pq.EnrollNode(r.Context(), in)
	if err != nil {
		if errors.Is(err, errs.ErrConflict) {
			writeJSONError(w, http.StatusConflict, err.Error())
			return
		}
		writeDomainError(w, err)
		return
	}
	if h.onEnrollAudit != nil {
		h.onEnrollAudit(r.Context(), resp.NodeID, in.Hostname, in.TLSKex)
	}
	writeJSON(w, http.StatusCreated, resp)
}

func (h *Handler) serveRotate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSONError(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	if h.pq == nil {
		writeJSONError(w, http.StatusServiceUnavailable, "Post-Quantum security not configured")
		return
	}
	cred, payload, ok := h.verifyPQRequest(w, r, "ometsuke-fleet-v1:agent:rotate")
	if !ok {
		return
	}
	var in appfleet.RotateInput
	if err := json.Unmarshal(payload, &in); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid rotate payload")
		return
	}
	resp, err := h.pq.RotateNode(r.Context(), cred, in)
	if err != nil {
		if errors.Is(err, errs.ErrConflict) {
			writeJSONError(w, http.StatusConflict, "concurrent key rotation conflict; retry with active credentials")
			return
		}
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

// rejectLegacyForPQNode prevents a holder of the legacy shared node token from
// impersonating a node that is (or was ever) enrolled with Post-Quantum credentials.
func (h *Handler) rejectLegacyForPQNode(w http.ResponseWriter, r *http.Request, authNode, targetNode domainfleet.NodeID) bool {
	if authNode != "" || h.pq == nil || targetNode == "" {
		return false
	}
	hasPQ, err := h.pq.HasPQCredHistory(r.Context(), targetNode)
	if err != nil {
		writeJSONError(w, http.StatusServiceUnavailable, "failed to verify node Post-Quantum credential state")
		return true
	}
	if hasPQ {
		writeJSONError(w, http.StatusUnauthorized, "node requires Post-Quantum signed envelope authentication")
		return true
	}
	return false
}

// verifyPQRequest authenticates a Post-Quantum composite SignedEnvelope + per-node bearer token.
func (h *Handler) verifyPQRequest(w http.ResponseWriter, r *http.Request, ctxLabel string) (domainfleet.NodeCredential, []byte, bool) {
	if h.pq == nil {
		writeJSONError(w, http.StatusUnauthorized, "Post-Quantum auth unavailable")
		return domainfleet.NodeCredential{}, nil, false
	}
	tok := bearerToken(r)
	if tok == "" {
		writeJSONError(w, http.StatusUnauthorized, "missing bearer token")
		return domainfleet.NodeCredential{}, nil, false
	}
	var env pqc.SignedEnvelope
	if err := decodeJSON(r, &env); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid signed envelope")
		return domainfleet.NodeCredential{}, nil, false
	}
	if env.NodeID != "" && !h.pq.AllowNodeRPC(domainfleet.NodeID(env.NodeID)) {
		writeJSONError(w, http.StatusTooManyRequests, "node request rate limit exceeded")
		return domainfleet.NodeCredential{}, nil, false
	}
	cred, err := h.pq.VerifyAgentEnvelope(r.Context(), tok, ctxLabel, env)
	if err != nil {
		writeJSONError(w, http.StatusUnauthorized, "post-quantum authentication failed: "+err.Error())
		return domainfleet.NodeCredential{}, nil, false
	}
	if curve := tlsCurveName(r.TLS); curve != "" {
		h.pq.RecordTLSKex(r.Context(), cred.NodeID, curve)
	}
	return cred, []byte(env.Payload), true
}

// decodeAgentPayload supports BOTH Post-Quantum composite envelopes (preferred) and legacy shared-token JSON.
func (h *Handler) decodeAgentPayload(w http.ResponseWriter, r *http.Request, ctxLabel string) (domainfleet.NodeID, []byte, bool) {
	tok := bearerToken(r)
	if tok == "" {
		writeJSONError(w, http.StatusUnauthorized, "unauthorized node token")
		return "", nil, false
	}
	body, err := readLimitedBody(r)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid request body")
		return "", nil, false
	}
	// Try Post-Quantum SignedEnvelope when suite is present.
	var peek struct {
		Suite string `json:"suite"`
	}
	if h.pq != nil && json.Unmarshal(body, &peek) == nil && peek.Suite != "" {
		var env pqc.SignedEnvelope
		if err := json.Unmarshal(body, &env); err != nil {
			writeJSONError(w, http.StatusBadRequest, "invalid pq envelope")
			return "", nil, false
		}
		if env.NodeID != "" && !h.pq.AllowNodeRPC(domainfleet.NodeID(env.NodeID)) {
			writeJSONError(w, http.StatusTooManyRequests, "node request rate limit exceeded")
			return "", nil, false
		}
		cred, err := h.pq.VerifyAgentEnvelope(r.Context(), tok, ctxLabel, env)
		if err != nil {
			writeJSONError(w, http.StatusUnauthorized, "post-quantum authentication failed: "+err.Error())
			return "", nil, false
		}
		if curve := tlsCurveName(r.TLS); curve != "" {
			h.pq.RecordTLSKex(r.Context(), cred.NodeID, curve)
		}
		return cred.NodeID, []byte(env.Payload), true
	}
	if h.validNodeToken(r) {
		return "", body, true
	}
	writeJSONError(w, http.StatusUnauthorized, "unauthorized node token")
	return "", nil, false
}

func bearerToken(r *http.Request) string {
	auth := r.Header.Get("Authorization")
	if !strings.HasPrefix(auth, "Bearer ") {
		return ""
	}
	return strings.TrimSpace(strings.TrimPrefix(auth, "Bearer "))
}

func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func tlsCurveName(st *tls.ConnectionState) string {
	if st == nil {
		return ""
	}
	switch st.CurveID {
	case tls.X25519MLKEM768:
		return "X25519MLKEM768"
	case tls.SecP256r1MLKEM768:
		return "SecP256r1MLKEM768"
	case tls.SecP384r1MLKEM1024:
		return "SecP384r1MLKEM1024"
	case tls.MLKEM1024:
		return "MLKEM1024"
	case tls.X25519:
		return "X25519"
	case tls.CurveP256:
		return "P-256"
	case tls.CurveP384:
		return "P-384"
	default:
		return ""
	}
}
