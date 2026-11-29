package httpapi

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	domainfleet "github.com/egeominotti/ometsuke/internal/domain/fleet"
)

// remoteNodeProxy intercepts live host-inspection GET routes carrying ?node=<id>
// and proxies them over the Post-Quantum outbound Reverse RPC broker.
// Requests without ?node= (or for non-proxied routes) pass through unchanged.
func (s *server) remoteNodeProxy(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			next.ServeHTTP(w, r)
			return
		}
		nodeStr := strings.TrimSpace(r.URL.Query().Get("node"))
		if nodeStr == "" {
			next.ServeHTTP(w, r)
			return
		}
		method, params, ok := matchRemoteProxyRoute(r.URL.Path)
		if !ok {
			next.ServeHTTP(w, r)
			return
		}
		nodeID := domainfleet.NodeID(nodeStr)
		if err := domainfleet.ValidateNodeID(nodeID); err != nil {
			writeEnterpriseErr(w, http.StatusBadRequest, err.Error())
			return
		}
		if s.fleetBroker == nil {
			writeEnterpriseErr(w, http.StatusServiceUnavailable, "remote fleet RPC broker is not configured")
			return
		}
		rep, err := s.fleetBroker.Call(r.Context(), nodeID, method, params)
		if err != nil {
			writeEnterpriseErr(w, http.StatusServiceUnavailable, err.Error())
			return
		}
		if rep.Status >= 400 {
			msg := rep.Error
			if msg == "" {
				msg = "remote node returned error"
			}
			writeEnterpriseErr(w, rep.Status, msg)
			return
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Ometsuke-Node", string(nodeID))
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(rep.Payload)
	})
}

func matchRemoteProxyRoute(path string) (string, json.RawMessage, bool) {
	switch path {
	case "/api/v1/kernel/live":
		return domainfleet.RPCKernelLive, nil, true
	case "/api/v1/firewall/live":
		return domainfleet.RPCFirewallLive, nil, true
	case "/api/v1/memory/processes":
		return domainfleet.RPCMemoryProcesses, nil, true
	case "/api/v1/forensics/sweep":
		return domainfleet.RPCForensicsSweep, nil, true
	case "/api/v1/forensics/fim":
		return domainfleet.RPCForensicsFIM, nil, true
	case "/api/v1/hardening/posture":
		return domainfleet.RPCHardeningPosture, nil, true
	case "/api/v1/policies":
		return domainfleet.RPCPoliciesStatus, nil, true
	}
	if strings.HasPrefix(path, "/api/v1/memory/processes/") {
		pidStr := strings.TrimPrefix(path, "/api/v1/memory/processes/")
		if pid, err := strconv.ParseUint(pidStr, 10, 32); err == nil && pid > 0 {
			raw, _ := json.Marshal(map[string]uint32{"pid": uint32(pid)})
			return domainfleet.RPCMemoryProcess, raw, true
		}
	}
	return "", nil, false
}
