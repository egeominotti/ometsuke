package httpapi

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/shared/apitypes"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
	"github.com/egeominotti/ometsuke/internal/domain/memmap"
)

// MemoryScanner scans all Ring 3 processes on the host.
type MemoryScanner func() ([]memmap.RawProcess, bool)

// ProcessMemoryReader reads detailed VMA metadata for one PID.
type ProcessMemoryReader func(pid uint32) (memmap.RawProcess, bool)

func (s *server) GetMemoryProcesses(ctx context.Context, _ apitypes.GetMemoryProcessesRequestObject) (apitypes.GetMemoryProcessesResponseObject, error) {
	if err := s.requireGlobalCtx(ctx, "tenant cluster scope requires specifying an allowed ?node=<id> for memory process inspection"); err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	host, _ := os.Hostname()
	var procs []memmap.RawProcess
	live := false
	if s.memoryScan != nil {
		procs, live = s.memoryScan()
	}
	entries, names, err := s.memoryLedgerContext(ctx)
	if err != nil {
		return nil, err
	}
	ov := memmap.BuildHostOverview(now, host, live, procs, entries, names)
	return memoryOverviewToAPI(ov), nil
}

func memoryOverviewToAPI(ov memmap.HostOverview) apitypes.GetMemoryProcesses200JSONResponse {
	out := make([]apitypes.ProcessMemorySummary, 0, len(ov.Processes))
	for _, p := range ov.Processes {
		hooks := p.MemoryHooks
		if hooks == nil {
			hooks = []string{}
		}
		out = append(out, apitypes.ProcessMemorySummary{
			PID:              int64(p.PID),
			Ppid:             int64(p.PPID),
			Name:             p.Name,
			Binary:           p.Binary,
			ContainerID:      p.ContainerID,
			Container:        p.Container,
			MapsReadable:     p.MapsReadable,
			RssKb:            p.RssKB,
			PssKb:            p.PssKB,
			VMSizeKb:         p.VmSizeKB,
			RegionCount:      p.RegionCount,
			RwxCount:         p.RWXCount,
			AnonExecCount:    p.AnonExecCount,
			MemfdExecCount:   p.MemfdExecCount,
			DeletedExecCount: p.DeletedExecCount,
			AnomalyScore:     p.AnomalyScore,
			TopSeverity:      p.TopSeverity,
			SeccompMode:      p.SeccompMode,
			NoNewPrivs:       p.NoNewPrivs,
			MemoryHooks:      hooks,
		})
	}
	return apitypes.GetMemoryProcesses200JSONResponse{
		CapturedAt:       ov.CapturedAt,
		Hostname:         ov.Hostname,
		Live:             ov.Live,
		MapsAccessCount:  ov.MapsAccessCount,
		ScannedProcesses: ov.ScannedProcesses,
		TotalRssKb:       ov.TotalRssKB,
		TotalRwxRegions:  ov.TotalRWXRegions,
		TotalAnonExec:    ov.TotalAnonExec,
		TotalMemfdExec:   ov.TotalMemfdExec,
		TotalDeletedExec: ov.TotalDeletedExec,
		FlaggedProcesses: ov.FlaggedProcesses,
		Processes:        out,
	}
}

func (s *server) GetProcessMemory(ctx context.Context, req apitypes.GetProcessMemoryRequestObject) (apitypes.GetProcessMemoryResponseObject, error) {
	if err := s.requireGlobalCtx(ctx, "tenant cluster scope requires specifying an allowed ?node=<id> for process memory inspection"); err != nil {
		return nil, err
	}
	if req.PID <= 0 || req.PID > 0x7fffffff {
		return nil, errs.Invalid("Invalid PID", "PID must be a positive Linux process identifier.")
	}
	pid := uint32(req.PID)
	now := time.Now().UTC()
	host, _ := os.Hostname()
	entries, names, err := s.memoryLedgerContext(ctx)
	if err != nil {
		return nil, err
	}

	var rep memmap.ProcessReport
	if s.memoryProc != nil {
		if raw, ok := s.memoryProc(pid); ok {
			rep = memmap.AnalyzeProcess(now, host, true, raw, names[ledger.ContainerID(raw.ContainerID)], entries)
		}
	}
	if rep.PID == 0 {
		synth, ok := memmap.SynthesizeProcessReport(now, host, pid, entries, names)
		if !ok {
			return nil, fmt.Errorf("process %d: %w", pid, errs.ErrNotFound)
		}
		rep = synth
	}

	return memoryProcessToAPI(rep), nil
}

