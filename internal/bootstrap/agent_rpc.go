package bootstrap

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/cri"
	"github.com/egeominotti/ometsuke/internal/adapter/fleetagent"
	"github.com/egeominotti/ometsuke/internal/adapter/hostinfo"
	"github.com/egeominotti/ometsuke/internal/adapter/response"
	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/action"
	"github.com/egeominotti/ometsuke/internal/domain/audit"
	"github.com/egeominotti/ometsuke/internal/domain/firewallmap"
	domainfleet "github.com/egeominotti/ometsuke/internal/domain/fleet"
	"github.com/egeominotti/ometsuke/internal/domain/forensics"
	"github.com/egeominotti/ometsuke/internal/domain/kernelmap"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
	"github.com/egeominotti/ometsuke/internal/domain/memmap"
)

type recentRing struct {
	mu      sync.RWMutex
	entries []ledger.Entry
	cap     int
}

func newRecentRing(cap int) *recentRing {
	return &recentRing{entries: make([]ledger.Entry, 0, cap), cap: cap}
}

func (r *recentRing) add(list []ledger.Entry) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.entries = append(r.entries, list...)
	if len(r.entries) > r.cap {
		r.entries = append([]ledger.Entry(nil), r.entries[len(r.entries)-r.cap:]...)
	}
}

func (r *recentRing) snapshot() []ledger.Entry {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return append([]ledger.Entry(nil), r.entries...)
}

func runAgentRPCLoop(ctx context.Context, client *fleetagent.PQClient, liveFn func() port.Agent, ring *recentRing, cfg AgentConfig, log *slog.Logger) {
	exec := response.New(cfg.Docker)
	if rt := cri.Detect(cfg.CRI); rt != nil {
		exec.SetCRIRuntime(rt)
	}
	sem := make(chan struct{}, 8)
	var workers sync.WaitGroup
	defer workers.Wait()
	for {
		if ctx.Err() != nil {
			return
		}
		req, err := client.PollRPC(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			log.Warn("fleet rpc poll error", "err", err)
			select {
			case <-ctx.Done():
				return
			case <-time.After(3 * time.Second):
			}
			continue
		}
		if req == nil {
			continue
		}
		select {
		case sem <- struct{}{}:
			workers.Add(1)
			go func(r domainfleet.RPCRequest) {
				defer workers.Done()
				defer func() { <-sem }()
				var live port.Agent
				if liveFn != nil {
					live = liveFn()
				}
				rep := handleAgentRPC(ctx, r, live, ring, exec, cfg)
				if err := client.SendRPCReply(ctx, rep); err != nil {
					log.Warn("fleet rpc reply failed", "id", r.ID, "method", r.Method, "err", err)
				}
			}(*req)
		case <-ctx.Done():
			return
		}
	}
}

type actionExecutor interface {
	Execute(ctx context.Context, req action.Request) (action.Outcome, error)
}

func handleAgentRPC(ctx context.Context, req domainfleet.RPCRequest, live port.Agent, ring *recentRing, exec actionExecutor, cfg AgentConfig) domainfleet.RPCReply {
	entries := ring.snapshot()
	names := map[ledger.ContainerID]string{}
	now := time.Now().UTC()
	host := cfg.Hostname
	if host == "" {
		host, _ = os.Hostname()
	}

	replyJSON := func(v any) domainfleet.RPCReply {
		b, err := json.Marshal(v)
		if err != nil {
			return domainfleet.RPCReply{RequestID: req.ID, Status: http.StatusInternalServerError, Error: err.Error()}
		}
		return domainfleet.RPCReply{RequestID: req.ID, Status: http.StatusOK, Payload: b}
	}

	switch req.Method {
	case domainfleet.RPCKernelLive:
		return replyJSON(kernelmap.EnrichWithLedger(hostinfo.ReadKernelLive(), entries, names))
	case domainfleet.RPCFirewallLive:
		sockets, ok := hostinfo.ReadLiveSockets()
		return replyJSON(firewallmap.BuildSnapshot(now, host, ok, sockets, nil, entries, names))
	case domainfleet.RPCMemoryProcesses:
		procs, ok := hostinfo.ScanHostMemory()
		return replyJSON(memmap.BuildHostOverview(now, host, ok, procs, entries, names))
	case domainfleet.RPCMemoryProcess:
		var args struct {
			PID uint32 `json:"pid"`
		}
		if err := json.Unmarshal(req.Params, &args); err != nil || args.PID == 0 {
			return domainfleet.RPCReply{RequestID: req.ID, Status: http.StatusBadRequest, Error: "invalid pid"}
		}
		if raw, ok := hostinfo.ReadProcessMemory(args.PID); ok {
			return replyJSON(memmap.AnalyzeProcess(now, host, true, raw, "", entries))
		}
		if synth, ok := memmap.SynthesizeProcessReport(now, host, args.PID, entries, names); ok {
			return replyJSON(synth)
		}
		return domainfleet.RPCReply{RequestID: req.ID, Status: http.StatusNotFound, Error: fmt.Sprintf("process %d not found", args.PID)}
	case domainfleet.RPCForensicsSweep:
		pids := make([]uint32, 0, len(entries))
		for _, e := range entries {
			if e.Process.PID > 0 {
				pids = append(pids, e.Process.PID)
			}
		}
		activePols := 0
		if live != nil {
			if st, err := live.Policies(ctx); err == nil {
				activePols = len(st)
			}
		}
		return replyJSON(forensics.BuildSweepReport(now, hostinfo.RunForensicsSweep(pids), activePols))
	case domainfleet.RPCForensicsFIM:
		return replyJSON(hostinfo.ReadBinaryFIM(nil))
	case domainfleet.RPCHardeningPosture:
		return replyJSON(hostinfo.ReadPosture())
	case domainfleet.RPCPoliciesStatus:
		if live == nil {
			return replyJSON(map[string]any{"rows": []any{}, "node": string(cfg.NodeID)})
		}
		st, err := live.Policies(ctx)
		if err != nil {
			return domainfleet.RPCReply{RequestID: req.ID, Status: http.StatusServiceUnavailable, Error: err.Error()}
		}
		return replyJSON(map[string]any{"rows": st, "node": string(cfg.NodeID)})
	case domainfleet.RPCExecuteAction:
		if !cfg.AllowRemoteActions {
			return domainfleet.RPCReply{RequestID: req.ID, Status: http.StatusForbidden, Error: "remote actions are disabled on this node (-allow-remote-actions=false)"}
		}
		var act domainfleet.RemoteActionRequest
		if err := json.Unmarshal(req.Params, &act); err != nil {
			return domainfleet.RPCReply{RequestID: req.ID, Status: http.StatusBadRequest, Error: "invalid action payload"}
		}
		opSeal, err := audit.NewSeal(audit.Operator(strings.TrimSpace(act.SealedBy)), now, audit.Approved, act.Reason, "")
		if err != nil {
			return domainfleet.RPCReply{RequestID: req.ID, Status: http.StatusBadRequest, Error: err.Error()}
		}
		res, err := exec.Execute(ctx, action.Request{
			Kind: action.Kind(act.Kind), PID: act.PID, ContainerID: ledger.ContainerID(act.ContainerID), Seal: opSeal,
		})
		if err != nil {
			return domainfleet.RPCReply{RequestID: req.ID, Status: http.StatusBadRequest, Error: err.Error()}
		}
		return replyJSON(res)
	default:
		return domainfleet.RPCReply{RequestID: req.ID, Status: http.StatusNotFound, Error: "unknown rpc method"}
	}
}
