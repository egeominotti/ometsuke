package fleet

import (
	"fmt"
	"path"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

// LateralEdge describes a correlated cross-node lateral movement path between two fleet nodes.
type LateralEdge struct {
	ID          string    `json:"id"`
	SourceNode  NodeID    `json:"source_node"`
	TargetNode  NodeID    `json:"target_node"`
	Protocol    string    `json:"protocol"`
	MITRE       string    `json:"mitre"`
	Severity    string    `json:"severity"`
	Confidence  int       `json:"confidence"`
	EvidenceIDs []string  `json:"evidence_ids"`
	Summary     string    `json:"summary"`
	ObservedAt  time.Time `json:"observed_at"`
}

// LateralReport summarizes cross-node lateral movement edges detected across the fleet ledger.
type LateralReport struct {
	GeneratedAt time.Time     `json:"generated_at"`
	WindowSec   int           `json:"window_sec"`
	EdgeCount   int           `json:"edge_count"`
	Edges       []LateralEdge `json:"edges"`
}

// CorrelateLateralMovement detects cross-node movement where a source node initiates SSH,
// remote execution, or TCP egress referencing another enrolled node's hostname, ID, or IP
// label, and elevates confidence when suspicious follow-up activity appears on the target
// node within window.
func CorrelateLateralMovement(now time.Time, nodes []Node, entries []ledger.Entry, window time.Duration) LateralReport {
	if window <= 0 {
		window = 15 * time.Minute
	}
	targetTokens := buildNodeTokens(nodes)
	if len(targetTokens) < 2 || len(entries) == 0 {
		return LateralReport{
			GeneratedAt: now.UTC(),
			WindowSec:   int(window.Seconds()),
			Edges:       []LateralEdge{},
		}
	}
	suspiciousOnNode := indexTargetSignals(entries)

	edgeMap := make(map[string]*LateralEdge)
	for _, e := range entries {
		src := NodeID(strings.TrimSpace(e.Node))
		if src == "" {
			continue
		}
		if !isLateralCandidate(e) {
			continue
		}
		haystack := buildLowerHaystack(e.Args, e.Process.Args)
		for target, tokens := range targetTokens {
			if target == src {
				continue
			}
			matchedTok := matchAnyToken(haystack, tokens)
			if matchedTok == "" {
				continue
			}
			proto, mitre := classifyLateral(e)
			conf := 65
			sev := "high"
			evIDs := []string{string(e.ID)}
			if followups := findFollowups(suspiciousOnNode[target], e.At, window); len(followups) > 0 {
				conf = 92
				sev = "critical"
				for _, f := range followups {
					evIDs = append(evIDs, string(f.ID))
				}
			}
			key := fmt.Sprintf("%s->%s:%s", src, target, proto)
			existing, ok := edgeMap[key]
			if !ok {
				edgeMap[key] = &LateralEdge{
					ID:          key,
					SourceNode:  src,
					TargetNode:  target,
					Protocol:    proto,
					MITRE:       mitre,
					Severity:    sev,
					Confidence:  conf,
					EvidenceIDs: dedupStrings(evIDs),
					Summary:     sanitizeText(fmt.Sprintf("%s (%s) targeted %s via %s (%s)", src, path.Base(e.Process.Binary), target, proto, matchedTok)),
					ObservedAt:  e.At.UTC(),
				}
				continue
			}
			if conf > existing.Confidence {
				existing.Confidence = conf
				existing.Severity = sev
			}
			if e.At.UTC().After(existing.ObservedAt) {
				existing.ObservedAt = e.At.UTC()
			}
			existing.EvidenceIDs = dedupStrings(append(existing.EvidenceIDs, evIDs...))
		}
	}

	edges := make([]LateralEdge, 0, len(edgeMap))
	for _, edge := range edgeMap {
		edges = append(edges, *edge)
	}
	slices.SortFunc(edges, func(a, b LateralEdge) int {
		if a.Confidence != b.Confidence {
			return b.Confidence - a.Confidence
		}
		return strings.Compare(a.ID, b.ID)
	})
	return LateralReport{
		GeneratedAt: now.UTC(),
		WindowSec:   int(window.Seconds()),
		EdgeCount:   len(edges),
		Edges:       edges,
	}
}

func buildLowerHaystack(extra []string, procArgs string) string {
	if len(extra) == 0 {
		return strings.ToLower(procArgs)
	}
	var b strings.Builder
	total := len(procArgs) + len(extra)
	for _, a := range extra {
		total += len(a)
	}
	b.Grow(total)
	for i, a := range extra {
		if i > 0 {
			b.WriteByte(' ')
		}
		b.WriteString(a)
	}
	if procArgs != "" {
		b.WriteByte(' ')
		b.WriteString(procArgs)
	}
	return strings.ToLower(b.String())
}

func buildNodeTokens(nodes []Node) map[NodeID][]string {
	out := make(map[NodeID][]string, len(nodes))
	for _, n := range nodes {
		var toks []string
		add := func(v string) {
			v = strings.ToLower(strings.TrimSpace(v))
			if len(v) >= 4 {
				toks = append(toks, v)
			}
		}
		add(string(n.ID))
		add(n.Hostname)
		for k, v := range n.Labels {
			kl := strings.ToLower(k)
			if kl == "ip" || kl == "ipv4" || kl == "host_ip" || kl == "tailscale_ip" || kl == "address" {
				add(v)
			}
		}
		if len(toks) > 0 {
			out[n.ID] = dedupStrings(toks)
		}
	}
	return out
}

func indexTargetSignals(entries []ledger.Entry) map[NodeID][]ledger.Entry {
	out := make(map[NodeID][]ledger.Entry)
	for _, e := range entries {
		nid := NodeID(strings.TrimSpace(e.Node))
		if nid == "" {
			continue
		}
		pol := strings.ToLower(e.Policy)
		if e.Severity >= ledger.SeverityMedium || strings.Contains(pol, "memfd") || strings.Contains(pol, "credential") || strings.Contains(pol, "shell") || strings.Contains(pol, "escape") {
			out[nid] = append(out[nid], e)
		}
	}
	return out
}

func isLateralCandidate(e ledger.Entry) bool {
	if e.Hook == "tcp_connect" {
		return true
	}
	base := strings.ToLower(path.Base(e.Process.Binary))
	switch base {
	case "ssh", "scp", "sftp", "rsync", "nc", "ncat", "socat", "curl", "wget", "kubectl", "docker":
		return true
	}
	pol := strings.ToLower(e.Policy)
	return strings.Contains(pol, "lateral") || strings.Contains(pol, "egress") || strings.Contains(pol, "shell")
}

func classifyLateral(e ledger.Entry) (proto, mitre string) {
	base := strings.ToLower(path.Base(e.Process.Binary))
	switch base {
	case "ssh", "scp", "sftp":
		return "ssh", "T1021.004"
	case "kubectl", "docker":
		return "container-api", "T1609"
	default:
		if e.Hook == "tcp_connect" {
			return "tcp-lateral", "T1021"
		}
		return "remote-exec", "T1021"
	}
}

func matchAnyToken(haystack string, tokens []string) string {
	for _, tok := range tokens {
		if strings.Contains(haystack, tok) {
			return tok
		}
	}
	return ""
}

func findFollowups(list []ledger.Entry, at time.Time, window time.Duration) []ledger.Entry {
	var hits []ledger.Entry
	for _, e := range list {
		delta := e.At.Sub(at)
		if delta >= -30*time.Second && delta <= window {
			hits = append(hits, e)
			if len(hits) >= 4 {
				break
			}
		}
	}
	return hits
}

func dedupStrings(in []string) []string {
	seen := make(map[string]struct{}, len(in))
	out := make([]string, 0, len(in))
	for _, s := range in {
		if s == "" {
			continue
		}
		if _, ok := seen[s]; !ok {
			seen[s] = struct{}{}
			out = append(out, s)
		}
	}
	return out
}

func sanitizeText(s string) string {
	return strings.Map(func(r rune) rune {
		if r == '\n' || r == '\r' || r == '\t' {
			return ' '
		}
		if !unicode.IsPrint(r) {
			return -1
		}
		return r
	}, s)
}
