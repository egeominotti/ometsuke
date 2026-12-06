package policy

import (
	"fmt"
	"path"
	"slices"
	"strings"
	"time"
)

// BlastObservation is one monitor-mode kernel observation used for blast-radius analysis.
type BlastObservation struct {
	At        time.Time
	Policy    string
	Node      string
	Binary    string
	PID       uint32
	Container string
	Args      string
	Action    string
}

// BlastTarget summarizes one unique executable that matched a TracingPolicy in watch mode.
type BlastTarget struct {
	Binary     string   `json:"binary"`
	Count      int      `json:"count"`
	Containers []string `json:"containers,omitempty"`
	Nodes      []string `json:"nodes,omitempty"`
	SampleArgs string   `json:"sample_args,omitempty"`
	Critical   bool     `json:"critical_system"`
}

// BlastSample records one recent ledger entry that would have been blocked/killed under enforce.
type BlastSample struct {
	At        time.Time `json:"at"`
	Node      string    `json:"node,omitempty"`
	Binary    string    `json:"binary"`
	PID       uint32    `json:"pid"`
	Container string    `json:"container,omitempty"`
	Args      string    `json:"args,omitempty"`
	Action    string    `json:"action,omitempty"`
}

// BlastRadiusReport quantifies the real production impact of switching a policy to enforce
// based on recorded monitor-mode telemetry over a configurable lookback window.
type BlastRadiusReport struct {
	PolicyName        string        `json:"policy_name"`
	WindowHours       int           `json:"window_hours"`
	EvaluatedAt       time.Time     `json:"evaluated_at"`
	TotalMatches      int           `json:"total_matches"`
	UniqueBinaries    int           `json:"unique_binaries"`
	UniqueContainers  int           `json:"unique_containers"`
	UniqueNodes       int           `json:"unique_nodes"`
	RiskLevel         string        `json:"risk_level"`
	Verdict           string        `json:"verdict"`
	SystemBinariesHit []string      `json:"system_binaries_hit,omitempty"`
	TopBinaries       []BlastTarget `json:"top_binaries"`
	Nodes             []string      `json:"nodes"`
	Samples           []BlastSample `json:"samples"`
}

var criticalSystemBases = map[string]bool{
	"systemd":     true,
	"init":        true,
	"sshd":        true,
	"containerd":  true,
	"dockerd":     true,
	"kubelet":     true,
	"crio":        true,
	"tetragon":    true,
	"ometsuke":    true,
	"dbus-daemon": true,
}

