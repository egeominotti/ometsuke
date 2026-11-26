package llm_test

import (
	"cmp"
	"net/netip"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/egeominotti/ometsuke/internal/adapter/llm"
	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
)

// A paid test sends only synthetic entries after an explicit opt-in.
func TestRealModel(t *testing.T) {
	if os.Getenv("OMETSUKE_REAL_LLM") != "1" {
		t.Skip("requires explicit approval to spend and OMETSUKE_REAL_LLM=1")
	}
	if os.Getenv("ANTHROPIC_API_KEY") == "" {
		t.Fatal("the real model needs ANTHROPIC_API_KEY")
	}
	model := cmp.Or(os.Getenv("OMETSUKE_LLM_MODEL"), "claude-opus-5-5")
	e := llm.New(func() string { return os.Getenv("ANTHROPIC_API_KEY") }, os.Getenv("ANTHROPIC_BASE_URL"), model, nil)
	draft, _, err := e.Explain(t.Context(), port.Brief{Proposal: "Review the recorded activity.", Document: porttest.JudgeDocument(t), Evidence: 3})
	if err != nil {
		t.Fatal(err)
	}
	if draft.Title == "" || draft.Reason == "" || len(draft.Claims) == 0 {
		t.Fatal("incomplete synthetic brief")
	}
}

// TestLocalModel talks only to an explicitly selected numeric loopback host,
// without credentials. The two calls contain a single fixed synthetic entry.
func TestLocalModel(t *testing.T) {
	raw := os.Getenv("OMETSUKE_TEST_LOCAL_LLM_URL")
	if raw == "" {
		t.Skip("set OMETSUKE_TEST_LOCAL_LLM_URL and OMETSUKE_TEST_LOCAL_LLM_MODEL for local inference")
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "http" || u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" {
		t.Fatal("local inference requires a plain HTTP numeric loopback URL without credentials, query or fragment")
	}
	ip, err := netip.ParseAddr(u.Hostname())
	if err != nil || !ip.IsLoopback() || ip.Zone() != "" {
		t.Fatal("local inference requires a numeric loopback address")
	}
	model := os.Getenv("OMETSUKE_TEST_LOCAL_LLM_MODEL")
	if strings.TrimSpace(model) == "" {
		t.Fatal("set OMETSUKE_TEST_LOCAL_LLM_MODEL to the installed model name")
	}
	protocol := cmp.Or(os.Getenv("OMETSUKE_TEST_LOCAL_LLM_PROTOCOL"), "openai-chat")
	e := llm.NewEndpoint(protocol, raw, model, nil, "schema")
	b := port.Brief{Proposal: "Review the recorded process.", Document: "<ledger_entries>\n1. The synthetic process /bin/true exited with status 0.\n</ledger_entries>", Evidence: 1}
	draft, _, err := e.Explain(t.Context(), b)
	if err != nil {
		t.Fatalf("local explanation failed: %v", err)
	}
	if strings.TrimSpace(draft.Title) == "" || strings.TrimSpace(draft.Reason) == "" || len(draft.Claims) == 0 || len(draft.Claims[0].Refs) != 1 || draft.Claims[0].Refs[0] != 1 {
		t.Fatal("local explanation did not cite the supplied synthetic entry")
	}
	claims, _, err := e.Answer(t.Context(), b, "What exit status is recorded? Cite entry 1.")
	if err != nil {
		t.Fatalf("local answer failed: %v", err)
	}
	if len(claims) == 0 || len(claims[0].Refs) != 1 || claims[0].Refs[0] != 1 {
		t.Fatal("local answer did not cite entry 1")
	}
}
