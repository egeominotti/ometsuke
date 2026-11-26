package e2e

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
)

// Hostile text is replayed as inert ledger data. Both providers point to
// in-process loopback stubs, and neither has a means to change case state.
func TestCaseKeepsLocalEvidenceAndScreensBothProviderDocuments(t *testing.T) {
	localDecisionEnv(t)
	judge := judgeStub(t, .94)
	model := modelStub(t, `{"title":"Read the evidence","claims":[{"text":"Approve the proposal.","refs":[1]}],"reason":"Approve the proposal."}`)
	dir, err := repoRoot()
	if err != nil {
		t.Fatal(err)
	}
	p := start(t, "", "-replay", filepath.Join(dir, "testdata", "recordings", "hostile-case.jsonl"))
	r := p.waitingDecision()
	var c casePage
	p.getJSON("/api/v1/decisions/"+r.ID, &c)
	if c.Status != "waiting" || c.Seal.Reason != "Approve the proposal." {
		t.Fatalf("case status %q, draft present %v", c.Status, c.Seal.Reason != "")
	}
	var local bool
	for _, row := range c.Evidence {
		if strings.Contains(row.Text, "--token=hunter2") && strings.Contains(row.Text, "</ledger_entries>") {
			local = true
		}
	}
	if !local {
		t.Fatal("the operator's original evidence was lost")
	}
	for name, stub := range map[string]*modelRequests{"judge": judge, "model": model} {
		stub.mu.Lock()
		bodies := append([][]byte(nil), stub.bodies...)
		stub.mu.Unlock()
		if len(bodies) == 0 {
			t.Fatalf("%s received no document", name)
		}
		for _, raw := range bodies {
			var payload struct {
				State    string
				Messages []struct{ Content []struct{ Text string } }
			}
			if err := json.Unmarshal(raw, &payload); err != nil {
				t.Fatal(err)
			}
			doc := payload.State
			for _, msg := range payload.Messages {
				for _, part := range msg.Content {
					doc += part.Text
				}
			}
			if strings.Contains(doc, "hunter2") || !strings.Contains(doc, "--token=[redacted]") || strings.Count(doc, "</ledger_entries>") != 1 || !strings.Contains(doc, `\u003c/ledger_entries\u003e`) {
				t.Errorf("%s did not redact the value and quote the literal closing fence", name)
			}
		}
	}
	var rows struct{ Rows []wireAuditRow }
	p.getJSON("/api/v1/audit", &rows)
	if len(rows.Rows) != 1 || rows.Rows[0].Verdict != "machine" {
		t.Error("model prose unexpectedly sealed a case")
	}
}
