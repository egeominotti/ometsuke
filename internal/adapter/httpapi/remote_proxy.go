package httpapi

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/egeominotti/ometsuke/internal/adapter/shared/apitypes"
	"github.com/egeominotti/ometsuke/internal/domain/firewallmap"
	domainfleet "github.com/egeominotti/ometsuke/internal/domain/fleet"
	"github.com/egeominotti/ometsuke/internal/domain/forensics"
	"github.com/egeominotti/ometsuke/internal/domain/hardening"
	"github.com/egeominotti/ometsuke/internal/domain/kernelmap"
	"github.com/egeominotti/ometsuke/internal/domain/memmap"
	"github.com/egeominotti/ometsuke/internal/domain/policy"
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
		if r.URL.Path == "/api/v1/forensics/ioc-scan" {
			nodeID := domainfleet.NodeID(nodeStr)
			if err := domainfleet.ValidateNodeID(nodeID); err != nil {
				writeEnterpriseErr(w, http.StatusBadRequest, err.Error())
				return
			}
			if err := s.checkNodeAccess(r.Context(), nodeID); err != nil {
				s.writeClusterScopeErr(w, err)
				return
			}
			s.handleRemoteIOCScan(w, r, nodeID)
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
		if err := s.checkNodeAccess(r.Context(), nodeID); err != nil {
			s.writeClusterScopeErr(w, err)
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
		payload := normalizeRemotePayload(method, rep.Payload)
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Ometsuke-Node", string(nodeID))
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(payload)
	})
}

func normalizeRemotePayload(method string, raw json.RawMessage) json.RawMessage {
	if len(raw) == 0 {
		return raw
	}
	switch method {
	case domainfleet.RPCKernelLive:
		if bytes.Contains(raw, []byte(`"CapturedAt"`)) || bytes.Contains(raw, []byte(`"KernelRelease"`)) {
			var snap kernelmap.Snapshot
			if json.Unmarshal(raw, &snap) == nil {
				if out, err := json.Marshal(kernelLiveToAPI(snap)); err == nil {
					return out
				}
			}
		}
	case domainfleet.RPCFirewallLive:
		if bytes.Contains(raw, []byte(`"CapturedAt"`)) || bytes.Contains(raw, []byte(`"TotalListeners"`)) {
			var snap firewallmap.Snapshot
			if json.Unmarshal(raw, &snap) == nil {
				if out, err := json.Marshal(firewallLiveToAPI(snap)); err == nil {
					return out
				}
			}
		}
	case domainfleet.RPCMemoryProcesses:
		if bytes.Contains(raw, []byte(`"CapturedAt"`)) || bytes.Contains(raw, []byte(`"ScannedProcesses"`)) {
			var ov memmap.HostOverview
			if json.Unmarshal(raw, &ov) == nil {
				if out, err := json.Marshal(memoryOverviewToAPI(ov)); err == nil {
					return out
				}
			}
		}
	case domainfleet.RPCMemoryProcess:
		if bytes.Contains(raw, []byte(`"CapturedAt"`)) || bytes.Contains(raw, []byte(`"MapsReadable"`)) {
			var rep memmap.ProcessReport
			if json.Unmarshal(raw, &rep) == nil {
				if out, err := json.Marshal(memoryProcessToAPI(rep)); err == nil {
					return out
				}
			}
		}
	case domainfleet.RPCForensicsSweep:
		if bytes.Contains(raw, []byte(`"CapturedAt"`)) || bytes.Contains(raw, []byte(`"RiskScore"`)) {
			var rep forensics.HostSweepReport
			if json.Unmarshal(raw, &rep) == nil {
				if out, err := json.Marshal(forensicsSweepToAPI(rep)); err == nil {
					return out
				}
			}
		}
	case domainfleet.RPCHardeningPosture:
		if bytes.Contains(raw, []byte(`"Hardened"`)) || bytes.Contains(raw, []byte(`"Checks"`)) {
			var rep hardening.Report
			if json.Unmarshal(raw, &rep) == nil {
				if out, err := json.Marshal(hardeningPostureToAPI(rep)); err == nil {
					return out
				}
			}
		}
	case domainfleet.RPCPoliciesStatus:
		if bytes.Contains(raw, []byte(`"rows"`)) {
			var doc struct {
				Node string          `json:"node"`
				Rows []policy.Status `json:"rows"`
			}
			if json.Unmarshal(raw, &doc) == nil {
				if out, err := json.Marshal(remotePoliciesToAPI(doc.Node, doc.Rows)); err == nil {
					return out
				}
			}
		}
	}
	return raw
}

func remotePoliciesToAPI(node string, statuses []policy.Status) apitypes.Policies {
	rows := make([]apitypes.PolicyRow, 0, len(statuses))
	for _, st := range statuses {
		loadedHooks := 0
		for _, hk := range st.Hooks {
			if hk.State == policy.HookLoaded {
				loadedHooks++
			}
		}
		standing := "watching"
		hookTone := apitypes.ToneSuccess
		switch {
		case st.State == policy.LoadError || st.State == policy.Error || (st.State != policy.Enabled && st.State != policy.PartlyEnabled):
			standing = "not loaded"
			hookTone = apitypes.ToneDanger
		case st.State == policy.PartlyEnabled || (len(st.Hooks) > 0 && loadedHooks < len(st.Hooks)):
			standing = "partial"
			hookTone = apitypes.ToneWarning
		case st.Mode == policy.Enforce:
			standing = "enforcing"
		}
		mem := fmt.Sprintf("%d kB", st.MemoryBytes/1024)
		rows = append(rows, apitypes.PolicyRow{
			Name:     st.Name,
			Standing: standing,
			What:     "Remote eBPF policy on " + node,
			Hooks:    fmt.Sprintf("%d/%d", loadedHooks, len(st.Hooks)),
			HookNote: string(st.State),
			HookTone: hookTone,
			Did:      fmt.Sprintf("%d posts", st.Counters.Post),
			Memory:   mem,
			Next:     apitypes.PolicyTarget{Label: "Inspect on node", To: "/nodes?node=" + url.QueryEscape(node)},
		})
	}
	noun := "policies"
	if len(rows) == 1 {
		noun = "policy"
	}
	summary := apitypes.Sentence{{Text: fmt.Sprintf("%d live Tetragon %s reported by remote node %s over PQ reverse tunnel.", len(rows), noun, node)}}
	return apitypes.Policies{Summary: summary, Rows: rows}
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
	if after, ok := strings.CutPrefix(path, "/api/v1/memory/processes/"); ok {
		pidStr := after
		if pid, err := strconv.ParseUint(pidStr, 10, 32); err == nil && pid > 0 {
			raw, _ := json.Marshal(map[string]uint32{"pid": uint32(pid)})
			return domainfleet.RPCMemoryProcess, raw, true
		}
	}
	return "", nil, false
}
