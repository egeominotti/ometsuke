package memmap

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

const maxReportRegions = 250

// AnalyzeProcess evaluates all VMAs of one process, computes its anomaly score and MITRE findings.
func AnalyzeProcess(now time.Time, host string, live bool, raw RawProcess, containerName string, entries []ledger.Entry) ProcessReport {
	events := matchMemoryEvents(raw.PID, entries)
	regions := make([]Region, 0, len(raw.Regions))
	findings := make([]Finding, 0)
	seenCode := make(map[string]int)
	score := 0
	top := "info"

	var fileBackedKB int64
	for _, r := range raw.Regions {
		cr := ClassifyRegion(r, raw.Binary)
		regions = append(regions, cr)
		if cr.Kind == KindBinary || cr.Kind == KindLibrary || cr.Kind == KindFile {
			fileBackedKB += cr.SizeKB
		}
		for _, fl := range cr.Flags {
			score += flagScore(fl)
			top = maxSeverity(top, cr.Severity)
			seenCode[fl]++
			if seenCode[fl] <= 3 {
				findings = append(findings, findingForFlag(fl, cr))
			}
		}
	}
	for _, ev := range events {
		score += 20
		top = maxSeverity(top, ev.Severity)
	}
	fds, artFindings, artScore, artTop := AnalyzeProcessArtifacts(raw)
	score += artScore
	top = maxSeverity(top, artTop)
	findings = append(findings, artFindings...)
	if score > 0 && raw.Totals.SeccompMode == 0 && !raw.Totals.NoNewPrivs && hasPrivilegedCaps(raw.Totals.CapEff) {
		score += 10
		top = maxSeverity(top, "medium")
		findings = append(findings, Finding{
			Code:     "CAP_PRIV_NO_SECCOMP",
			Severity: "medium",
			Title:    "Privileged capabilities without Seccomp or NoNewPrivs",
			Detail:   fmt.Sprintf("Effective capabilities %s with seccomp disabled alongside active memory anomalies.", raw.Totals.CapEff),
			MITRE:    "T1068",
		})
	}
	if score > 100 {
		score = 100
	}

	totals := raw.Totals
	if totals.FileBackedKB == 0 && fileBackedKB > 0 {
		totals.FileBackedKB = fileBackedKB
	}

	slices.SortStableFunc(regions, func(a, b Region) int {
		if d := severityRank(b.Severity) - severityRank(a.Severity); d != 0 {
			return d
		}
		au, aErr := strconv.ParseUint(strings.TrimPrefix(strings.ToLower(a.Start), "0x"), 16, 64)
		bu, bErr := strconv.ParseUint(strings.TrimPrefix(strings.ToLower(b.Start), "0x"), 16, 64)
		if aErr == nil && bErr == nil {
			return cmp.Compare(au, bu)
		}
		return strings.Compare(a.Start, b.Start)
	})
	if len(regions) > maxReportRegions {
		regions = regions[:maxReportRegions]
	}

	namespaces := raw.Namespaces
	if namespaces == nil {
		namespaces = []NamespaceInfo{}
	}
	return ProcessReport{
		CapturedAt:   now,
		Hostname:     host,
		Live:         live,
		MapsReadable: raw.MapsReadable,
		PID:          raw.PID,
		PPID:         raw.PPID,
		Name:         raw.Name,
		Binary:       raw.Binary,
		ExeSHA256:    raw.ExeSHA256,
		ExeDeleted:   raw.ExeDeleted,
		ContainerID:  raw.ContainerID,
		Container:    containerName,
		AnomalyScore: score,
		TopSeverity:  top,
		Totals:       totals,
		Findings:     findings,
		Regions:      regions,
		OpenFDs:      fds,
		Namespaces:   namespaces,
		MemoryEvents: events,
	}
}

