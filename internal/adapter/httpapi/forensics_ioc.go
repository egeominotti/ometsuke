package httpapi

import (
	"context"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/shared/apitypes"
	"github.com/egeominotti/ometsuke/internal/domain/firewallmap"
	"github.com/egeominotti/ometsuke/internal/domain/forensics"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
	"github.com/egeominotti/ometsuke/internal/domain/memmap"
)

func (s *server) ScanForensicsIOCs(ctx context.Context, req apitypes.ScanForensicsIOCsRequestObject) (apitypes.ScanForensicsIOCsResponseObject, error) {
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
	}, nil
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