// AnalyzeBlastRadius evaluates monitor-mode telemetry observations matching policyName
// within the past windowHours to estimate impact before a human seals enforce mode.
func AnalyzeBlastRadius(now time.Time, policyName string, windowHours int, entries []BlastObservation) BlastRadiusReport {
	if windowHours <= 0 {
		windowHours = 168
	}
	if windowHours > 720 {
		windowHours = 720
	}
	nowUTC := now.UTC()
	cutoff := nowUTC.Add(-time.Duration(windowHours) * time.Hour)

	type agg struct {
		count      int
		containers map[string]bool
		nodes      map[string]bool
		sampleArgs string
		critical   bool
	}
	byBin := make(map[string]*agg)
	allContainers := make(map[string]bool)
	allNodes := make(map[string]bool)
	sysHits := make(map[string]bool)
	samples := make([]BlastSample, 0, 15)
	total := 0

	for _, e := range entries {
		if e.Policy != policyName {
			continue
		}
		if !e.At.IsZero() && e.At.UTC().Before(cutoff) {
			continue
		}
		total++
		bin := strings.TrimSpace(e.Binary)
		if bin == "" {
			bin = "(unknown-binary)"
		}
		a, ok := byBin[bin]
		if !ok {
			a = &agg{
				containers: make(map[string]bool),
				nodes:      make(map[string]bool),
				critical:   isCriticalSystemBinary(bin),
			}
			byBin[bin] = a
		}
		a.count++
		if a.sampleArgs == "" && strings.TrimSpace(e.Args) != "" {
			a.sampleArgs = truncateText(e.Args, 140)
		}
		if a.critical {
			sysHits[bin] = true
		}
		cname := strings.TrimSpace(e.Container)
		if cname != "" {
			a.containers[cname] = true
			allContainers[cname] = true
		}
		if node := strings.TrimSpace(e.Node); node != "" {
			a.nodes[node] = true
			allNodes[node] = true
		}
		if len(samples) < 15 {
			samples = append(samples, BlastSample{
				At:        e.At.UTC(),
				Node:      strings.TrimSpace(e.Node),
				Binary:    bin,
				PID:       e.PID,
				Container: cname,
				Args:      truncateText(e.Args, 140),
				Action:    e.Action,
			})
		}
	}

	targets := make([]BlastTarget, 0, len(byBin))
	for bin, a := range byBin {
		targets = append(targets, BlastTarget{
			Binary:     bin,
			Count:      a.count,
			Containers: sortedKeys(a.containers, 8),
			Nodes:      sortedKeys(a.nodes, 8),
			SampleArgs: a.sampleArgs,
			Critical:   a.critical,
		})
	}
	slices.SortFunc(targets, func(a, b BlastTarget) int {
		if a.Critical != b.Critical {
			if a.Critical {
				return -1
			}
			return 1
		}
		if a.Count != b.Count {
			return b.Count - a.Count
		}
		return strings.Compare(a.Binary, b.Binary)
	})
	if len(targets) > 12 {
		targets = targets[:12]
	}

	sysList := sortedKeys(sysHits, 16)
	nodeList := sortedKeys(allNodes, 32)
	risk, verdict := blastVerdict(total, len(byBin), len(allContainers), len(allNodes), sysList, windowHours)

	return BlastRadiusReport{
		PolicyName:        policyName,
		WindowHours:       windowHours,
		EvaluatedAt:       nowUTC,
		TotalMatches:      total,
		UniqueBinaries:    len(byBin),
		UniqueContainers:  len(allContainers),
		UniqueNodes:       len(allNodes),
		RiskLevel:         risk,
		Verdict:           verdict,
		SystemBinariesHit: sysList,
		TopBinaries:       targets,
		Nodes:             nodeList,
		Samples:           samples,
	}
}

func isCriticalSystemBinary(bin string) bool {
	base := strings.ToLower(path.Base(strings.TrimSpace(bin)))
	return criticalSystemBases[base]
}

func blastVerdict(total, bins, containers, nodes int, sysHits []string, hours int) (string, string) {
	if len(sysHits) > 0 {
		return "critical", fmt.Sprintf("Lockout hazard: %d critical host/runtime binaries (%s) matched over %dh. Add fail-closed matchBinaries NoPost allowlists before enforcing.",
			len(sysHits), strings.Join(sysHits, ", "), hours)
	}
	switch {
	case total == 0:
		return "low", fmt.Sprintf("Zero monitor-mode matches recorded over the past %dh. Safe candidate for staged enforcement.", hours)
	case total <= 5 && bins <= 2:
		return "medium", fmt.Sprintf("%d match(es) across %d binary(ies) and %d container(s) over %dh. Review affected workloads before sealing enforce.",
			total, bins, containers, hours)
	default:
		return "high", fmt.Sprintf("High blast radius: %d matches across %d binaries, %d containers and %d node(s) over %dh would be blocked or killed if enforced now.",
			total, bins, containers, nodes, hours)
	}
}

func sortedKeys(m map[string]bool, limit int) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	slices.Sort(out)
	if limit > 0 && len(out) > limit {
		return out[:limit]
	}
	return out
}

func truncateText(s string, maxLen int) string {
	s = strings.TrimSpace(s)
	r := []rune(s)
	if len(r) <= maxLen {
		return s
	}
	return string(r[:maxLen]) + "..."
}
