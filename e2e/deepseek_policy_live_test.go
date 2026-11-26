package e2e

import (
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// One synthetic observation yields one candidate. The user asks for a
// recommendation. The application resolves its cited target locally and
// returns an editable suggestion without contacting a live Tetragon agent.
func TestDeepSeekPolicyDraftLive(t *testing.T) {
	key := enableDeepSeek(t)
	const executable = "/opt/synthetic/bin/report-job"
	file := filepath.Join(t.TempDir(), "policy-observation.jsonl")
	const event = `{"process_kprobe":{"process":{"exec_id":"synthetic-execution","binary":"` + executable + `","pid":42},"function_name":"tcp_connect"},"node_name":"synthetic-fixture","time":"2026-06-01T10:00:00Z"}`
	if err := os.WriteFile(file, []byte(event+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	p := startSettings(t, []string{key}, "-replay", file)
	p.entries(1, 5*time.Second)
	q := map[string]any{"section": "policies", "question": "Which recorded executable should I monitor for TCP connections? Recommend one available monitor-only candidate and cite its source.", "draft_policy": true}
	var reply struct {
		Model  string
		Claims []struct {
			Text string
			Refs []int
		}
		Sources []struct{ N int }
		Draft   *struct{ Activity, Scope, Path string }
	}
	start := time.Now()
	if code := p.casePost("/api/v1/assist", q, &reply); code != http.StatusOK {
		t.Fatalf("assistant returned HTTP %d", code)
	}
	if reply.Model != "deepseek-flash" || len(reply.Claims) == 0 || reply.Draft == nil || reply.Draft.Activity != "connections" || reply.Draft.Scope != "exact" || reply.Draft.Path != executable {
		t.Fatal("the hosted answer did not produce the observed executable's monitor-only draft")
	}
	for _, claim := range reply.Claims {
		if claim.Text == "" || len(claim.Refs) == 0 {
			t.Fatal("the answer included a claim without evidence")
		}
		for _, n := range claim.Refs {
			if n < 1 || n > len(reply.Sources) || reply.Sources[n-1].N != n {
				t.Fatal("the answer referenced a missing source")
			}
		}
	}
	t.Logf("hosted policy suggestion: %d sourced claims, exact observed executable, %s", len(reply.Claims), time.Since(start).Round(time.Millisecond))
}
