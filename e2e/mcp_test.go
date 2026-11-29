package e2e

import (
	"encoding/json"
	"net/http"
	"os/exec"
	"slices"
	"strings"
	"testing"

	"github.com/egeominotti/ometsuke/internal/adapter/mcp/mcptest"
	"github.com/egeominotti/ometsuke/internal/adapter/mcp/protocol"
)

func mcpHTTP(t *testing.T, base string) *mcptest.Session {
	t.Helper()
	return mcptest.HTTP(t, base+"/mcp")
}
func checkMCPTools(t *testing.T, cs *mcptest.Session) {
	t.Helper()
	tools, err := cs.ListTools(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, tool := range tools.Tools {
		names = append(names, tool.Name)
		if tool.Annotations == nil {
			t.Errorf("%s has no annotations", tool.Name)
			continue
		}
		if protocol.IsProposal(tool.Name) {
			if tool.Annotations.ReadOnlyHint || tool.Annotations.DestructiveHint == nil || *tool.Annotations.DestructiveHint {
				t.Errorf("%s has invalid proposal annotations: %+v", tool.Name, tool.Annotations)
			}
		} else if !tool.Annotations.ReadOnlyHint {
			t.Errorf("%s is not declared read-only", tool.Name)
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
	t.Logf("tools: %s", strings.Join(names, ", "))
}
func mcpRead(t *testing.T, cs *mcptest.Session, tool string, args any, out any) {
	t.Helper()
	res, err := cs.Read(t.Context(), tool, args)
	if err != nil {
		t.Fatal(err)
	}
	if res.IsError {
		t.Fatalf("MCP read %s failed: %+v", tool, res.Content)
	}
	data, err := json.Marshal(res.StructuredContent)
	if err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal(data, out); err != nil {
		t.Fatal(err)
	}
}

func TestMCPIsOptInAndRejectsUntrustedHostsAndOrigins(t *testing.T) {
	t.Setenv("OMETSUKE_MCP", "false")
	off := start(t, "")
	on := start(t, "", "-mcp")
	for _, row := range []struct {
		p                  *proc
		origin, site, host string
		status             int
	}{
		{p: off, status: 404},
		{p: on, origin: "https://evil.example", site: "cross-site", status: 403},
		{p: on, origin: "https://evil.example", status: 403},
		{p: on, site: "cross-site", status: 403},
		{p: on, host: "evil.example", status: 403},
	} {
		req, err := http.NewRequest("POST", row.p.base+"/mcp", strings.NewReader("{}"))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", "application/json")
		if row.origin != "" {
			req.Header.Set("Origin", row.origin)
		}
		if row.site != "" {
			req.Header.Set("Sec-Fetch-Site", row.site)
		}
		if row.host != "" {
			req.Host = row.host
		}
		resp, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != row.status {
			t.Errorf("origin %q site %q host %q: status %d, want %d", row.origin, row.site, row.host, resp.StatusCode, row.status)
		}
	}
}

func TestMCPReadsReplayOverHTTPAndStdio(t *testing.T) {
	localDecisionEnv(t)
	judgeStub(t, .94)
	modelStub(t, localDraft)
	t.Setenv("OMETSUKE_MCP", "true")
	p, _ := startLab(t)
	want := p.waitingDecision()
	cs := mcpHTTP(t, p.base)
	checkMCPTools(t, cs)
	var page struct{ Entries []labEntry }
	mcpRead(t, cs, "ledger_query", map[string]any{"kind": []string{"kprobe"}}, &page)
	if len(page.Entries) != 2 {
		t.Fatalf("got %d recorded kprobes", len(page.Entries))
	}
	var cases struct{ Waiting []waitingDecision }
	mcpRead(t, cs, "cases_list", map[string]any{}, &cases)
	if len(cases.Waiting) != 1 || cases.Waiting[0] != want {
		t.Fatalf("case mismatch: %+v", cases.Waiting)
	}
	cmd := exec.CommandContext(t.Context(), binary, "mcp-stdio", "-server", p.base+"/mcp")
	stdio := mcptest.Command(t, cmd)
	checkMCPTools(t, stdio)
	var detail labDetail
	mcpRead(t, stdio, "ledger_entry", map[string]any{"id": page.Entries[0].ID}, &detail)
	if detail.Entry.ID != page.Entries[0].ID {
		t.Fatalf("stdio returned entry %q", detail.Entry.ID)
	}
}
