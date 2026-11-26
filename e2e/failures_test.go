package e2e

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egeominotti/ometsuke/internal/adapter/tetragon/tetragontest"
)

func TestTetragonAbsentAtStart(t *testing.T) {
	localDecisionEnv(t)
	// Keep the socket name short enough for the macOS Unix socket limit.
	dir, err := os.MkdirTemp("", "ometsuke-socket-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	socket := filepath.Join(dir, "agent.sock")
	addr := freeAddr(t)
	p := spawn(t, "-listen", addr, "-data", t.TempDir(), "-tetragon", "unix://"+socket)
	p.base = "http://" + addr
	p.waitReady()
	p.waitAgent("reconnecting")
	a := p.agent()
	if a.Problem == nil || !strings.Contains(*a.Problem, "is Tetragon running?") {
		t.Error("missing actionable socket problem")
	}
	fake, err := tetragontest.Serve(t.Context(), socket, tetragontest.Options{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(fake.Stop)
	p.waitAgent("connected")
}
func TestBadGraphStopsTheStart(t *testing.T) {
	dir := t.TempDir()
	cycle := `graph: cyclic
revision: 1
enter: {when: "true", settle: 1s}
start: entry
steps:
  entry: {kind: read, ask: "Read?", expr: "true", yes: entry, no: end}
  end: {kind: action, ask: "Review?", propose: review}
`
	if err := os.WriteFile(filepath.Join(dir, "cycle.yaml"), []byte(cycle), 0600); err != nil {
		t.Fatal(err)
	}
	p := spawn(t, "-listen", freeAddr(t), "-data", t.TempDir(), "-graphs", dir)
	if exited(t, p) != 1 || !strings.Contains(p.stderr.String(), "cycle.yaml") || !strings.Contains(p.stderr.String(), "entry") {
		t.Error("cyclic graph did not identify its file and step")
	}
}
func TestBadConfigRejectsTCPSource(t *testing.T) {
	p := spawn(t, "-listen", freeAddr(t), "-data", t.TempDir(), "-tetragon", "tcp://127.0.0.1:40000")
	if exited(t, p) != 2 {
		t.Fatal("TCP source was not rejected as a configuration error")
	}
}
func TestJudgeDown(t *testing.T) {
	localDecisionEnv(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(500) }))
	t.Cleanup(srv.Close)
	t.Setenv("TYPESAFE_API_KEY", "local-judge")
	t.Setenv("TYPESAFE_BASE_URL", srv.URL)
	p, _ := startLab(t)
	r := p.waitingDecision()
	var c casePage
	p.getJSON("/api/v1/decisions/"+r.ID, &c)
	if r.Action != "Keep observing" || len(c.Steps) < 2 || c.Steps[1].Note != "The judge did not answer." {
		t.Error("judge outage did not yield a reviewable uncertain case")
	}
}
func TestModelDeclines(t *testing.T) {
	localDecisionEnv(t)
	judgeStub(t, .94)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"id":"local","type":"message","role":"assistant","model":"local","content":[],"stop_reason":"refusal","usage":{"input_tokens":5,"output_tokens":1}}`)
	}))
	t.Cleanup(srv.Close)
	t.Setenv("ANTHROPIC_API_KEY", "local-model")
	t.Setenv("ANTHROPIC_BASE_URL", srv.URL)
	p, _ := startLab(t)
	r := p.waitingDecision()
	path := "/api/v1/decisions/" + r.ID
	var c casePage
	p.getJSON(path, &c)
	if c.ExplanationNote != "The model declined to explain these entries." || len(c.Explanation) != 0 {
		t.Error("case did not show the model refusal")
	}
	if p.casePost(path+"/seal", map[string]string{"verdict": "rejected", "reason": "Read the ledger."}, nil) != 204 {
		t.Error("operator could not seal the declined case")
	}
}
func TestBudgetSpent(t *testing.T) {
	localDecisionEnv(t)
	judge := judgeStub(t, .94)
	model := modelStub(t, localDraft)
	t.Setenv("OMETSUKE_BUDGET_USD", "0")
	p, _ := startLab(t)
	r := p.waitingDecision()
	var c casePage
	p.getJSON("/api/v1/decisions/"+r.ID, &c)
	if len(c.Steps) < 2 || c.Steps[1].Note != "Today's budget is spent." || judge.matches("") || model.matches("") {
		t.Error("a spent budget did not prevent both calls")
	}
	var status struct{ Budget string }
	p.getJSON("/api/v1/status", &status)
	if status.Budget != "0% of today's cap" {
		t.Errorf("budget %q", status.Budget)
	}
}