// BuildHostOverview scans raw processes (or synthesizes from ledger entries when not live).
func BuildHostOverview(now time.Time, host string, live bool, procs []RawProcess, entries []ledger.Entry, containerNames map[ledger.ContainerID]string) HostOverview {
	if !live && len(procs) == 0 {
		procs = synthesizeFromLedger(entries)
	}
	ov := HostOverview{
		CapturedAt: now,
		Hostname:   host,
		Live:       live,
		Processes:  make([]ProcessSummary, 0, len(procs)),
	}
	for _, p := range procs {
		cname := containerNames[ledger.ContainerID(p.ContainerID)]
		rep := AnalyzeProcess(now, host, live, p, cname, entries)
		var rwx, anonX, memfdX, delX int
		for _, r := range rep.Regions {
			for _, fl := range r.Flags {
				switch fl {
				case "rwx":
					rwx++
				case "anon-exec":
					anonX++
				case "memfd-exec":
					memfdX++
				case "deleted-exec":
					delX++
				}
			}
		}
		hooks := make([]string, 0, len(rep.MemoryEvents))
		seenH := make(map[string]bool)
		for _, ev := range rep.MemoryEvents {
			if !seenH[ev.Hook] {
				seenH[ev.Hook] = true
				hooks = append(hooks, ev.Hook)
			}
		}
		if p.MapsReadable {
			ov.MapsAccessCount++
		}
		ov.TotalRssKB += rep.Totals.RssKB
		ov.TotalRWXRegions += rwx
		ov.TotalAnonExec += anonX
		ov.TotalMemfdExec += memfdX
		ov.TotalDeletedExec += delX
		if rep.AnomalyScore > 0 {
			ov.FlaggedProcesses++
		}
		ov.Processes = append(ov.Processes, ProcessSummary{
			PID:              rep.PID,
			PPID:             rep.PPID,
			Name:             rep.Name,
			Binary:           rep.Binary,
			ContainerID:      rep.ContainerID,
			Container:        cname,
			MapsReadable:     p.MapsReadable,
			RssKB:            rep.Totals.RssKB,
			PssKB:            rep.Totals.PssKB,
			VmSizeKB:         rep.Totals.VmSizeKB,
			RegionCount:      len(p.Regions),
			RWXCount:         rwx,
			AnonExecCount:    anonX,
			MemfdExecCount:   memfdX,
			DeletedExecCount: delX,
			AnomalyScore:     rep.AnomalyScore,
			TopSeverity:      rep.TopSeverity,
			SeccompMode:      rep.Totals.SeccompMode,
			NoNewPrivs:       rep.Totals.NoNewPrivs,
			MemoryHooks:      hooks,
		})
	}
	ov.ScannedProcesses = len(ov.Processes)
	slices.SortFunc(ov.Processes, func(a, b ProcessSummary) int {
		if d := b.AnomalyScore - a.AnomalyScore; d != 0 {
			return d
		}
		if a.RssKB != b.RssKB {
			if b.RssKB > a.RssKB {
				return 1
			}
			return -1
		}
		return int(a.PID) - int(b.PID)
	})
	return ov
}

// SynthesizeProcessReport creates a replay-mode report for one PID from ledger entries.
func SynthesizeProcessReport(now time.Time, host string, pid uint32, entries []ledger.Entry, containerNames map[ledger.ContainerID]string) (ProcessReport, bool) {
	for _, p := range synthesizeFromLedger(entries) {
		if p.PID == pid {
			return AnalyzeProcess(now, host, false, p, containerNames[ledger.ContainerID(p.ContainerID)], entries), true
		}
	}
	return ProcessReport{}, false
}

func matchMemoryEvents(pid uint32, entries []ledger.Entry) []MemoryEventRef {
	out := make([]MemoryEventRef, 0)
	for _, e := range entries {
		if e.Process.PID != pid {
			continue
		}
		if !isMemoryHook(strings.ToLower(e.Hook)) {
			continue
		}
		sev := e.Severity.String()
		if sev == "" {
			sev = "medium"
		}
		out = append(out, MemoryEventRef{
			ID:       string(e.ID),
			At:       e.At,
			Hook:     e.Hook,
			Policy:   e.Policy,
			Severity: sev,
			Detail:   strings.Join(e.Args, " "),
		})
		if len(out) >= 20 {
			break
		}
	}
	return out
}

func isMemoryHook(hook string) bool {
	return strings.Contains(hook, "memfd") ||
		strings.Contains(hook, "mprotect") ||
		strings.Contains(hook, "ptrace") ||
		strings.Contains(hook, "process_vm") ||
		strings.Contains(hook, "mmap") ||
		strings.Contains(hook, "userfaultfd")
}

func synthesizeFromLedger(entries []ledger.Entry) []RawProcess {
	byPID := make(map[uint32]RawProcess)
	for _, e := range entries {
		pid := e.Process.PID
		if pid == 0 {
			continue
		}
		if _, ok := byPID[pid]; ok {
			continue
		}
		name := e.Process.Binary
		if i := strings.LastIndexByte(name, '/'); i >= 0 && i+1 < len(name) {
			name = name[i+1:]
		}
		byPID[pid] = RawProcess{
			PID:          pid,
			PPID:         1,
			Name:         name,
			Binary:       e.Process.Binary,
			ContainerID:  string(e.Process.Container),
			MapsReadable: false,
			Totals:       Totals{Threads: 1},
		}
	}
	out := make([]RawProcess, 0, len(byPID))
	for _, p := range byPID {
		out = append(out, p)
	}
	return out
}
