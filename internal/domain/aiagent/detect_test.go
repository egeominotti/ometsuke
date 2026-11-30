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

func TestDetectAvoidsSubstringFalsePositivesAndRollsUpGrandchildren(t *testing.T) {
	now := time.Date(2026, 11, 29, 21, 0, 0, 0, time.UTC)
	benign1, _ := ledger.NewEntry(ledger.EntryFields{
		At: now, Node: "db-01", Kind: ledger.KindExec,
		Process: ledger.ProcessRef{ExecID: "b1", PID: 100, Binary: "/usr/bin/setgid", Args: "postgis --sql_cursor=1"},
	})
	benign2, _ := ledger.NewEntry(ledger.EntryFields{
		At: now, Node: "app-01", Kind: ledger.KindExec,
		Process: ledger.ProcessRef{ExecID: "b2", PID: 101, Binary: "/usr/bin/node", Args: "node mongoose-migrate.js"},
	})
	claude, _ := ledger.NewEntry(ledger.EntryFields{
		At: now.Add(-10 * time.Second), Node: "ai-01", Kind: ledger.KindExec,
		Process: ledger.ProcessRef{ExecID: "e-claude", PID: 200, Binary: "/usr/local/bin/claude", Args: "claude"},
	})
	shellChild, _ := ledger.NewEntry(ledger.EntryFields{
		At: now.Add(-8 * time.Second), Node: "ai-01", Kind: ledger.KindExec,
		Process: ledger.ProcessRef{ExecID: "e-sh", Parent: "e-claude", PID: 201, Binary: "/bin/sh", Args: "-c curl"},
	})
	curlGrandchild, _ := ledger.NewEntry(ledger.EntryFields{
		At: now.Add(-5 * time.Second), Node: "ai-01", Kind: ledger.KindKprobe, Hook: "tcp_connect",
		Args:    []string{"169.254.169.254"},
		Process: ledger.ProcessRef{ExecID: "e-curl", Parent: "e-sh", PID: 202, Binary: "/usr/bin/curl", Args: "curl http://169.254.169.254/latest/meta-data/"},
	})

	rep := aiagent.Detect(now, []ledger.Entry{benign1, benign2, curlGrandchild, shellChild, claude})
	if rep.TotalAgents != 1 {
		t.Fatalf("TotalAgents = %d, want 1 (false positives leaked: %+v)", rep.TotalAgents, rep.Agents)
	}
	got := rep.Agents[0]
	if got.Runtime != "Claude Code" {
		t.Fatalf("Runtime = %q, want Claude Code", got.Runtime)
	}
	hasIMDS := false
	for _, s := range got.Signals {
		if s == "cloud-imds-ssrf" {
			hasIMDS = true
		}
	}
	if !hasIMDS {
		t.Fatalf("grandchild IMDS SSRF signal did not roll up onto Claude Code: signals=%v", got.Signals)
	}
}
