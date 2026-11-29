package mcp

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/mcp/protocol"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/firewallmap"
	"github.com/egeominotti/ometsuke/internal/domain/forensics"
	"github.com/egeominotti/ometsuke/internal/domain/hardening"
	"github.com/egeominotti/ometsuke/internal/domain/kernelmap"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
	"github.com/egeominotti/ometsuke/internal/domain/memmap"
)

type memoryProcessArgs struct {
	PID int64 `json:"pid"`
}

type iocScanArgs struct {
	IPs            []string `json:"ips,omitempty"`
	Ports          []int    `json:"ports,omitempty"`
	Hashes         []string `json:"hashes,omitempty"`
	Patterns       []string `json:"patterns,omitempty"`
	IncludeBuiltin *bool    `json:"include_builtin,omitempty"`
}

func (t tools) forensicsTools() {
	register(t, protocol.KernelLive, "Read real-time Ring 0 kernel threads, Ring 3 user processes, loaded modules and eBPF hook bridges.", schema[noArgs](), func(ctx context.Context, _ noArgs) (any, error) {
		entries, names, err := t.ledgerContext(ctx)
		if err != nil {
			return nil, err
		}
		var snap kernelmap.Snapshot
		if t.KernelLive != nil {
			snap = t.KernelLive()
		}
		return kernelmap.EnrichWithLedger(snap, entries, names), nil
	})

	register(t, protocol.FirewallLive, "Read real-time workload egress flows, verdicts and listening host sockets.", schema[noArgs](), func(ctx context.Context, _ noArgs) (any, error) {
		entries, names, err := t.ledgerContext(ctx)
		if err != nil {
			return nil, err
		}
		host, _ := os.Hostname()
		var sockets []firewallmap.SocketInfo
		live := false
		if t.LiveSockets != nil {
			sockets, live = t.LiveSockets()
		}
		return firewallmap.BuildSnapshot(time.Now().UTC(), host, live, sockets, nil, entries, names), nil
	})

	register(t, protocol.MemoryProcesses, "Scan Ring 3 processes for VMA anomalies (RWX pages, fileless memfd, anon-exec, deleted-exec).", schema[noArgs](), func(ctx context.Context, _ noArgs) (any, error) {
		entries, names, err := t.ledgerContext(ctx)
		if err != nil {
			return nil, err
		}
		host, _ := os.Hostname()
		var procs []memmap.RawProcess
		live := false
		if t.MemoryScan != nil {
			procs, live = t.MemoryScan()
		}
		return memmap.BuildHostOverview(time.Now().UTC(), host, live, procs, entries, names), nil
	})

	register(t, protocol.MemoryProcess, "Read deep VMA layout, executable SHA-256, open FDs, Linux namespaces and MITRE findings for one PID.", schema[memoryProcessArgs](), func(ctx context.Context, args memoryProcessArgs) (any, error) {
		if args.PID <= 0 || args.PID > 0x7fffffff {
			return nil, errs.Invalid("Invalid PID", "pid must be a positive Linux process identifier.")
		}
		entries, names, err := t.ledgerContext(ctx)
		if err != nil {
			return nil, err
		}
		host, _ := os.Hostname()
		now := time.Now().UTC()
		pid := uint32(args.PID)
		if t.MemoryProc != nil {
			if raw, ok := t.MemoryProc(pid); ok {
				return memmap.AnalyzeProcess(now, host, true, raw, names[ledger.ContainerID(raw.ContainerID)], entries), nil
			}
		}
		if synth, ok := memmap.SynthesizeProcessReport(now, host, pid, entries, names); ok {
			return synth, nil
		}
		return nil, fmt.Errorf("process %d: %w", pid, errs.ErrNotFound)
	})

	register(t, protocol.ForensicsSweep, "Run a read-only Linux host DFIR sweep (kernel taint, hidden PID cross-view, persistence, SUID/GTFOBins, chain-of-custody SHA-256).", schema[noArgs](), func(ctx context.Context, _ noArgs) (any, error) {
		entries, _, err := t.ledgerContext(ctx)
		if err != nil {
			return nil, err
		}
		pids := make([]uint32, 0, len(entries))
		for _, e := range entries {
			if e.Process.PID > 0 {
				pids = append(pids, e.Process.PID)
			}
		}
		var raw forensics.RawHostSweep
		if t.ForensicsSweep != nil {
			raw = t.ForensicsSweep(pids)
		}
		activePolicies := 0
		if t.Policies != nil {
			if v, perr := t.Policies.View(ctx); perr == nil {
				activePolicies = len(v.Rows)
			}
		}
		return forensics.BuildSweepReport(time.Now().UTC(), raw, activePolicies), nil
	})

	register(t, protocol.ForensicsIOCScan, "Hunt built-in and custom IOCs (IPs, ports, SHA-256 prefixes, path/cmdline patterns) across live ledger, memory, network and persistence.", schema[iocScanArgs](), func(ctx context.Context, args iocScanArgs) (any, error) {
		entries, names, err := t.ledgerContext(ctx)
		if err != nil {
			return nil, err
		}
		now := time.Now().UTC()
		host, _ := os.Hostname()
		builtin := true
		if args.IncludeBuiltin != nil {
			builtin = *args.IncludeBuiltin
		}
		var rawProcs []memmap.RawProcess
		memLive := false
		if t.MemoryScan != nil {
			rawProcs, memLive = t.MemoryScan()
		}
		memOv := memmap.BuildHostOverview(now, host, memLive, rawProcs, entries, names)
		exeHashes := make(map[uint32]string)
		if len(args.Hashes) > 0 && t.MemoryProc != nil {
			for _, p := range memOv.Processes {
				if full, ok := t.MemoryProc(p.PID); ok && full.ExeSHA256 != "" {
					exeHashes[p.PID] = full.ExeSHA256
				}
			}
		}
		var sockets []firewallmap.SocketInfo
		sockLive := false
		if t.LiveSockets != nil {
			sockets, sockLive = t.LiveSockets()
		}
		fwSnap := firewallmap.BuildSnapshot(now, host, sockLive, sockets, nil, entries, names)
		pids := make([]uint32, 0, len(entries))
		for _, e := range entries {
			if e.Process.PID > 0 {
				pids = append(pids, e.Process.PID)
			}
		}
		var rawSweep forensics.RawHostSweep
		if t.ForensicsSweep != nil {
			rawSweep = t.ForensicsSweep(pids)
		}
		dfir := forensics.BuildSweepReport(now, rawSweep, 0)
		return forensics.RunIOCScan(now, host, forensics.IOCQuery{
			IPs: args.IPs, Ports: args.Ports, Hashes: args.Hashes, Patterns: args.Patterns, IncludeBuiltin: builtin,
		}, entries, memOv, fwSnap, dfir, exeHashes), nil
	})

	register(t, protocol.HardeningPosture, "Read live CIS/KSPP host sysctl and Linux Security Module (LSM) kernel hardening posture.", schema[noArgs](), func(_ context.Context, _ noArgs) (any, error) {
		if t.Posture == nil {
			return hardening.Evaluate(func(string) (string, bool) { return "", false }), nil
		}
		return t.Posture(), nil
	})

	register(t, protocol.IncidentTimeline, "Read correlated MITRE ATT&CK kill-chain incident timelines reconstructed from the runtime ledger.", schema[noArgs](), func(ctx context.Context, _ noArgs) (any, error) {
		entries, names, err := t.ledgerContext(ctx)
		if err != nil {
			return nil, err
		}
		return ledger.BuildIncidentTimelines(entries, names), nil
	})
}

func (t tools) ledgerContext(ctx context.Context) ([]ledger.Entry, map[ledger.ContainerID]string, error) {
	if t.Viewer == nil {
		return nil, map[ledger.ContainerID]string{}, nil
	}
	page, err := t.Viewer.Entries(ctx, ledger.Query{Limit: ledger.MaxLimit})
	if err != nil {
		return nil, nil, err
	}
	names := make(map[ledger.ContainerID]string)
	if cr, ok := t.Viewer.(interface {
		Containers(context.Context) ([]ledger.Container, error)
	}); ok {
		if containers, cerr := cr.Containers(ctx); cerr == nil {
			for _, c := range containers {
				if c.Name != "" {
					names[c.ID] = c.Name
				}
			}
		}
	}
	return page.Entries, names, nil
}