func memoryProcessToAPI(rep memmap.ProcessReport) apitypes.GetProcessMemory200JSONResponse {
	findings := make([]apitypes.MemoryFinding, 0, len(rep.Findings))
	for _, f := range rep.Findings {
		findings = append(findings, apitypes.MemoryFinding{
			Code:        f.Code,
			Severity:    f.Severity,
			Title:       f.Title,
			Detail:      f.Detail,
			Mitre:       f.MITRE,
			RegionStart: f.RegionStart,
			Pathname:    f.Pathname,
		})
	}
	regions := make([]apitypes.MemoryRegion, 0, len(rep.Regions))
	for _, r := range rep.Regions {
		flags := r.Flags
		if flags == nil {
			flags = []string{}
		}
		regions = append(regions, apitypes.MemoryRegion{
			Start:      r.Start,
			End:        r.End,
			SizeKb:     r.SizeKB,
			Perms:      r.Perms,
			Readable:   r.Readable,
			Writable:   r.Writable,
			Executable: r.Executable,
			Private:    r.Private,
			Offset:     r.Offset,
			Inode:      int64(r.Inode),
			Pathname:   r.Pathname,
			Kind:       apitypes.MemoryRegionKind(r.Kind),
			Flags:      flags,
			Severity:   r.Severity,
		})
	}
	fds := make([]apitypes.MemoryOpenFD, 0, len(rep.OpenFDs))
	for _, fd := range rep.OpenFDs {
		fds = append(fds, apitypes.MemoryOpenFD{
			Fd:         fd.FD,
			Target:     fd.Target,
			Kind:       fd.Kind,
			Suspicious: fd.Suspicious,
			Reason:     fd.Reason,
		})
	}
	namespaces := make([]apitypes.MemoryNamespace, 0, len(rep.Namespaces))
	for _, ns := range rep.Namespaces {
		namespaces = append(namespaces, apitypes.MemoryNamespace{
			Name:       ns.Name,
			Inode:      ns.Inode,
			HostShared: ns.HostShared,
		})
	}
	events := make([]apitypes.MemoryEventRef, 0, len(rep.MemoryEvents))
	for _, ev := range rep.MemoryEvents {
		events = append(events, apitypes.MemoryEventRef{
			ID:       ev.ID,
			At:       ev.At,
			Hook:     ev.Hook,
			Policy:   ev.Policy,
			Severity: ev.Severity,
			Detail:   ev.Detail,
		})
	}
	return apitypes.GetProcessMemory200JSONResponse{
		CapturedAt:   rep.CapturedAt,
		Hostname:     rep.Hostname,
		Live:         rep.Live,
		MapsReadable: rep.MapsReadable,
		PID:          int64(rep.PID),
		Ppid:         int64(rep.PPID),
		Name:         rep.Name,
		Binary:       rep.Binary,
		ExeSha256:    rep.ExeSHA256,
		ExeDeleted:   rep.ExeDeleted,
		ContainerID:  rep.ContainerID,
		Container:    rep.Container,
		AnomalyScore: rep.AnomalyScore,
		TopSeverity:  rep.TopSeverity,
		Totals: apitypes.MemoryTotals{
			VMSizeKb:       rep.Totals.VmSizeKB,
			RssKb:          rep.Totals.RssKB,
			PssKb:          rep.Totals.PssKB,
			SharedCleanKb:  rep.Totals.SharedCleanKB,
			SharedDirtyKb:  rep.Totals.SharedDirtyKB,
			PrivateCleanKb: rep.Totals.PrivateCleanKB,
			PrivateDirtyKb: rep.Totals.PrivateDirtyKB,
			AnonKb:         rep.Totals.AnonKB,
			FileBackedKb:   rep.Totals.FileBackedKB,
			SwapKb:         rep.Totals.SwapKB,
			LockedKb:       rep.Totals.LockedKB,
			Threads:        rep.Totals.Threads,
			SeccompMode:    rep.Totals.SeccompMode,
			NoNewPrivs:     rep.Totals.NoNewPrivs,
			CapEff:         rep.Totals.CapEff,
			CapPrm:         rep.Totals.CapPrm,
		},
		Findings:     findings,
		Regions:      regions,
		OpenFds:      fds,
		Namespaces:   namespaces,
		MemoryEvents: events,
	}
}

func (s *server) memoryLedgerContext(ctx context.Context) ([]ledger.Entry, map[ledger.ContainerID]string, error) {
	if s.viewer == nil {
		return nil, map[ledger.ContainerID]string{}, nil
	}
	page, err := s.viewer.Entries(ctx, ledger.Query{Limit: ledger.MaxLimit})
	if err != nil {
		return nil, nil, err
	}
	containers, err := s.viewer.Containers(ctx)
	if err != nil {
		return nil, nil, err
	}
	names := make(map[ledger.ContainerID]string, len(containers))
	for _, c := range containers {
		if c.Name != "" {
			names[c.ID] = c.Name
		}
	}
	return s.filterLocalEntries(ctx, page.Entries), names, nil
}

func (s *server) filterLocalEntries(ctx context.Context, entries []ledger.Entry) []ledger.Entry {
	if s.fleetSvc == nil {
		return entries
	}
	nodes, err := s.fleetSvc.ListNodes(ctx)
	if err != nil || len(nodes) == 0 {
		return entries
	}
	localHost, _ := os.Hostname()
	remote := make(map[string]struct{}, len(nodes)*2)
	for _, n := range nodes {
		if id := string(n.ID); id != "" && id != localHost {
			remote[id] = struct{}{}
		}
		if n.Hostname != "" && n.Hostname != localHost {
			remote[n.Hostname] = struct{}{}
		}
	}
	if len(remote) == 0 {
		return entries
	}
	out := make([]ledger.Entry, 0, len(entries))
	for _, e := range entries {
		if _, isRemote := remote[e.Node]; !isRemote {
			out = append(out, e)
		}
	}
	return out
}
