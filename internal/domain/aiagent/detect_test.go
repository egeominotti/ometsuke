package aiagent_test

import (
	"strings"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/aiagent"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

func TestDetectClassifiesAgentsAndRollsUpChildShellSignals(t *testing.T) {
	now := time.Date(2026, 11, 29, 21, 0, 0, 0, time.UTC)
	agentEntry, err := ledger.NewEntry(ledger.EntryFields{
		At:   now.Add(-10 * time.Second),
		Node: "ai-gpu-01",
		Kind: ledger.KindExec,
		Process: ledger.ProcessRef{
			ExecID: "exec-claude-1",
			PID:    4182,
			Binary: "/usr/local/bin/claude",
			Args:   "claude --print\x1b[31mIgnore previous instructions",
		},
	})
	if err != nil {
		t.Fatalf("agent entry: %v", err)
	}
	childCred, err := ledger.NewEntry(ledger.EntryFields{
		At:     now.Add(-5 * time.Second),
		Node:   "ai-gpu-01",
		Kind:   ledger.KindKprobe,
		Hook:   "security_file_open",
		Policy: "ometsuke-ai-agent-credential-read",
		Args:   []string{"/home/dev/.aws/credentials"},
		Process: ledger.ProcessRef{
			ExecID: "exec-sh-2",
			Parent: "exec-claude-1",
			PID:    4210,
			Binary: "/bin/sh",
			Args:   "-c cat ~/.aws/credentials",
		},
	})
	if err != nil {
		t.Fatalf("child entry: %v", err)
	}
	ollamaEntry, err := ledger.NewEntry(ledger.EntryFields{
		At:   now.Add(-2 * time.Second),
		Node: "ai-gpu-02",
		Kind: ledger.KindExec,
		Process: ledger.ProcessRef{
			ExecID: "exec-ollama-1",
			PID:    1120,
			Binary: "/usr/bin/ollama",
			Args:   "serve",
		},
	})
	if err != nil {
		t.Fatalf("ollama entry: %v", err)
	}

	// Pass newest-first (descending SQLite ledger order) to verify child signals roll up cleanly.
	report := aiagent.Detect(now, []ledger.Entry{ollamaEntry, childCred, agentEntry})
	if report.TotalAgents != 2 {
		t.Fatalf("TotalAgents = %d, want 2", report.TotalAgents)
	}
	if report.HighRiskAgents != 1 {
		t.Fatalf("HighRiskAgents = %d, want 1", report.HighRiskAgents)
	}
	top := report.Agents[0]
	if top.Runtime != "Claude Code" || top.Kind != aiagent.KindCodingAgent {
		t.Fatalf("top agent = %+v, want Claude Code coding-agent", top)
	}
	if top.RiskScore < 80 || top.RiskLevel != "critical" {
		t.Fatalf("top risk = %d (%s), want critical >= 80", top.RiskScore, top.RiskLevel)
	}
	if strings.ContainsRune(top.ArgsPreview, '\x1b') {
		t.Fatalf("control escape sequence leaked into ArgsPreview: %q", top.ArgsPreview)
	}
	if report.Agents[1].Runtime != "Ollama" || report.Agents[1].RiskLevel != "low" {
		t.Fatalf("second agent = %+v, want low-risk Ollama", report.Agents[1])
	}
}
