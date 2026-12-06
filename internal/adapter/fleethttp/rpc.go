package fleethttp

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"time"

	domainfleet "github.com/egeominotti/ometsuke/internal/domain/fleet"
)

const rpcLongPollWait = 20 * time.Second

func (h *Handler) serveRPCPoll(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSONError(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	if h.pq == nil || h.broker == nil {
		writeJSONError(w, http.StatusServiceUnavailable, "reverse rpc broker not configured")
		return
	}
	cred, _, ok := h.verifyPQRequest(w, r, "ometsuke-fleet-v1:agent:rpc-poll")
	if !ok {
		return
	}
	pollCtx, cancel := context.WithTimeout(r.Context(), rpcLongPollWait)
	defer cancel()

	req, err := h.broker.Poll(pollCtx, cred.NodeID)
	if err != nil {
		writeJSONError(w, http.StatusGone, err.Error())
		return
	}
	if req == nil {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	env, err := h.pq.SealRPCRequest(r.Context(), *req)
	if err != nil {
		h.broker.DeliverReply(domainfleet.RPCReply{
			RequestID: req.ID,
			NodeID:    cred.NodeID,
			Status:    http.StatusInternalServerError,
			Error:     "failed to seal rpc request",
		})
		writeJSONError(w, http.StatusInternalServerError, "failed to seal rpc request")
		return
	}
	writeJSON(w, http.StatusOK, env)
}

func (h *Handler) serveRPCReply(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSONError(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	if h.pq == nil || h.broker == nil {
		writeJSONError(w, http.StatusServiceUnavailable, "reverse rpc broker not configured")
		return
	}
	cred, payload, ok := h.verifyPQRequest(w, r, "ometsuke-fleet-v1:agent:rpc-reply")
	if !ok {
		return
	}
	var reply domainfleet.RPCReply
	if err := json.Unmarshal(payload, &reply); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid rpc reply payload")
		return
	}
	if reply.NodeID != "" && reply.NodeID != cred.NodeID {
		writeJSONError(w, http.StatusForbidden, "rpc reply node_id mismatch")
		return
	}
	reply.NodeID = cred.NodeID
	opened, err := h.pq.OpenRPCReply(reply)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "failed to open hpke rpc reply")
		return
	}
	delivered := h.broker.DeliverReply(opened)
	writeJSON(w, http.StatusAccepted, map[string]bool{"delivered": delivered})
}

func (h *Handler) servePoliciesSync(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSONError(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	cred, _, ok := h.verifyPQRequest(w, r, "ometsuke-fleet-v1:agent:policies-sync")
	if !ok {
		return
	}
	policies, err := h.svc.DesiredPolicies(r.Context(), cred.NodeID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	raw, err := json.Marshal(map[string]any{"policies": policies})
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "marshal policies failed")
		return
	}
	var reqID [8]byte
	_, _ = rand.Read(reqID[:])
	env, err := h.pq.SealRPCRequest(r.Context(), domainfleet.RPCRequest{
		ID:        "pol-sync-" + hex.EncodeToString(reqID[:]),
		NodeID:    cred.NodeID,
		Method:    "policies_sync",
		Params:    raw,
		IssuedAt:  time.Now().UTC(),
		ExpiresAt: time.Now().UTC().Add(30 * time.Second),
	})
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "seal policies failed")
		return
	}
	writeJSON(w, http.StatusOK, env)
}
