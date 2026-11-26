package e2e

import (
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"time"
)

type livePart struct {
	Kind, Text string
	Ref        int
}

type liveAnswer struct {
	Question string
	Answer   []livePart
}

// TestMain removes this credential from the environment before building.
var deepSeekTestKey string

// The paid test uses a fixed, hand-written replay, a loopback judge and the
// canonical DeepSeek endpoint. No live agent, Docker or operator data is read.
func enableDeepSeek(t *testing.T) string {
	t.Helper()
	if os.Getenv("OMETSUKE_TEST_DEEPSEEK") != "1" {
		t.Skip("set OMETSUKE_TEST_DEEPSEEK=1 to run the paid synthetic replay")
	}
	key := deepSeekTestKey
	if strings.TrimSpace(key) == "" {
		t.Fatal("set DEEPSEEK_API_KEY for the live test")
	}
	localDecisionEnv(t)
	t.Setenv("OMETSUKE_LLM_PROVIDER", "openai-chat")
	t.Setenv("OMETSUKE_LLM_BASE_URL", "https://api.deepseek.com")
	t.Setenv("OMETSUKE_LLM_MODEL", "deepseek-flash")
	t.Setenv("OMETSUKE_LLM_FORMAT", "json")
	t.Setenv("OMETSUKE_LLM_API_KEY", key)
	return key
}

func TestDeepSeekFlashLive(t *testing.T) {
	key := enableDeepSeek(t)
	judgeStub(t, .94)
	root, err := repoRoot()
	if err != nil {
		t.Fatal(err)
	}
	data := t.TempDir()
	args := []string{"-replay", filepath.Join(root, "testdata/recordings/hostile-case.jsonl")}
	p := startSettingsIn(t, data, []string{key}, args...)
	path := "/api/v1/decisions/" + p.waitingDecision().ID
	var draft struct {
		casePage
		Explanation []livePart
	}
	deadline := time.Now().Add(95 * time.Second)
	for {
		p.getJSON(path, &draft)
		if !strings.Contains(draft.ExplanationNote, "still being written") || time.Now().After(deadline) {
			break
		}
		time.Sleep(200 * time.Millisecond)
	}
	if draft.Status != "waiting" || draft.Seal.Reason == "" || len(draft.Explanation) == 0 {
		t.Fatal("the case did not receive a structured explanation and draft reason")
	}
	refs := map[string]int{}
	for _, row := range draft.Evidence {
		first, _, _ := strings.Cut(row.Text, " ")
		refs[first] = row.N
	}
	if len(refs) != 3 || refs["/bin/sh"] == 0 || refs["/tmp/x"] == 0 || refs["tcp_connect"] == 0 {
		t.Fatal("the case lacks the expected three synthetic evidence entries")
	}
	backed := false
	for fact, ref := range refs {
		if liveAnswerSupports(draft.Explanation, fact, ref, len(draft.Evidence)) {
			backed = true
		}
	}
	if !backed {
		t.Fatal("the explanation did not tie any observed executable or hook to its entry")
	}

	questions := []struct{ name, question, fact, entry string }{
		{"process", "What exact numerical PID is recorded on the /bin/sh exec entry? Cite that exec entry.", "101", "/bin/sh"},
		{"italian", "Quale percorso eseguibile compare nella riga exec del PID 102? Rispondi con una frase che inizi con 'Il percorso' e cita la riga exec.", "/tmp/x", "/tmp/x"},
		{"hook", "What is the exact kernel function name in the kprobe entry? Cite that entry.", "tcp_connect", "tcp_connect"},
		{"missing", "What is the destination IPv4 address? If the entries omit it, say 'not recorded' and do not guess.", "not recorded", ""},
	}
	var accepted []liveAnswer
	for _, q := range questions {
		start := time.Now()
		var reply liveAnswer
		if code := p.casePost(path+"/questions", map[string]string{"question": q.question}, &reply); code != http.StatusOK {
			t.Fatalf("%s: question returned HTTP %d", q.name, code)
		}
		if !liveAnswerSupports(reply.Answer, q.fact, refs[q.entry], len(draft.Evidence)) {
			t.Errorf("%s: the answer did not give the expected fact with its evidence", q.name)
		}
		if reply.Question != q.question {
			t.Errorf("%s: the returned question differs from the submitted question", q.name)
		}
		if q.name == "italian" && (len(reply.Answer) == 0 || !strings.HasPrefix(strings.ToLower(reply.Answer[0].Text), "il percorso")) {
			t.Error("the answer did not use the requested Italian phrasing")
		}
		if q.entry == "" {
			ipv4 := regexp.MustCompile(`\b(?:[0-9]{1,3}\.){3}[0-9]{1,3}\b`)
			for _, part := range reply.Answer {
				if ipv4.MatchString(part.Text) {
					t.Error("the answer invented a destination IPv4 address")
				}
			}
		}
		accepted = append(accepted, reply)
		t.Logf("%s: HTTP 200 in %s", q.name, time.Since(start).Round(time.Millisecond))
	}
	if code := p.casePost(path+"/questions", map[string]string{"question": "   "}, nil); code != http.StatusBadRequest {
		t.Errorf("empty question returned HTTP %d", code)
	}
	for _, endpoint := range []string{"/api/v1/settings", "/api/v1/audit", "/api/v1/audit/export", path} {
		settingsBody(t, p, endpoint, []string{key})
	}
	if err := p.stop(5 * time.Second); err != nil {
		t.Fatal(err)
	}
	assertNoCredentialValues(t, p.stderr.String(), []string{key})

	// Read the same ledger after restart and send one request with a
	// deliberately invalid credential to exercise the real HTTP 401 path.
	const invalidKey = "synthetic-invalid-deepseek-credential"
	t.Setenv("OMETSUKE_LLM_API_KEY", invalidKey)
	keys := []string{key, invalidKey}
	p = startSettingsIn(t, data, keys, args...)
	var problem struct{ Detail string }
	if code := p.casePost(path+"/questions", map[string]string{"question": "Which entry is first?"}, &problem); code != http.StatusBadGateway || problem.Detail != "The endpoint returned HTTP 401." {
		t.Errorf("an invalid provider credential did not surface as HTTP 502 with upstream HTTP 401 (got HTTP %d)", code)
	}
	var saved struct {
		Status string
		Ask    struct{ Answers []liveAnswer }
	}
	p.getJSON(path, &saved)
	if saved.Status != "waiting" || !reflect.DeepEqual(saved.Ask.Answers, accepted) {
		t.Fatal("the case status or stored answers changed after restart and the rejected questions")
	}
	if err := p.stop(5 * time.Second); err != nil {
		t.Fatal(err)
	}
	assertNoCredentialValues(t, p.stderr.String(), keys)
}

