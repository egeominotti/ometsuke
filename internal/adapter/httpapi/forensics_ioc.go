package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/shared/apitypes"
	"github.com/egeominotti/ometsuke/internal/domain/firewallmap"
	domainfleet "github.com/egeominotti/ometsuke/internal/domain/fleet"
	"github.com/egeominotti/ometsuke/internal/domain/forensics"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
	"github.com/egeominotti/ometsuke/internal/domain/memmap"
)

func (s *server) ScanForensicsIOCs(ctx context.Context, req apitypes.ScanForensicsIOCsRequestObject) (apitypes.ScanForensicsIOCsResponseObject, error) {
	if err := s.requireGlobalCtx(ctx, "tenant cluster scope requires specifying an allowed ?node=<id> for IOC scan"); err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	host, _ := os.Hostname()
	includeBuiltin := true
	if req.Params.Builtin != nil {
		includeBuiltin = *req.Params.Builtin
	}
	q := forensics.IOCQuery{
		IPs:            splitCSV(req.Params.Ips),
		Hashes:         splitCSV(req.Params.Hashes),
		Patterns:       splitCSV(req.Params.Patterns),
		Ports:          splitCSVInts(req.Params.Ports),
		IncludeBuiltin: includeBuiltin,
	}
	if s.enterprise != nil {
		if wl, werr := s.enterprise.ListWatchlist(ctx); werr == nil {
			q = forensics.MergeWatchlistIntoQuery(q, wl)
		}
	}

	entries, names, err := s.memoryLedgerContext(ctx)
	if err != nil {
		return nil, err
	}

	var rawProcs []memmap.RawProcess
	memLive := false
	if s.memoryScan != nil {
		rawProcs, memLive = s.memoryScan()
	}
	memOv := memmap.BuildHostOverview(now, host, memLive, rawProcs, entries, names)

	// Only hash running executables when the operator supplied SHA-256 IOCs.
	exeHashes := make(map[uint32]string)
	if len(q.Hashes) > 0 && s.memoryProc != nil {
		for _, p := range memOv.Processes {
			if full, ok := s.memoryProc(p.PID); ok && full.ExeSHA256 != "" {
				exeHashes[p.PID] = full.ExeSHA256
			}
		}
	}

	var sockets []firewallmap.SocketInfo
	sockLive := false
	if s.liveSockets != nil {
		sockets, sockLive = s.liveSockets()
	}
	fwSnap := firewallmap.BuildSnapshot(now, host, sockLive, sockets, nil, entries, names)

	observedPIDs := make([]uint32, 0, len(entries))
	for _, e := range entries {
		if e.Process.PID > 0 {
			observedPIDs = append(observedPIDs, e.Process.PID)
		}
	}
	var rawSweep forensics.RawHostSweep
	if s.forensicsSweep != nil {
		rawSweep = s.forensicsSweep(observedPIDs)
	}
	dfir := forensics.BuildSweepReport(now, rawSweep, 0)

	res := forensics.RunIOCScan(now, host, q, entries, memOv, fwSnap, dfir, exeHashes)
	return iocScanToAPI(res), nil
}

func iocScanToAPI(res forensics.IOCScanResult) apitypes.ScanForensicsIOCs200JSONResponse {
	matches := make([]apitypes.ForensicsIOCMatch, 0, len(res.Matches))
	for _, m := range res.Matches {
		matches = append(matches, apitypes.ForensicsIOCMatch{
			RuleID:     m.RuleID,
			Indicator:  m.Indicator,
			Kind:       m.Kind,
			Source:     m.Source,
			Severity:   m.Severity,
			Mitre:      m.MITRE,
			Title:      m.Title,
			Subject:    m.Subject,
			Evidence:   m.Evidence,
			ObservedAt: m.ObservedAt,
		})
	}
	return apitypes.ScanForensicsIOCs200JSONResponse{
		ScannedAt:          res.ScannedAt,
		Hostname:           res.Hostname,
		RulesEvaluated:     res.RulesEvaluated,
		LedgerScanned:      res.LedgerScanned,
		ProcessesScanned:   res.ProcessesScanned,
		FlowsScanned:       res.FlowsScanned,
		PersistenceScanned: res.PersistenceScanned,
		TotalMatches:       res.TotalMatches,
		CriticalMatches:    res.CriticalMatches,
		HighMatches:        res.HighMatches,
		Matches:            matches,
	}
}

