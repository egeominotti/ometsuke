package e2e

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestCaseBacklogSurvivesRestartAndAdmitsANewCase(t *testing.T) {
	localDecisionEnv(t)
	data := t.TempDir()
	graphs := t.TempDir()
	const graph = `graph: review-exec
revision: 1
enter: {when: 'event.kind == "exec"', settle: 1ms}
start: review
steps:
  review: {kind: action, propose: review}
`
	if err := os.WriteFile(filepath.Join(graphs, "review.yaml"), []byte(graph), 0600); err != nil {
		t.Fatal(err)
	}
	record := func(first, count int) string {
		t.Helper()
		file := filepath.Join(t.TempDir(), "cases.jsonl")
		var events strings.Builder
		for i := first; i < first+count; i++ {
			fmt.Fprintf(&events, `{"node_name":"test","time":"2026-01-01T00:00:00Z","process_exec":{"process":{"exec_id":"p-%d","pid":%d,"binary":"/bin/true","docker":"%064x"}}}`+"\n", i, i+10, i)
		}
		if err := os.WriteFile(file, []byte(events.String()), 0600); err != nil {
			t.Fatal(err)
		}
		return file
	}

	release := make(chan struct{})
	started := make(chan struct{}, 2)
	var answered atomic.Int32
	model := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, err := io.Copy(io.Discard, r.Body); err != nil {
			return
		}
		select {
		case started <- struct{}{}:
		default:
		}
		select {
		case <-r.Context().Done():
			return
		case <-release:
		}
		answered.Add(1)
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"id":"test","type":"message","role":"assistant","model":"local","content":[{"type":"text","text":"{\"title\":\"Recorded entry\",\"claims\":[{\"text\":\"Observed\",\"refs\":[1]}],\"reason\":\"Reviewed\"}"}],"stop_reason":"end_turn","usage":{"input_tokens":4,"output_tokens":2}}`)
	}))
	t.Cleanup(model.Close)
	t.Setenv("ANTHROPIC_API_KEY", "synthetic-key")
	t.Setenv("ANTHROPIC_BASE_URL", model.URL)

	const backlog = 132
	waitCount := func(p *proc, want int) {
		t.Helper()
		end := time.Now().Add(15 * time.Second)
		for {
			var status struct{ Waiting int }
			p.getJSON("/api/v1/status", &status)
			if status.Waiting == want {
				return
			}
			if time.Now().After(end) {
				t.Fatalf("status reports %d waiting cases, want %d", status.Waiting, want)
			}
			time.Sleep(20 * time.Millisecond)
		}
	}
	p := start(t, data, "-graphs", graphs, "-replay", record(1, backlog))
	waitCount(p, backlog)
	for range 2 {
		select {
		case <-started:
		case <-time.After(5 * time.Second):
			t.Fatal("draft worker did not reach the model")
		}
	}
	if err := p.stop(5 * time.Second); err != nil {
		t.Fatal(err)
	}
	p = start(t, data, "-graphs", graphs, "-replay", record(backlog+1, 1))
	waitCount(p, backlog+1)
	close(release)
	var overview struct{ Cases []struct{ ID string } }
	p.getJSON("/api/v1/decisions/overview", &overview)
	if len(overview.Cases) != 2 || overview.Cases[0].ID != "0133" || overview.Cases[1].ID == "0133" {
		t.Fatalf("overview cases = %+v", overview.Cases)
	}
	deadline := time.Now().Add(20 * time.Second)
	for {
		var desk struct{ Waiting []struct{ Title string } }
		p.getJSON("/api/v1/decisions", &desk)
		ready := 0
		for _, row := range desk.Waiting {
			if row.Title == "Recorded entry" {
				ready++
			}
		}
		if ready == backlog+1 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("%d drafts ready out of %d", ready, backlog+1)
		}
		time.Sleep(25 * time.Millisecond)
	}
	if got := answered.Load(); got != backlog+1 {
		t.Fatalf("model completed %d drafts, want %d", got, backlog+1)
	}
}
