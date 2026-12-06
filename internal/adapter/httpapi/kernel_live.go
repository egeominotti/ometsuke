package httpapi

import (
	"context"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/shared/apitypes"
	"github.com/egeominotti/ometsuke/internal/domain/kernelmap"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

// KernelLiveReader captures a live Linux /proc snapshot of kernel threads, user processes and modules.
type KernelLiveReader func() kernelmap.Snapshot

func (s *server) GetKernelLive(ctx context.Context, _ apitypes.GetKernelLiveRequestObject) (apitypes.GetKernelLiveResponseObject, error) {
	if err := s.requireGlobalCtx(ctx, "tenant cluster scope requires specifying an allowed ?node=<id> for kernel live inspection"); err != nil {
		return nil, err
	}
	snap := kernelmap.Snapshot{
		CapturedAt:  time.Now().UTC(),
		KernelNodes: []kernelmap.ProcessNode{},
		UserNodes:   []kernelmap.ProcessNode{},
		Bridges:     []kernelmap.HookBridge{},
		Modules:     []kernelmap.KernelModule{},
	}
	if s.kernelLive != nil {
		snap = s.kernelLive()
	}
	page, err := s.viewer.Entries(ctx, ledger.Query{Limit: 300})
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
	snap = kernelmap.EnrichWithLedger(snap, s.filterLocalEntries(ctx, page.Entries), names)
	return kernelLiveToAPI(snap), nil
}

func kernelLiveToAPI(snap kernelmap.Snapshot) apitypes.GetKernelLive200JSONResponse {
	return apitypes.GetKernelLive200JSONResponse{
		CapturedAt:         snap.CapturedAt,
		Hostname:           snap.Hostname,
		KernelRelease:      snap.KernelRelease,
		Live:               snap.Live,
		TotalProcesses:     snap.TotalProcesses,
		KernelThreads:      snap.KernelThreads,
		UserProcesses:      snap.UserProcesses,
		RunningNow:         snap.RunningNow,
		ContainerProcesses: snap.ContainerProcesses,
		LoadedModules:      snap.LoadedModules,
		KernelNodes:        toAPIKernelNodes(snap.KernelNodes),
		UserNodes:          toAPIKernelNodes(snap.UserNodes),
		Bridges:            toAPIBridges(snap.Bridges),
		Modules:            toAPIModules(snap.Modules),
	}
}

func toAPIKernelNodes(nodes []kernelmap.ProcessNode) []apitypes.KernelProcessNode {
	out := make([]apitypes.KernelProcessNode, 0, len(nodes))
	for _, n := range nodes {
		hooks := n.ActiveHooks
		if hooks == nil {
			hooks = []string{}
		}
		out = append(out, apitypes.KernelProcessNode{
			PID:          int64(n.PID),
			Ppid:         int64(n.PPID),
			Name:         n.Name,
			Binary:       n.Binary,
			Cmdline:      n.Cmdline,
			Space:        apitypes.KernelProcessSpace(n.Space),
			Subsystem:    n.Subsystem,
			State:        n.State,
			UID:          int64(n.UID),
			Threads:      n.Threads,
			RssKb:        n.RSSKB,
			ContainerID:  n.ContainerID,
			Container:    n.Container,
			RecentEvents: n.RecentEvents,
			ActiveHooks:  hooks,
		})
	}
	return out
}

func toAPIBridges(bridges []kernelmap.HookBridge) []apitypes.KernelHookBridge {
	out := make([]apitypes.KernelHookBridge, 0, len(bridges))
	for _, b := range bridges {
		out = append(out, apitypes.KernelHookBridge{
			PID:             int64(b.PID),
			ProcessName:     b.ProcessName,
			Binary:          b.Binary,
			Container:       b.Container,
			Hook:            b.Hook,
			Policy:          b.Policy,
			KernelSubsystem: b.KernelSubsystem,
			Hits:            b.Hits,
			LastAt:          b.LastAt,
		})
	}
	return out
}

func toAPIModules(mods []kernelmap.KernelModule) []apitypes.KernelModuleInfo {
	out := make([]apitypes.KernelModuleInfo, 0, len(mods))
	for _, m := range mods {
		out = append(out, apitypes.KernelModuleInfo{
			Name:      m.Name,
			SizeBytes: m.SizeBytes,
			Instances: m.Instances,
			State:     m.State,
		})
	}
	return out
}
