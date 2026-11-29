package mcp

import (
	"bytes"
	"io"
	"log/slog"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/egeominotti/ometsuke/internal/adapter/mcp/protocol"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

func session(t *testing.T, u Uses) *sdk.ClientSession {
	t.Helper()
	server := newServer(u, "test", slog.New(slog.NewTextHandler(io.Discard, nil)))
	left, right := sdk.NewInMemoryTransports()
	ss, err := server.Connect(t.Context(), left, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ss.Close() })
	cs, err := sdk.NewClient(&sdk.Implementation{Name: "test", Version: "1"}, nil).Connect(t.Context(), right, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cs.Close() })
	return cs
}
func TestElevenReadAndProposalTools(t *testing.T) {
	cs := session(t, Uses{})
	res, err := cs.ListTools(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, tool := range res.Tools {
		names = append(names, tool.Name)
		a := tool.Annotations
		if tool.Description == "" || tool.InputSchema == nil || a == nil || a.OpenWorldHint == nil || *a.OpenWorldHint {
			t.Errorf("declaration: %+v", tool)
			continue
		}
		if protocol.IsProposal(tool.Name) {
			if a.ReadOnlyHint || a.DestructiveHint == nil || *a.DestructiveHint {
				t.Errorf("proposal tool annotations: %+v", tool)
			}
		} else if !a.ReadOnlyHint || !a.IdempotentHint {
			t.Errorf("read tool annotations: %+v", tool)
		}
	}
	slices.Sort(names)
	want := []string{
		"ai_agents_inspect", "audit_read", "audit_verify", "case_read", "case_recommend", "cases_list",
		"compliance_posture", "firewall_live", "fleet_lateral_movement", "fleet_nodes",
		"forensics_diff", "forensics_fim", "forensics_ioc_scan", "forensics_sweep",
		"gitops_manifest_preview", "hardening_posture", "health_read", "incident_timeline",
		"kernel_live", "ledger_entry", "ledger_query", "memory_process", "memory_processes",
		"policies_list", "policy_propose", "policy_validate", "process_tree", "seal_approvals_list",
	}
	if !slices.Equal(names, want) {
		t.Fatalf("advertised %v", names)
	}
}

func TestStatelessHTTPLogsTheOperationWithoutArguments(t *testing.T) {
	var logs bytes.Buffer
	h := httptest.NewServer(Handler(Uses{Policies: policyReader{}}, "1", slog.New(slog.NewJSONHandler(&logs, nil))))
	defer h.Close()
	cs, err := sdk.NewClient(&sdk.Implementation{Name: "test", Version: "1"}, nil).Connect(t.Context(), &sdk.StreamableClientTransport{Endpoint: h.URL, DisableStandaloneSSE: true}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer cs.Close()
	got := call(t, cs, "policy_validate", map[string]any{"text": "CANARY-private-input"})
	if got.IsError {
		t.Fatal("validation failed")
	}
	line := logs.String()
	if !strings.Contains(line, `"client":"test"`) || !strings.Contains(line, `"tool":"policy_validate"`) || !strings.Contains(line, `"duration":`) || strings.Contains(line, "CANARY") {
		t.Errorf("unexpected log %q", line)
	}
}

func TestAbsentClientNameUsesFallback(t *testing.T) {
	for _, p := range []*sdk.InitializeParams{nil, {}, {ClientInfo: &sdk.Implementation{}}} {
		if clientName(p) != "unnamed client" {
			t.Fatal("missing name did not use fallback")
		}
	}
}

func TestStatelessToolCallAtSupportedProtocolVersions(t *testing.T) {
	h := httptest.NewServer(Handler(Uses{Policies: policyReader{}}, "1", slog.New(slog.DiscardHandler)))
	defer h.Close()
	for _, version := range sdk.SupportedProtocolVersions() {
		t.Run(version, func(t *testing.T) {
			client := sdk.NewClient(&sdk.Implementation{Name: "fixture", Version: "1"}, nil)
			cs, err := client.Connect(t.Context(), &sdk.StreamableClientTransport{Endpoint: h.URL, DisableStandaloneSSE: true}, &sdk.ClientSessionOptions{ProtocolVersion: version})
			if err != nil {
				t.Fatal(err)
			}
			defer cs.Close()
			if got := cs.InitializeResult().ProtocolVersion; got != version {
				t.Fatalf("negotiated %s, want %s", got, version)
			}
			if result := call(t, cs, "policy_validate", map[string]any{"text": "synthetic"}); result.IsError {
				t.Fatal("tool call failed")
			}
		})
	}
}
