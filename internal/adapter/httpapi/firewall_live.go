package httpapi

import (
	"context"
	"os"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/shared/apitypes"
	"github.com/egeominotti/ometsuke/internal/domain/firewallmap"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

// LiveSocketReader reads live host sockets from /proc/net/{tcp,tcp6,udp}.
type LiveSocketReader func() ([]firewallmap.SocketInfo, bool)

func (s *server) GetFirewallLive(ctx context.Context, _ apitypes.GetFirewallLiveRequestObject) (apitypes.GetFirewallLiveResponseObject, error) {
	if err := s.requireGlobalCtx(ctx, "tenant cluster scope requires specifying an allowed ?node=<id> for firewall live inspection"); err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	host, _ := os.Hostname()
	var sockets []firewallmap.SocketInfo
	live := false
	if s.liveSockets != nil {
		sockets, live = s.liveSockets()
	}
	var gates []firewallmap.WorkloadGate
	if s.egress != nil {
		if view, err := s.egress.ViewGeneration(ctx, "", "", time.Time{}, time.Time{}); err == nil {
			for i, t := range view.Targets {
				mode := "inactive"
				ruleCount := 0
				if i < 24 {
					if detail, derr := s.egress.ViewGeneration(ctx, t.Key, "", time.Time{}, time.Time{}); derr == nil {
						if detail.Status.Mode != "" && detail.Status.Mode != "unknown" {
							mode = string(detail.Status.Mode)
						}
						ruleCount = len(detail.Rules)
					}
				}
				gates = append(gates, firewallmap.WorkloadGate{
					Key:       t.Key,
					Name:      t.Name,
					Kind:      string(t.Kind),
					Mode:      mode,
					RuleCount: ruleCount,
				})
			}
		}
	}
	page, err := s.viewer.Entries(ctx, ledger.Query{
		Kinds: []ledger.Kind{ledger.KindKprobe, ledger.KindLSM},
		Limit: ledger.MaxLimit,
	})
	if err != nil {
		return nil, err
	}
	containers, err := s.viewer.Containers(ctx)
	if err != nil {
		return nil, err
	}
	names := make(map[ledger.ContainerID]string, len(containers))
	for _, c := range containers {
		if c.Name != "" {
			names[c.ID] = c.Name
		}
	}
	snap := firewallmap.BuildSnapshot(now, host, live, sockets, gates, page.Entries, names)
	return firewallLiveToAPI(snap), nil
}

func firewallLiveToAPI(snap firewallmap.Snapshot) apitypes.GetFirewallLive200JSONResponse {
	workloads := make([]apitypes.FirewallWorkloadGate, 0, len(snap.Workloads))
	for _, w := range snap.Workloads {
		workloads = append(workloads, apitypes.FirewallWorkloadGate{
			Key:       w.Key,
			Name:      w.Name,
			Kind:      w.Kind,
			Mode:      w.Mode,
			RuleCount: w.RuleCount,
			Flows:     w.Flows,
			Flagged:   w.Flagged,
			Blocked:   w.Blocked,
		})
	}
	flows := make([]apitypes.FirewallFlowEdge, 0, len(snap.Flows))
	for _, f := range snap.Flows {
		flows = append(flows, apitypes.FirewallFlowEdge{
			ID:           f.ID,
			Workload:     f.Workload,
			WorkloadKind: f.WorkloadKind,
			ContainerID:  f.ContainerID,
			PID:          int64(f.PID),
			Binary:       f.Binary,
			Protocol:     f.Protocol,
			DestAddr:     f.DestAddr,
			DestPort:     f.DestPort,
			DestClass:    f.DestClass,
			Verdict:      apitypes.FirewallVerdict(f.Verdict),
			Policy:       f.Policy,
			Hook:         f.Hook,
			Hits:         f.Hits,
			LastAt:       f.LastAt,
		})
	}
	listeners := make([]apitypes.FirewallSocketInfo, 0, len(snap.Listeners))
	for _, l := range snap.Listeners {
		listeners = append(listeners, apitypes.FirewallSocketInfo{
			Protocol:   l.Protocol,
			LocalAddr:  l.LocalAddr,
			LocalPort:  l.LocalPort,
			RemoteAddr: l.RemoteAddr,
			RemotePort: l.RemotePort,
			State:      l.State,
			Scope:      apitypes.FirewallSocketInfoScope(l.Scope),
		})
	}
	return apitypes.GetFirewallLive200JSONResponse{
		CapturedAt:       snap.CapturedAt,
		Hostname:         snap.Hostname,
		Live:             snap.Live,
		TotalFlows:       snap.TotalFlows,
		AllowedFlows:     snap.AllowedFlows,
		ObservedFlows:    snap.ObservedFlows,
		FlaggedFlows:     snap.FlaggedFlows,
		BlockedFlows:     snap.BlockedFlows,
		TotalListeners:   snap.TotalListeners,
		ExposedListeners: snap.ExposedListeners,
		Workloads:        workloads,
		Flows:            flows,
		Listeners:        listeners,
	}
}