func (s *server) handleRemoteIOCScan(w http.ResponseWriter, r *http.Request, nodeID domainfleet.NodeID) {
	if s.fleetBroker == nil {
		writeEnterpriseErr(w, http.StatusServiceUnavailable, "remote fleet RPC broker is not configured")
		return
	}
	ctx := r.Context()
	now := time.Now().UTC()
	rep, err := s.fleetBroker.Call(ctx, nodeID, domainfleet.RPCForensicsSweep, nil)
	if err != nil {
		writeEnterpriseErr(w, http.StatusServiceUnavailable, err.Error())
		return
	}
	if rep.Status >= 400 {
		writeEnterpriseErr(w, rep.Status, rep.Error)
		return
	}
	var dfir forensics.HostSweepReport
	_ = json.Unmarshal(rep.Payload, &dfir)
	var memOv memmap.HostOverview
	if mrep, merr := s.fleetBroker.Call(ctx, nodeID, domainfleet.RPCMemoryProcesses, nil); merr == nil && mrep.Status < 400 {
		_ = json.Unmarshal(mrep.Payload, &memOv)
	}
	var fwSnap firewallmap.Snapshot
	if frep, ferr := s.fleetBroker.Call(ctx, nodeID, domainfleet.RPCFirewallLive, nil); ferr == nil && frep.Status < 400 {
		_ = json.Unmarshal(frep.Payload, &fwSnap)
	}
	var entries []ledger.Entry
	if s.viewer != nil {
		if page, perr := s.viewer.Entries(ctx, ledger.Query{Node: string(nodeID), Limit: ledger.MaxLimit}); perr == nil {
			entries = page.Entries
		}
	}
	qv := r.URL.Query()
	strPtr := func(k string) *string {
		v := qv.Get(k)
		if v == "" {
			return nil
		}
		return &v
	}
	q := forensics.IOCQuery{
		IPs:            splitCSV(strPtr("ips")),
		Hashes:         splitCSV(strPtr("hashes")),
		Patterns:       splitCSV(strPtr("patterns")),
		Ports:          splitCSVInts(strPtr("ports")),
		IncludeBuiltin: qv.Get("builtin") != "false",
	}
	if s.enterprise != nil {
		if wl, werr := s.enterprise.ListWatchlist(ctx); werr == nil {
			q = forensics.MergeWatchlistIntoQuery(q, wl)
		}
	}
	host := dfir.Hostname
	if host == "" {
		host = string(nodeID)
	}
	res := forensics.RunIOCScan(now, host, q, entries, memOv, fwSnap, dfir, nil)
	w.Header().Set("X-Ometsuke-Node", string(nodeID))
	writeEnterpriseJSON(w, http.StatusOK, iocScanToAPI(res))
}

func splitCSV(s *string) []string {
	if s == nil || strings.TrimSpace(*s) == "" {
		return nil
	}
	out := make([]string, 0, 8)
	for part := range strings.SplitSeq(*s, ",") {
		part = strings.TrimSpace(part)
		if part != "" && len(out) < 32 {
			out = append(out, part)
		}
	}
	return out
}

func splitCSVInts(s *string) []int {
	parts := splitCSV(s)
	if len(parts) == 0 {
		return nil
	}
	out := make([]int, 0, len(parts))
	for _, p := range parts {
		if n, err := strconv.Atoi(p); err == nil && n > 0 && n <= 65535 {
			out = append(out, n)
		}
	}
	return out
}

// Unused import guard for ledger when entries type is inferred.
var _ ledger.Entry
