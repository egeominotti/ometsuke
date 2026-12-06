package forensics

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/firewallmap"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
	"github.com/egeominotti/ometsuke/internal/domain/memmap"
)

// IOCQuery defines built-in and operator-supplied indicators to hunt across host telemetry.
type IOCQuery struct {
	IPs            []string
	Hashes         []string
	Patterns       []string
	Ports          []int
	IncludeBuiltin bool
}

// IOCMatch describes a single confirmed indicator match across ledger, memory, network or disk artifacts.
type IOCMatch struct {
	RuleID     string    `json:"rule_id"`
	Indicator  string    `json:"indicator"`
	Kind       string    `json:"kind"`   // ip, port, sha256, pattern, builtin
	Source     string    `json:"source"` // ledger, memory, network, persistence, suid
	Severity   string    `json:"severity"`
	MITRE      string    `json:"mitre"`
	Title      string    `json:"title"`
	Subject    string    `json:"subject"`
	Evidence   string    `json:"evidence"`
	ObservedAt time.Time `json:"observed_at"`
}

// IOCScanResult summarizes a multi-pillar threat-hunting sweep.
type IOCScanResult struct {
	ScannedAt          time.Time
	Hostname           string
	RulesEvaluated     int
	LedgerScanned      int
	ProcessesScanned   int
	FlowsScanned       int
	PersistenceScanned int
	TotalMatches       int
	CriticalMatches    int
	HighMatches        int
	Matches            []IOCMatch
}

type builtinRule struct {
	id       string
	title    string
	severity string
	mitre    string
	patterns []string
	ips      []string
	ports    []int
}

var builtinThreatRules = []builtinRule{
	{id: "TI-IMDS-001", title: "Cloud metadata service (IMDS) endpoint access", severity: "high", mitre: "T1552.005", ips: []string{"169.254.169.254", "169.254.170.2", "100.100.100.200"}},
	{id: "TI-C2-002", title: "Stratum mining pool or reverse-shell port", severity: "high", mitre: "T1496", ports: []int{3333, 4444, 5555, 14444, 45700}},
	{id: "TI-TOR-003", title: "Tor SOCKS anonymizer port", severity: "medium", mitre: "T1090.003", ports: []int{9050, 9150}},
	{id: "TI-MEMFD-004", title: "Fileless memfd staging or execution indicator", severity: "critical", mitre: "T1620", patterns: []string{"/memfd:", "memfd_create"}},
	{id: "TI-PRELOAD-005", title: "LD_PRELOAD dynamic linker hijack", severity: "critical", mitre: "T1574.006", patterns: []string{"/etc/ld.so.preload"}},
	{id: "TI-SHADOW-006", title: "Password hash store (/etc/shadow) access", severity: "high", mitre: "T1003.008", patterns: []string{"/etc/shadow", "/etc/gshadow"}},
	{id: "TI-DOCKER-007", title: "Container runtime socket exposure", severity: "high", mitre: "T1611", patterns: []string{"docker.sock", "containerd.sock", "crio.sock"}},
	{id: "TI-TMPEXEC-008", title: "Execution or library load from volatile temp path", severity: "medium", mitre: "T1059", patterns: []string{"/tmp/", "/dev/shm/", "/var/tmp/"}},
}

