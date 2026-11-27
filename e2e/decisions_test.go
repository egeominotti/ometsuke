package e2e

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"
)

const localDraft = `{"title":"A recorded process connected","claims":[{"text":"First entry.","refs":[1]},{"text":"Second entry.","refs":[2]},{"text":"Third entry.","refs":[3]}],"reason":"Checked the recorded entries."}`

type waitingDecision struct {
	ID, Action string
	Confidence float64
}
type casePage struct {
	ID, Status, Title string
	Steps             []struct {
		Kind, Answer, Target, Note string
		Probability, Low, High     *float64
	}
	Evidence []struct {
		N    int
		Text string
	}
	Explanation []struct {
		Kind string
		Ref  int
	}
	ExplanationNote string `json:"explanation_note"`
	Seal            struct {
		Reason string `json:"reason_draft"`
	}
	Backing struct{ Text, Tone string }
}

func (p *proc) waitingDecision() waitingDecision {
	p.t.Helper()
	end := time.Now().Add(10 * time.Second)
	for time.Now().Before(end) {
		var v struct{ Waiting []waitingDecision }
		p.getJSON("/api/v1/decisions", &v)
		if len(v.Waiting) == 1 {
			return v.Waiting[0]
		}
		time.Sleep(20 * time.Millisecond)
	}
	p.t.Fatal("the replay did not produce one waiting case in ten seconds")
	return waitingDecision{}
}
func (p *proc) casePost(path string, body any, out any) int {
	p.t.Helper()
	raw, err := json.Marshal(body)
	if err != nil {
		p.t.Fatal(err)
	}
	req, err := http.NewRequest(http.MethodPost, p.base+path, bytes.NewReader(raw))
	if err != nil {
		p.t.Fatal(err)
	}
	req.Header.Set("Origin", p.base)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Ometsuke-Token", p.token())
	resp, err := client.Do(req)
	if err != nil {
		p.t.Fatal(err)
	}
	defer resp.Body.Close()
	if out != nil {
		if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
			p.t.Fatal(err)
		}
	}
	return resp.StatusCode
}
func TestCaseFromTheLabRecording(t *testing.T) {
	localDecisionEnv(t)
	judge := judgeStub(t, .94)
	model := modelStub(t, localDraft)
	p, entries := startLab(t)
	row := p.waitingDecision()
	if row.ID != "0001" || row.Action != "Isolate lab-scenario" || row.Confidence != .94 {
		t.Fatalf("case %q action %q confidence %v", row.ID, row.Action, row.Confidence)
	}
	var status struct{ Waiting *int }
	p.getJSON("/api/v1/status", &status)
	if status.Waiting == nil || *status.Waiting != 1 {
		t.Fatal("status did not count the waiting case")
	}
	var v casePage
	path := "/api/v1/decisions/" + row.ID
	p.getJSON(path, &v)
	if len(v.Steps) != 5 || v.Steps[3].Kind != "Checked by code" || v.Steps[4].Target == "" {
		t.Fatalf("route lost its check or action (%d steps)", len(v.Steps))
	}
	j := v.Steps[1]
	if j.Probability == nil || *j.Probability != .94 || j.Low == nil || *j.Low != .15 || j.High == nil || *j.High != .85 {
		t.Fatal("missing judged probability or pinned thresholds")
	}
	if len(v.Evidence) < 3 || v.Backing.Text != "3 of 3 claims are backed by an entry" || v.Seal.Reason != "Checked the recorded entries." {
		t.Errorf("incomplete explanation, %d evidence rows, backing %q", len(v.Evidence), v.Backing.Text)
	}
	for i, e := range v.Evidence {
		if e.N != i+1 {
			t.Error("broken evidence numbering")
			break
		}
	}
	var refs []int
	for _, part := range v.Explanation {
		if part.Kind == "ref" {
			refs = append(refs, part.Ref)
		}
	}
	if len(refs) != 3 || refs[0] != 1 || refs[1] != 2 || refs[2] != 3 {
		t.Errorf("references %v", refs)
	}
	if !judge.matches("kworkerd") || judge.matches("<") || !model.matches("kworkerd") {
		t.Error("local stubs did not receive the screened ledger document")
	}
	var answer struct {
		Answer []struct {
			Kind string
			Ref  int
		}
	}
	if p.casePost(path+"/questions", map[string]string{"question": "Which entry?"}, &answer) != 200 || len(answer.Answer) == 0 || answer.Answer[len(answer.Answer)-1].Ref != 1 {
		t.Error("missing referenced answer")
	}
	e := find(t, entries, "exec", "/tmp/.x/kworkerd")
	var insight struct {
		CaseTo string `json:"case_to"`
	}
	p.getJSON("/api/v1/entries/"+e.ID+"/insight", &insight)
	if insight.CaseTo != "/decisions/0001" {
		t.Error("entry missing case link")
	}
	seal := map[string]string{"verdict": "approved", "reason": v.Seal.Reason}
	if p.casePost(path+"/seal", seal, nil) != 204 {
		t.Fatal("could not seal")
	}
	p.getJSON(path, &v)
	if v.Status != "sealed" {
		t.Errorf("status %q", v.Status)
	}
	var processInsight struct {
		CaseTo string `json:"case_to"`
	}
	p.getJSON("/api/v1/insights/process?exec_id="+url.QueryEscape(e.Process.ExecID), &processInsight)
	if processInsight.CaseTo != "/decisions/0001" {
		t.Errorf("process of cited evidence links to %q after sealing", processInsight.CaseTo)
	}
	if p.casePost(path+"/seal", seal, nil) != 409 {
		t.Error("duplicate seal did not conflict")
	}
	p.getJSON("/api/v1/status", &status)
	if status.Waiting == nil || *status.Waiting != 0 {
		t.Error("waiting count did not clear")
	}
	var log struct{ Rows []wireAuditRow }
	p.getJSON("/api/v1/audit", &log)
	if len(log.Rows) < 2 || log.Rows[0].What != "Approved: Isolate lab-scenario" || log.Rows[0].By != "Test operator, accepting Ometsuke's draft" || log.Rows[1].What != "Opened case 0001" {
		t.Error("audit omitted the case or its operator's draft provenance")
	}
}
func TestWithoutAJudge(t *testing.T) {
	localDecisionEnv(t)
	p, _ := startLab(t)
	r := p.waitingDecision()
	if r.Action != "Keep observing" {
		t.Fatalf("proposal %q", r.Action)
	}
	var v casePage
	p.getJSON("/api/v1/decisions/"+r.ID, &v)
	if len(v.Steps) < 2 || v.Steps[1].Answer != "Not judged" || !strings.Contains(v.Steps[1].Note, "jev") || !strings.Contains(v.Steps[1].Note, "Settings") {
		t.Error("case route omitted the unavailable judge or where the operator can configure it")
	}
}
func TestWithoutAModel(t *testing.T) {
	localDecisionEnv(t)
	judgeStub(t, .94)
	p, _ := startLab(t)
	r := p.waitingDecision()
	path := "/api/v1/decisions/" + r.ID
	var v casePage
	p.getJSON(path, &v)
	if len(v.Explanation) != 0 || !strings.Contains(v.ExplanationNote, "Configure a language model in Settings") {
		t.Error("case omitted instructions for enabling explanations in Settings")
	}
	var problem struct{ Code string }
	if p.casePost(path+"/questions", map[string]string{"question": "Which entry?"}, &problem) != 503 || problem.Code != "not_configured" {
		t.Errorf("unconfigured question: %q", problem.Code)
	}
	if p.casePost(path+"/seal", map[string]string{"verdict": "rejected", "reason": "Operator examined the entries."}, nil) != 204 {
		t.Fatal("manual seal failed")
	}
	var log struct{ Rows []wireAuditRow }
	p.getJSON("/api/v1/audit", &log)
	if len(log.Rows) == 0 || log.Rows[0].ReasonSource != "written" {
		t.Error("manual reason missing from audit")
	}
}
func TestModelCitesWhatItWasNotGiven(t *testing.T) {
	localDecisionEnv(t)
	judgeStub(t, .94)
	modelStub(t, strings.Replace(localDraft, "[2]", "[99]", 1))
	p, _ := startLab(t)
	r := p.waitingDecision()
	var v casePage
	deadline := time.Now().Add(10 * time.Second)
	for {
		p.getJSON("/api/v1/decisions/"+r.ID, &v)
		if v.ExplanationNote == "The model did not return a usable explanation." {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("case did not report the rejected explanation: %q", v.ExplanationNote)
		}
		time.Sleep(20 * time.Millisecond)
	}
	if len(v.Explanation) != 0 || v.Seal.Reason != "" {
		t.Error("the rejected explanation contributed claims or a seal reason")
	}
	// Wait for the child's stderr pipe to drain before counting all warnings.
	if err := p.stop(5 * time.Second); err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(p.stderr.String(), "no usable case explanation"); n != 1 {
		t.Errorf("logged %d rejected explanations, want one", n)
	}
}
func TestGraphs(t *testing.T) {
	localDecisionEnv(t)
	judge := judgeStub(t, .94)
	p, entries := startLab(t)
	p.waitingDecision()
	var v struct {
		Graphs []struct {
			Name, To string
			Selected bool
		}
		Steps    []struct{ Kind, Onward string }
		Question struct{ Judge string }
		Answers  struct {
			Label string `json:"bar_label"`
		}
	}
	p.getJSON("/api/v1/graphs?graph=exec-in-container", &v)
	if len(v.Graphs) != 1 || !v.Graphs[0].Selected || len(v.Steps) != 5 || v.Question.Judge != "jev 1.14.0" || !strings.Contains(v.Answers.Label, "1 yes") {
		t.Fatalf("tabs %d steps %d judge %q answers %q", len(v.Graphs), len(v.Steps), v.Question.Judge, v.Answers.Label)
	}
	var replay struct {
		Graph                                                                  string
		Revision, Sampled, Skipped, Closed, Review, Isolate, Kill, Unavailable int
	}
	before := judge.count()
	for range 2 {
		p.getJSON("/api/v1/graphs/exec-in-container/replay", &replay)
		if replay.Graph != "exec-in-container" || replay.Revision != 1 || replay.Sampled != len(entries) || replay.Isolate != 1 || replay.Skipped+replay.Closed+replay.Isolate != len(entries) || judge.count() != before {
			t.Fatalf("local replay %+v, judge calls before %d, after %d", replay, before, judge.count())
		}
	}
	for i, s := range v.Steps[:4] {
		if s.Onward != "yes" {
			t.Errorf("step %d onward %q", i, s.Onward)
		}
	}
}
