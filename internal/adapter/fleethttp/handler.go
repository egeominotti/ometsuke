// Package fleethttp exposes the multi-host hub HTTP endpoints for node agents and operators.
package fleethttp

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	appfleet "github.com/egeominotti/ometsuke/internal/app/fleet"
	domainauth "github.com/egeominotti/ometsuke/internal/domain/auth"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	domainfleet "github.com/egeominotti/ometsuke/internal/domain/fleet"
)

const (
	maxFleetBody        = 4 << 20
	maxEntriesPerIngest = 500
)

// Handler serves /api/v1/fleet/* (Post-Quantum or legacy node-token auth) and /api/v1/nodes* (operator auth).
type Handler struct {
	svc           *appfleet.Service
	nodeToken     string
	operator      string
	forensics     ForensicsStore
	pq            *appfleet.HubSecurity
	broker        *appfleet.Broker
	agentBinDir   string
	onEnrollAudit func(ctx context.Context, nodeID domainfleet.NodeID, hostname, tlsKex string)
}

// New creates a fleet hub HTTP handler.
func New(svc *appfleet.Service, nodeToken, defaultOperator string) *Handler {
	return &Handler{svc: svc, nodeToken: nodeToken, operator: defaultOperator}
}

// SetPostQuantum attaches Post-Quantum enrollment, reverse RPC broker, and binary distribution.
func (h *Handler) SetPostQuantum(sec *appfleet.HubSecurity, broker *appfleet.Broker, agentBinDir string) {
	h.pq = sec
	h.broker = broker
	h.agentBinDir = agentBinDir
}

// SetEnrollAuditHook registers an audit hook fired when a node finishes PQ enrollment.
func (h *Handler) SetEnrollAuditHook(fn func(ctx context.Context, nodeID domainfleet.NodeID, hostname, tlsKex string)) {
	h.onEnrollAudit = fn
}

// ServeHTTP dispatches fleet node agent and operator requests.
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch {
	case strings.HasPrefix(r.URL.Path, "/api/v1/fleet/"):
		h.serveAgent(w, r)
	case r.URL.Path == "/api/v1/nodes":
		h.serveNodes(w, r)
	case strings.HasPrefix(r.URL.Path, "/api/v1/nodes/"):
		h.serveNodeDetail(w, r)
	default:
		http.NotFound(w, r)
	}
}

func (h *Handler) serveAgent(w http.ResponseWriter, r *http.Request) {
	switch r.URL.Path {
	case "/api/v1/fleet/enroll":
		h.serveEnroll(w, r)
		return
	case "/api/v1/fleet/install.sh":
		h.serveInstallScript(w, r)
		return
	case "/api/v1/fleet/binary":
		h.serveBinary(w, r)
		return
	case "/api/v1/fleet/rpc/poll":
		h.serveRPCPoll(w, r)
		return
	case "/api/v1/fleet/rpc/reply":
		h.serveRPCReply(w, r)
		return
	case "/api/v1/fleet/policies/sync":
		h.servePoliciesSync(w, r)
		return
	case "/api/v1/fleet/rotate":
		h.serveRotate(w, r)
		return
	}
	switch r.URL.Path {
	case "/api/v1/fleet/heartbeat":
		if r.Method != http.MethodPost {
			writeJSONError(w, http.StatusMethodNotAllowed, "POST required")
			return
		}
		authNode, body, ok := h.decodeAgentPayload(w, r, "ometsuke-fleet-v1:agent:heartbeat")
		if !ok {
			return
		}
		var hb domainfleet.Heartbeat
		if err := json.Unmarshal(body, &hb); err != nil {
			writeJSONError(w, http.StatusBadRequest, "invalid heartbeat json")
			return
		}
		if authNode != "" && hb.NodeID != authNode {
			writeJSONError(w, http.StatusForbidden, "heartbeat node_id mismatch")
			return
		}
		if h.rejectLegacyForPQNode(w, r, authNode, hb.NodeID) {
			return
		}
		node, err := h.svc.RecordHeartbeat(r.Context(), hb)
		if err != nil {
			writeDomainError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, node)
	case "/api/v1/fleet/ingest":
		if r.Method != http.MethodPost {
			writeJSONError(w, http.StatusMethodNotAllowed, "POST required")
			return
		}
		authNode, body, ok := h.decodeAgentPayload(w, r, "ometsuke-fleet-v1:agent:ingest")
		if !ok {
			return
		}
		var batch domainfleet.IngestBatch
		if err := json.Unmarshal(body, &batch); err != nil {
			writeJSONError(w, http.StatusBadRequest, "invalid ingest batch json")
			return
		}
		if authNode != "" && batch.NodeID != authNode {
			writeJSONError(w, http.StatusForbidden, "ingest node_id mismatch")
			return
		}
		if h.rejectLegacyForPQNode(w, r, authNode, batch.NodeID) {
			return
		}
		if len(batch.Entries) > maxEntriesPerIngest {
			writeJSONError(w, http.StatusRequestEntityTooLarge, "ingest batch exceeds 500 entries")
			return
		}
		if h.pq != nil && !h.pq.AllowNodeIngest(batch.NodeID) {
			writeJSONError(w, http.StatusTooManyRequests, "node ingest rate limit exceeded")
			return
		}
		n, err := h.svc.Ingest(r.Context(), batch)
		if err != nil {
			writeDomainError(w, err)
			return
		}
		writeJSON(w, http.StatusAccepted, map[string]int{"accepted": n})
	case "/api/v1/fleet/policies":
		if !h.validNodeToken(r) {
			writeJSONError(w, http.StatusUnauthorized, "unauthorized node token")
			return
		}
		if r.Method != http.MethodGet {
			writeJSONError(w, http.StatusMethodNotAllowed, "GET required")
			return
		}
		nodeID := domainfleet.NodeID(r.URL.Query().Get("node_id"))
		if h.rejectLegacyForPQNode(w, r, "", nodeID) {
			return
		}
		policies, err := h.svc.DesiredPolicies(r.Context(), nodeID)
		if err != nil {
			writeDomainError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"policies": policies})
	case "/api/v1/fleet/forensics":
		h.serveAgentForensics(w, r)
	default:
		http.NotFound(w, r)
	}
}