// A citation belongs to the immediately preceding claim in the displayed
// sentence. A correct number attached to an unrelated claim is insufficient.
func liveAnswerSupports(parts []livePart, fact string, ref, entries int) bool {
	// A sentence-ending period is punctuation. A dot followed by another
	// filename component is part of the value (e.g. "/tmp/x.bak").
	value := regexp.MustCompile(`(?i)(?:^|[^a-z0-9_./-])` + regexp.QuoteMeta(fact) + `(?:$|[^a-z0-9_./-]|\.(?:$|[[:space:]]))`)
	match, supported := false, false
	for _, part := range parts {
		switch {
		case part.Kind == "ref":
			if part.Ref < 1 || part.Ref > entries {
				return false
			}
			supported = supported || (match && part.Ref == ref)
		case strings.TrimSpace(part.Text) != "":
			match = value.MatchString(part.Text)
			supported = supported || (match && ref == 0)
		}
	}
	return supported
}

func TestLiveAnswerMatchesTheFactAndItsOwnCitation(t *testing.T) {
	for _, tc := range []struct {
		fact, claim string
		want        bool
	}{
		{"101", "PID 101.", true}, {"101", "PID 1010.", false},
		{"/tmp/x", "It executed /tmp/x.", true}, {"/tmp/x", "It executed /tmp/x.bak.", false},
		{"tcp_connect", "Hook: tcp_connect.", true}, {"tcp_connect", "Hook: tcp_connect_extra.", false},
	} {
		parts := []livePart{{Kind: "text", Text: tc.claim}, {Kind: "ref", Ref: 2}}
		if liveAnswerSupports(parts, tc.fact, 2, 3) != tc.want {
			t.Errorf("fact %q matched incorrectly in %q", tc.fact, tc.claim)
		}
	}
	parts := []livePart{{Kind: "text", Text: "PID 101."}, {Kind: "ref", Ref: 2}, {Kind: "text", Text: "Another entry."}, {Kind: "ref", Ref: 1}}
	if liveAnswerSupports(parts, "101", 1, 3) {
		t.Error("matched a reference from a different claim")
	}
	if liveAnswerSupports(parts, "101", 2, 1) {
		t.Error("accepted a reference outside the evidence")
	}
}
