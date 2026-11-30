// Package aiagent classifies running AI coding agents, LLM runtimes, MCP servers,
// and agentic orchestrators from Ring 0 ledger telemetry and host process metadata.
package aiagent

import (
	"path"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

// Kind identifies the category of an observed AI runtime.
type Kind string

const (
	KindCodingAgent  Kind = "coding-agent"
	KindLLMRuntime   Kind = "llm-runtime"
	KindMCPServer    Kind = "mcp-server"
	KindOrchestrator Kind = "orchestrator"
)

// Observation describes one detected AI agent or LLM runtime and its Ring 0 risk signals.
type Observation struct {
	ID                  string    `json:"id"`
	Node                string    `json:"node"`
	Runtime             string    `json:"runtime"`
	Kind                Kind      `json:"kind"`
	PID                 uint32    `json:"pid"`
	Binary              string    `json:"binary"`
	ArgsPreview         string    `json:"args_preview"`
	ContainerID         string    `json:"container_id,omitempty"`
	RiskScore           int       `json:"risk_score"`
	RiskLevel           string    `json:"risk_level"`
	Signals             []string  `json:"signals"`
	RecommendedPack     string    `json:"recommended_pack"`
	RecommendedPolicies []string  `json:"recommended_policies"`
	LastSeen            time.Time `json:"last_seen"`
}

// Report aggregates discovered AI agents and recommended Ring 0 protection posture.
type Report struct {
	GeneratedAt     time.Time     `json:"generated_at"`
	TotalAgents     int           `json:"total_agents"`
	HighRiskAgents  int           `json:"high_risk_agents"`
	RecommendedPack string        `json:"recommended_pack"`
	Agents          []Observation `json:"agents"`
}

type signature struct {
	runtime string
	kind    Kind
	tokens  []string
}

var signatures = []signature{
	{runtime: "Claude Code", kind: KindCodingAgent, tokens: []string{"claude", "@anthropic-ai/claude-code"}},
	{runtime: "OpenAI Codex", kind: KindCodingAgent, tokens: []string{"codex", "@openai/codex"}},
	{runtime: "Cursor Agent", kind: KindCodingAgent, tokens: []string{"cursor-agent", "cursor"}},
	{runtime: "Aider", kind: KindCodingAgent, tokens: []string{"aider"}},
	{runtime: "OpenCode / Goose", kind: KindCodingAgent, tokens: []string{"opencode", "goose", "openclaw"}},
	{runtime: "MCP Server", kind: KindMCPServer, tokens: []string{"mcp-stdio", "mcp-server", "modelcontextprotocol"}},
	{runtime: "Ollama", kind: KindLLMRuntime, tokens: []string{"ollama"}},
	{runtime: "vLLM / LiteLLM", kind: KindLLMRuntime, tokens: []string{"vllm", "litellm", "tritonserver", "llama-server", "tgi"}},
	{runtime: "Agent Orchestrator", kind: KindOrchestrator, tokens: []string{"langgraph", "crewai", "autogen", "langchain", "pydantic-ai"}},
}

// Detect inspects ledger entries (including process execs and kprobes) and returns
// a deterministic, sanitized inventory of running AI agents and their Ring 0 risk posture.
func Detect(now time.Time, entries []ledger.Entry) Report {
	type acc struct {
		obs     Observation
		signals map[string]struct{}
		recs    map[string]struct{}
	}
	found := make(map[string]*acc)

	// Index ExecID -> parent ExecID and recognized AI agent ExecIDs so multi-hop
	// descendant calls (agent -> /bin/sh -> curl) roll up onto the parent agent.
	agentByExec := make(map[ledger.ExecID]string)
	parentByExec := make(map[ledger.ExecID]ledger.ExecID, len(entries))

	// Pass 1: discover all AI agents regardless of chronological (DESC/ASC) entry order.
	for _, e := range entries {
		if e.Process.ExecID != "" && e.Process.Parent != "" && e.Process.Parent != e.Process.ExecID {
			parentByExec[e.Process.ExecID] = e.Process.Parent
		}
		bin := sanitize(e.Process.Binary)
		args := sanitize(e.Process.Args)
		sig, matched := matchSignature(bin, args)
		if !matched {
			continue
		}
		key := e.Node + ":" + string(e.Process.ExecID)
		agentByExec[e.Process.ExecID] = key
		if _, ok := found[key]; !ok {
			found[key] = &acc{
				obs: Observation{
					ID:              key,
					Node:            sanitize(e.Node),
					Runtime:         sig.runtime,
					Kind:            sig.kind,
					PID:             e.Process.PID,
					Binary:          bin,
					ArgsPreview:     truncate(args, 140),
					ContainerID:     sanitize(string(e.Process.Container)),
					RecommendedPack: "ai-agent-runtime-guard",
					LastSeen:        e.At.UTC(),
				},
				signals: make(map[string]struct{}),
				recs: map[string]struct{}{
					"ai-agent-credential-read": {},
					"ai-agent-shell-escape":    {},
				},
			}
		}
	}

	// Pass 2: roll up direct agent events and descendant tool events (up to 8 ancestor hops).
	for _, e := range entries {
		key := agentByExec[e.Process.ExecID]
		cur := e.Process.Parent
		for hops := 0; key == "" && cur != "" && hops < 8; hops++ {
			if k := agentByExec[cur]; k != "" {
				key = k
				break
			}
			next := parentByExec[cur]
			if next == cur {
				break
			}
			cur = next
		}
		if key == "" {
			continue
		}
		item := found[key]
		if e.At.UTC().After(item.obs.LastSeen) {
			item.obs.LastSeen = e.At.UTC()
		}
		scoreEntry(item.signals, item.recs, e, sanitize(e.Process.Binary))
	}

	agents := make([]Observation, 0, len(found))
	highRisk := 0
	for _, a := range found {
		a.obs.Signals = sortedKeys(a.signals)
		a.obs.RecommendedPolicies = sortedKeys(a.recs)
		a.obs.RiskScore = computeRisk(a.obs.Kind, a.obs.Signals)
		a.obs.RiskLevel = riskLevel(a.obs.RiskScore)
		if a.obs.RiskScore >= 60 {
			highRisk++
		}
		agents = append(agents, a.obs)
	}
	slices.SortFunc(agents, func(a, b Observation) int {
		if a.RiskScore != b.RiskScore {
			return b.RiskScore - a.RiskScore
		}
		return strings.Compare(a.ID, b.ID)
	})
	return Report{
		GeneratedAt:     now.UTC(),
		TotalAgents:     len(agents),
		HighRiskAgents:  highRisk,
		RecommendedPack: "ai-agent-runtime-guard",
		Agents:          agents,
	}
}

var signalWeights = map[string]int{
	"host-credential-access":    40,
	"cloud-imds-ssrf":           45,
	"container-socket-access":   45,
	"mcp-config-write":          35,
	"child-shell-or-net-tool":   20,
	"outbound-tcp-egress":       15,
	"gpu-or-model-weight-touch": 20,
}

func lowerArgs(extra []string, procArgs string) string {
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

func scoreEntry(signals, recs map[string]struct{}, e ledger.Entry, bin string) {
	joinedArgs := lowerArgs(e.Args, e.Process.Args)
	base := strings.ToLower(path.Base(bin))
	pol := strings.ToLower(e.Policy)

	if strings.Contains(joinedArgs, ".aws") || strings.Contains(joinedArgs, ".ssh") || strings.Contains(joinedArgs, ".kube") || strings.Contains(pol, "credential") {
		signals["host-credential-access"] = struct{}{}
		recs["ai-agent-credential-read"] = struct{}{}
	}
	if strings.Contains(joinedArgs, "169.254.169.254") || strings.Contains(pol, "imds") || strings.Contains(pol, "metadata") {
		signals["cloud-imds-ssrf"] = struct{}{}
		recs["ai-agent-imds-ssrf"] = struct{}{}
	}
	if strings.Contains(joinedArgs, "docker.sock") || strings.Contains(joinedArgs, "containerd.sock") {
		signals["container-socket-access"] = struct{}{}
		recs["ai-agent-docker-sock"] = struct{}{}
	}
	if strings.Contains(joinedArgs, "mcp.json") || strings.Contains(joinedArgs, "claude_desktop_config.json") {
		signals["mcp-config-write"] = struct{}{}
		recs["ai-agent-mcp-config-tamper"] = struct{}{}
	}
	if base == "sh" || base == "bash" || base == "nc" || base == "ncat" || base == "curl" || base == "wget" {
		signals["child-shell-or-net-tool"] = struct{}{}
		recs["ai-agent-prompt-exfil-egress"] = struct{}{}
	}
	if e.Hook == "tcp_connect" {
		signals["outbound-tcp-egress"] = struct{}{}
		recs["ai-agent-prompt-exfil-egress"] = struct{}{}
	}
	if strings.Contains(joinedArgs, "/dev/nvidia") || strings.Contains(joinedArgs, ".safetensors") || strings.Contains(joinedArgs, ".gguf") {
		signals["gpu-or-model-weight-touch"] = struct{}{}
		recs["ai-agent-model-weight-tamper"] = struct{}{}
		recs["ai-agent-gpu-hijack"] = struct{}{}
	}
}

func computeRisk(kind Kind, signals []string) int {
	score := 15
	if kind == KindCodingAgent || kind == KindOrchestrator {
		score = 25
	}
	for _, s := range signals {
		score += signalWeights[s]
	}
	return min(score, 100)
}

func riskLevel(score int) string {
	switch {
	case score >= 80:
		return "critical"
	case score >= 60:
		return "high"
	case score >= 35:
		return "medium"
	default:
		return "low"
	}
}

func sortedKeys(m map[string]struct{}) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}

func sanitize(s string) string {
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

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "..."
}