func (h *Handler) serveNodes(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSONError(w, http.StatusMethodNotAllowed, "GET required")
		return
	}
	nodes, err := h.svc.ListNodes(r.Context())
	if err != nil {
		writeDomainError(w, err)
		return
	}
	if nodes == nil {
		nodes = []domainfleet.Node{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"nodes": nodes})
}

func (h *Handler) serveNodeDetail(w http.ResponseWriter, r *http.Request) {
	rest := strings.TrimPrefix(r.URL.Path, "/api/v1/nodes/")
	nodeIDStr, sub, hasSub := strings.Cut(rest, "/")
	nodeID := domainfleet.NodeID(nodeIDStr)
	if !hasSub {
		if r.Method != http.MethodGet {
			writeJSONError(w, http.StatusMethodNotAllowed, "GET required")
			return
		}
		node, err := h.svc.GetNode(r.Context(), nodeID)
		if err != nil {
			writeDomainError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, node)
		return
	}
	if sub == "policies" {
		switch r.Method {
		case http.MethodGet:
			policies, err := h.svc.DesiredPolicies(r.Context(), nodeID)
			if err != nil {
				writeDomainError(w, err)
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"policies": policies})
		case http.MethodPost:
			var p domainfleet.DesiredPolicy
			if err := decodeJSON(r, &p); err != nil {
				writeJSONError(w, http.StatusBadRequest, "invalid policy json")
				return
			}
			if nodeID != "all" {
				p.NodeID = nodeID
			}
			p.SealedBy = domainauth.OperatorName(r.Context(), h.operator)
			if err := h.svc.AssignPolicy(r.Context(), p); err != nil {
				writeDomainError(w, err)
				return
			}
			writeJSON(w, http.StatusCreated, p)
		default:
			writeJSONError(w, http.StatusMethodNotAllowed, "GET or POST required")
		}
		return
	}
	http.NotFound(w, r)
}

func (h *Handler) validNodeToken(r *http.Request) bool {
	if h.nodeToken == "" {
		return false
	}
	got := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	if got == r.Header.Get("Authorization") || got == "" {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(got), []byte(h.nodeToken)) == 1
}

func readLimitedBody(r *http.Request) ([]byte, error) {
	return io.ReadAll(io.LimitReader(r.Body, maxFleetBody))
}

func decodeJSON(r *http.Request, dst any) error {
	body, err := readLimitedBody(r)
	if err != nil {
		return err
	}
	return json.Unmarshal(body, dst)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeJSONError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]any{"status": status, "title": msg})
}

func writeDomainError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, errs.ErrNotFound):
		writeJSONError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, errs.ErrInvalid), errors.Is(err, errs.ErrSealRequired):
		writeJSONError(w, http.StatusBadRequest, err.Error())
	default:
		writeJSONError(w, http.StatusInternalServerError, "internal error")
	}
}
