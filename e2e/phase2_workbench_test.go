package e2e

import (
	"bytes"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/egeominotti/ometsuke/internal/domain/proposal"
)

func TestPhase2ProposalsCaseDraftCompareAndGraphEditor(t *testing.T) {
	localDecisionEnv(t)
	judgeStub(t, .94)
	modelStub(t, localDraft)
	t.Setenv("OMETSUKE_MCP", "true")
	p, _ := startLab(t)
	waiting := p.waitingDecision()

	// 1. MCP agent proposes an unproven policy draft (A-4) and case recommendation (A-5).
	cs := mcpHTTP(t, p.base)
	watchYAML, err := proposal.WatchPolicyYAML("mcp-watch-tmp", "connections", "/tmp/payload")
	if err != nil {
		t.Fatal(err)
	}
	var propRes map[string]any
	mcpRead(t, cs, "policy_propose", map[string]any{
		"text":   watchYAML,
		"reason": "Monitor /tmp/payload connections in watch mode",
	}, &propRes)
	if propRes["standing"] != "unproven" || propRes["requires_human_seal"] != true {
		t.Fatalf("unexpected policy_propose response: %+v", propRes)
	}

	var recRes map[string]any
	mcpRead(t, cs, "case_recommend", map[string]any{
		"case_id": 1,
		"verdict": "review",
		"summary": "Verify container binary provenance before isolation",
	}, &recRes)
	if recRes["verdict"] != "review" || recRes["requires_human_seal"] != true {
		t.Fatalf("unexpected case_recommend response: %+v", recRes)
	}

	// Verify drafts and recommendations are readable via HTTP API.
	var draftList struct {
		Drafts []struct {
			Name     string `json:"name"`
			Standing string `json:"standing"`
		} `json:"drafts"`
	}
	getJSON(t, p.base+"/api/v1/proposals/policies", &draftList)
	if len(draftList.Drafts) != 1 || draftList.Drafts[0].Name != "mcp-watch-tmp" || draftList.Drafts[0].Standing != "unproven" {
		t.Fatalf("unexpected policy drafts: %+v", draftList)
	}

	var recList struct {
		Recommendations []struct {
			Verdict string `json:"verdict"`
			Summary string `json:"summary"`
		} `json:"recommendations"`
	}
	getJSON(t, p.base+"/api/v1/decisions/"+waiting.ID+"/recommendations", &recList)
	if len(recList.Recommendations) != 1 || recList.Recommendations[0].Verdict != "review" {
		t.Fatalf("unexpected case recommendations: %+v", recList)
	}

	// 2. Case policy draft (E-8) produces schema-valid, monitor-first unproven YAML.
	var caseDraft struct {
		Name     string `json:"name"`
		Mode     string `json:"mode"`
		Standing string `json:"standing"`
		YAML     string `json:"yaml"`
		Problems []any  `json:"problems"`
	}
	getJSON(t, p.base+"/api/v1/decisions/"+waiting.ID+"/policy-draft", &caseDraft)
	if caseDraft.Mode != "monitor" || caseDraft.Standing != "unproven" || len(caseDraft.Problems) != 0 || !strings.Contains(caseDraft.YAML, "kind: TracingPolicy") {
		t.Fatalf("unexpected case policy draft: %+v", caseDraft)
	}

	// 3. Graph source + validate + compare + sealed save (J-8 & J-9).
	var src struct {
		Name     string `json:"name"`
		Revision int    `json:"revision"`
		YAML     string `json:"yaml"`
	}
	getJSON(t, p.base+"/api/v1/graphs/exec-in-container/source", &src)
	if src.Name != "exec-in-container" || src.Revision < 1 || !strings.Contains(src.YAML, "steps:") {
		t.Fatalf("unexpected graph source: %+v", src)
	}

	// Compare baseline vs tighter threshold (yes_at=0.98 flips p=0.94 from isolate to review).
	var cmpRes struct {
		Sampled      int `json:"sampled"`
		ChangedCount int `json:"changed_count"`
		Left         struct {
			Isolate int `json:"isolate"`
		} `json:"left"`
		Right struct {
			Review int `json:"review"`
		} `json:"right"`
	}
	doMutJSON(t, p, http.MethodPost, "/api/v1/graphs/compare", map[string]any{
		"left_graph":   "exec-in-container",
		"right_graph":  "exec-in-container",
		"right_yes_at": 0.98,
	}, &cmpRes)
	if cmpRes.Sampled == 0 || cmpRes.ChangedCount < 1 || cmpRes.Left.Isolate < 1 || cmpRes.Right.Review < 1 {
		t.Fatalf("unexpected compare result: %+v", cmpRes)
	}

	// Validate edited revision 2 YAML and save under human seal.
	rev2YAML := strings.Replace(src.YAML, "revision: 1", "revision: 2", 1)
	var valRes struct {
		Valid    bool     `json:"valid"`
		Revision int      `json:"revision"`
		Problems []string `json:"problems"`
	}
	doMutJSON(t, p, http.MethodPost, "/api/v1/graphs/validate", map[string]any{"yaml": rev2YAML}, &valRes)
	if !valRes.Valid || valRes.Revision != 2 || len(valRes.Problems) != 0 {
		t.Fatalf("unexpected validation result: %+v", valRes)
	}

	var saveRes struct {
		Name     string `json:"name"`
		Revision int    `json:"revision"`
	}
	doMutJSON(t, p, http.MethodPut, "/api/v1/graphs/exec-in-container", map[string]any{
		"yaml":   rev2YAML,
		"reason": "Bump revision after threshold calibration check",
	}, &saveRes)
	if saveRes.Name != "exec-in-container" || saveRes.Revision != 2 {
		t.Fatalf("unexpected save result: %+v", saveRes)
	}

	// Verify audit recorded both agent-proposal and graph-edit entries.
	var auditResp struct {
		Rows []struct {
			What string `json:"what"`
			By   string `json:"by"`
		} `json:"rows"`
	}
	getJSON(t, p.base+"/api/v1/audit", &auditResp)
	var sawAgent, sawGraphEdit bool
	for _, row := range auditResp.Rows {
		if strings.Contains(row.By, "(agent)") {
			sawAgent = true
		}
		if strings.Contains(row.What, "Saved decision graph revision") {
			sawGraphEdit = true
		}
	}
	if !sawAgent || !sawGraphEdit {
		t.Fatalf("expected agent proposal and graph edit in audit log, got %+v", auditResp.Rows)
	}
}

func getJSON(t *testing.T, url string, out any) {
	t.Helper()
	resp, err := client.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET %s = %d, want 200", url, resp.StatusCode)
	}
	if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
		t.Fatal(err)
	}
}

func doMutJSON(t *testing.T, p *proc, method, path string, body any, out any) {
	t.Helper()
	raw, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	req, err := http.NewRequest(method, p.base+path, bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Origin", p.base)
	req.Header.Set("Ometsuke-Token", p.token())
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("%s %s = %d, want 200", method, path, resp.StatusCode)
	}
	if out != nil {
		if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
			t.Fatal(err)
		}
	}
}
