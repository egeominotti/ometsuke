package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/egeominotti/ometsuke/internal/adapter/shared/apitypes"
	"github.com/egeominotti/ometsuke/internal/app/apptest"
	"github.com/egeominotti/ometsuke/internal/app/cases"
	"github.com/egeominotti/ometsuke/internal/app/policies"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/policy"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

type desk struct{}

func (desk) List(context.Context) (cases.Decisions, error)   { return cases.Decisions{}, nil }
func (desk) Case(context.Context, int) (cases.Detail, error) { return cases.Detail{ID: "0017"}, nil }

type policyReader struct{ err error }

func (p policyReader) View(context.Context) (policies.ListView, error) {
	return policies.ListView{}, p.err
}
func (policyReader) Validate(string) (string, []policy.Problem) { return "sample", nil }

func call(t *testing.T, cs *sdk.ClientSession, name string, args any) *sdk.CallToolResult {
	t.Helper()
	got, err := cs.CallTool(t.Context(), &sdk.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatal(err)
	}
	return got
}
func TestToolResultsMatchWireViews(t *testing.T) {
	view := &apptest.Viewer{}
	health := &apptest.Health{}
	audit := &apptest.Audit{}
	u := Uses{Viewer: view, Policies: policyReader{}, Desk: desk{}, Health: health, Audit: audit}
	cs := session(t, u)
	for _, tc := range []struct {
		name  string
		input map[string]any
		want  any
	}{
		{"ledger_query", nil, apitypes.FromPage(view.Page)},
		{"ledger_entry", map[string]any{"id": "entry-1"}, apitypes.FromDetail(view.Detail)},
		{"process_tree", map[string]any{"container": "inner"}, apitypes.FromTree(view.Forest)},
		{"policies_list", nil, apitypes.FromPolicies(policies.ListView{})},
		{"policy_validate", map[string]any{"text": "test"}, map[string]any{"name": "sample", "problems": []any{}}},
		{"cases_list", nil, apitypes.FromDecisions(cases.Decisions{})},
		{"case_read", map[string]any{"id": 17}, apitypes.FromCase(cases.Detail{ID: "0017"})},
		{"health_read", nil, apitypes.FromReport(health.Rep)},
		{"audit_read", nil, apitypes.FromAuditRows(audit.List)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := call(t, cs, tc.name, tc.input)
			data, _ := json.Marshal(got.StructuredContent)
			want, _ := json.Marshal(tc.want)
			var canonical any
			if err := json.Unmarshal(want, &canonical); err != nil {
				t.Fatal(err)
			}
			want, _ = json.Marshal(canonical)
			if got.IsError || string(data) != string(want) {
				t.Fatalf("%s vs %s (%+v)", data, want, got.Content)
			}
			if len(got.Content) != 1 || got.Content[0].(*sdk.TextContent).Text != Preface+"\n\n"+string(data) {
				t.Fatal("text and structured content disagree")
			}
		})
	}
	if view.LastQuery().Limit != 20 || audit.Asked != 50 {
		t.Fatalf("default limits %d, %d", view.LastQuery().Limit, audit.Asked)
	}
}
func TestToolProblemsDoNotBecomeProtocolErrors(t *testing.T) {
	cs := session(t, Uses{Viewer: &apptest.Viewer{Err: errors.New("private-backend-CANARY")}, Health: &apptest.Health{Err: errs.Unavailable("CANARY", "backend address")}, Policies: policyReader{errs.NotConfigured("Not connected to Tetragon", "Open an agent connection")}})
	for _, tc := range []struct {
		name  string
		input any
		word  string
	}{
		{"ledger_query", map[string]any{"limit": 101}, "limit"},
		{"case_read", map[string]any{"id": "abc"}, "id"},
		{"policy_validate", map[string]any{"text": strings.Repeat("A", 256<<10+1)}, "text"},
		{"policies_list", map[string]any{}, "Not connected to Tetragon"},
		{"ledger_entry", map[string]any{"id": "one"}, "Ometsuke could not answer"},
		{"health_read", map[string]any{}, "Ometsuke could not answer"},
	} {
		got := call(t, cs, tc.name, tc.input)
		txt := got.Content[0].(*sdk.TextContent).Text
		if !got.IsError || !strings.Contains(txt, tc.word) || strings.Contains(txt, "CANARY") {
			t.Errorf("%s: %q", tc.name, txt)
		}
	}
	if got := call(t, cs, "policy_validate", map[string]any{"text": "test"}); got.IsError {
		t.Fatal("validation required a connection")
	}
}