// RunIOCScan sweeps built-in and custom IOCs across live ledger, memory, network and host DFIR artifacts.
func RunIOCScan(
	now time.Time,
	host string,
	q IOCQuery,
	entries []ledger.Entry,
	memOverview memmap.HostOverview,
	fwSnap firewallmap.Snapshot,
	dfir HostSweepReport,
	exeHashes map[uint32]string,
) IOCScanResult {
	res := IOCScanResult{
		ScannedAt:          now,
		Hostname:           host,
		LedgerScanned:      len(entries),
		ProcessesScanned:   len(memOverview.Processes),
		FlowsScanned:       len(fwSnap.Flows),
		PersistenceScanned: len(dfir.Persistence) + len(dfir.SUIDBinaries),
		Matches:            []IOCMatch{},
	}

	seen := make(map[string]bool)
	add := func(m IOCMatch) {
		key := m.RuleID + "|" + m.Source + "|" + m.Subject + "|" + m.Indicator
		if seen[key] || len(res.Matches) >= 150 {
			return
		}
		seen[key] = true
		res.Matches = append(res.Matches, m)
	}

	ipRules := make(map[string]builtinRule)
	portRules := make(map[int]builtinRule)
	var patRules []struct {
		needle string
		rule   builtinRule
		kind   string
	}
	var hashRules []string

	if q.IncludeBuiltin {
		res.RulesEvaluated += len(builtinThreatRules)
		for _, r := range builtinThreatRules {
			for _, ip := range r.ips {
				ipRules[ip] = r
			}
			for _, p := range r.ports {
				portRules[p] = r
			}
			for _, pat := range r.patterns {
				patRules = append(patRules, struct {
					needle string
					rule   builtinRule
					kind   string
				}{strings.ToLower(pat), r, "builtin"})
			}
		}
	}

	for _, ip := range q.IPs {
		ip = strings.TrimSpace(ip)
		if ip == "" {
			continue
		}
		res.RulesEvaluated++
		ipRules[ip] = builtinRule{id: "CUSTOM-IP", title: "Custom IP indicator matched", severity: "critical", mitre: "T1071"}
	}
	for _, port := range q.Ports {
		if port <= 0 || port > 65535 {
			continue
		}
		res.RulesEvaluated++
		portRules[port] = builtinRule{id: "CUSTOM-PORT", title: "Custom port indicator matched", severity: "high", mitre: "T1571"}
	}
	for _, pat := range q.Patterns {
		pat = strings.TrimSpace(pat)
		if pat == "" {
			continue
		}
		res.RulesEvaluated++
		patRules = append(patRules, struct {
			needle string
			rule   builtinRule
			kind   string
		}{strings.ToLower(pat), builtinRule{id: "CUSTOM-PAT", title: "Custom path/command indicator matched", severity: "high", mitre: "T1059"}, "pattern"})
	}
	for _, h := range q.Hashes {
		h = strings.ToLower(strings.TrimSpace(h))
		if len(h) >= 12 {
			res.RulesEvaluated++
			hashRules = append(hashRules, h)
		}
	}

	// 1. Network flows & listeners
	for _, f := range fwSnap.Flows {
		subj := fmt.Sprintf("%s (%s, PID %d)", f.Workload, f.Binary, f.PID)
		ev := fmt.Sprintf("%s:%d [%s/%s]", f.DestAddr, f.DestPort, f.Protocol, f.Verdict)
		if r, ok := ipRules[f.DestAddr]; ok {
			add(IOCMatch{RuleID: r.id, Indicator: f.DestAddr, Kind: "ip", Source: "network", Severity: r.severity, MITRE: r.mitre, Title: r.title, Subject: subj, Evidence: ev, ObservedAt: f.LastAt})
		}
		if r, ok := portRules[f.DestPort]; ok {
			add(IOCMatch{RuleID: r.id, Indicator: strconv.Itoa(f.DestPort), Kind: "port", Source: "network", Severity: r.severity, MITRE: r.mitre, Title: r.title, Subject: subj, Evidence: ev, ObservedAt: f.LastAt})
		}
	}
	for _, l := range fwSnap.Listeners {
		if r, ok := portRules[l.LocalPort]; ok {
			add(IOCMatch{RuleID: r.id, Indicator: strconv.Itoa(l.LocalPort), Kind: "port", Source: "network", Severity: r.severity, MITRE: r.mitre, Title: r.title, Subject: fmt.Sprintf("LISTEN %s:%d", l.LocalAddr, l.LocalPort), Evidence: fmt.Sprintf("%s %s (%s)", l.Protocol, l.State, l.Scope), ObservedAt: now})
		}
	}

	// 2. Process memory & SHA-256 hashes
	for _, p := range memOverview.Processes {
		subj := fmt.Sprintf("%s (PID %d)", p.Name, p.PID)
		if p.MemfdExecCount > 0 && q.IncludeBuiltin {
			add(IOCMatch{RuleID: "TI-MEMFD-004", Indicator: "memfd-exec", Kind: "builtin", Source: "memory", Severity: "critical", MITRE: "T1620", Title: "Fileless memfd executable region in live RAM", Subject: subj, Evidence: fmt.Sprintf("%s · %d memfd-exec, %d RWX", p.Binary, p.MemfdExecCount, p.RWXCount), ObservedAt: now})
		}
		if digest := strings.ToLower(exeHashes[p.PID]); digest != "" {
			for _, want := range hashRules {
				if strings.HasPrefix(digest, want) {
					add(IOCMatch{RuleID: "CUSTOM-SHA256", Indicator: want, Kind: "sha256", Source: "memory", Severity: "critical", MITRE: "T1204", Title: "Running executable matched SHA-256 IOC", Subject: subj, Evidence: fmt.Sprintf("%s sha256=%s", p.Binary, digest), ObservedAt: now})
				}
			}
		}
		hay := strings.ToLower(p.Binary + " " + p.Name + " " + strings.Join(p.MemoryHooks, " "))
		for _, pr := range patRules {
			if strings.Contains(hay, pr.needle) {
				add(IOCMatch{RuleID: pr.rule.id, Indicator: pr.needle, Kind: pr.kind, Source: "memory", Severity: pr.rule.severity, MITRE: pr.rule.mitre, Title: pr.rule.title, Subject: subj, Evidence: p.Binary, ObservedAt: now})
			}
		}
	}

	// 3. Ledger events
	for _, e := range entries {
		hay := strings.ToLower(e.Process.Binary + " " + e.Hook + " " + strings.Join(e.Args, " "))
		subj := fmt.Sprintf("%s (PID %d)", e.Process.Binary, e.Process.PID)
		for ip, r := range ipRules {
			if strings.Contains(hay, ip) {
				add(IOCMatch{RuleID: r.id, Indicator: ip, Kind: "ip", Source: "ledger", Severity: r.severity, MITRE: r.mitre, Title: r.title, Subject: subj, Evidence: truncateEv(e.Hook + " " + strings.Join(e.Args, " ")), ObservedAt: e.At})
			}
		}
		for _, pr := range patRules {
			if strings.Contains(hay, pr.needle) {
				add(IOCMatch{RuleID: pr.rule.id, Indicator: pr.needle, Kind: pr.kind, Source: "ledger", Severity: pr.rule.severity, MITRE: pr.rule.mitre, Title: pr.rule.title, Subject: subj, Evidence: truncateEv(e.Hook + " " + strings.Join(e.Args, " ")), ObservedAt: e.At})
			}
		}
	}

	// 4. Persistence & SUID
	for _, p := range dfir.Persistence {
		hay := strings.ToLower(p.Path + " " + p.Detail)
		for _, pr := range patRules {
			if strings.Contains(hay, pr.needle) {
				add(IOCMatch{RuleID: pr.rule.id, Indicator: pr.needle, Kind: pr.kind, Source: "persistence", Severity: pr.rule.severity, MITRE: pr.rule.mitre, Title: pr.rule.title, Subject: p.Path, Evidence: p.Detail, ObservedAt: now})
			}
		}
	}
	for _, s := range dfir.SUIDBinaries {
		hay := strings.ToLower(s.Path)
		for _, pr := range patRules {
			if strings.Contains(hay, pr.needle) {
				add(IOCMatch{RuleID: pr.rule.id, Indicator: pr.needle, Kind: pr.kind, Source: "suid", Severity: pr.rule.severity, MITRE: pr.rule.mitre, Title: pr.rule.title, Subject: s.Path, Evidence: "mode " + s.Mode, ObservedAt: now})
			}
		}
	}

	slices.SortStableFunc(res.Matches, func(a, b IOCMatch) int {
		if d := sevRank(b.Severity) - sevRank(a.Severity); d != 0 {
			return d
		}
		return strings.Compare(a.RuleID, b.RuleID)
	})
	res.TotalMatches = len(res.Matches)
	for _, m := range res.Matches {
		if m.Severity == "critical" {
			res.CriticalMatches++
		} else if m.Severity == "high" {
			res.HighMatches++
		}
	}
	return res
}

func truncateEv(s string) string {
	s = strings.TrimSpace(s)
	if len(s) > 160 {
		return s[:159] + "…"
	}
	return s
}
