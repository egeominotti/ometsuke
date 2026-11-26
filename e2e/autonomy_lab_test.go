//go:build linux

package e2e

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

type labAutonomousTarget struct {
	Target, State, Model, Detail string
	Monitor                      string `json:"monitor_policy"`
	Enforce                      string `json:"enforcement_policy"`
	Blocked                      int64
}
type labAutonomyState struct {
	Revision, State, Scope string
	Observer               string `json:"observer_policy"`
	Targets                []labAutonomousTarget
}

// This opt-in live test is restricted to the two private clients in scope.
// The model receives the controller's four fixed facts; only the local test
// service is contacted by the clients. One arm must serve both executables.
func TestLabDeepSeekAutonomousSocketProtection(t *testing.T) {
	socket := autonomyLabSocket(t)
	key := enableDeepSeek(t)
	exerciseLabAutonomy(t, socket, "deepseek-flash", []string{key}, false)
}

func TestLabAutonomyReviewsTwoClientsOnOneDelegation(t *testing.T) {
	socket := autonomyLabSocket(t)
	localDecisionEnv(t)
	const model = "fixture-classifier"
	reply, _ := json.Marshal(`{"claims":[{"text":"MATCH","refs":[1,2,3,4]}]}`)
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || !strings.HasSuffix(r.URL.Path, "/chat/completions") {
			t.Error("unexpected model request")
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, protocolFixtures["openai-chat"], reply)
	}))
	t.Cleanup(provider.Close)
	t.Setenv("OMETSUKE_LLM_PROVIDER", "openai-chat")
	t.Setenv("OMETSUKE_LLM_BASE_URL", provider.URL)
	t.Setenv("OMETSUKE_LLM_MODEL", model)
	t.Setenv("OMETSUKE_LLM_FORMAT", "json")
	exerciseLabAutonomy(t, socket, model, nil, true)
}

func autonomyLabSocket(t *testing.T) string {
	t.Helper()
	socket := os.Getenv("OMETSUKE_LAB_TETRAGON")
	if socket == "" || os.Getenv("OMETSUKE_LAB_TEST_PROTECTION") != "1" {
		t.Skip("requires an opted-in live guest and a private loopback server")
	}
	return socket
}

func exerciseLabAutonomy(t *testing.T, socket, model string, credentials []string, expectBoth bool) {
	t.Helper()
	scope, err := os.MkdirTemp("/var/tmp", "ometsuke-auto-e2e-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.RemoveAll(scope); err != nil {
			t.Error(err)
		}
	})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) }))
	t.Cleanup(server.Close)
	u, err := url.Parse(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	clients := []string{filepath.Join(scope, "client-a"), filepath.Join(scope, "client-b")}
	for _, path := range clients {
		labCommand(t, "cp", "/usr/bin/python3", path)
	}
	connect := func(path string) {
		t.Helper()
		labCommand(t, path, "-c", "import sys,urllib.request; assert urllib.request.build_opener(urllib.request.ProxyHandler({})).open(sys.argv[1],timeout=3).status==204", server.URL)
	}
	denied := func(path string) {
		t.Helper()
		labCommand(t, path, "-c", "import errno,socket,sys; s=socket.socket(); assert s.connect_ex(('127.0.0.1',int(sys.argv[1])))==errno.EPERM", u.Port())
	}
	filter := fmt.Sprintf("(process_exec != null && process_exec.process.binary.startsWith(%q)) || (process_kprobe != null && process_kprobe.process.binary.startsWith(%q))", scope+"/", scope+"/")
	p := startSettings(t, credentials, "-tetragon", socket, "-tetragon-filter", filter, "-docker", "off", "-operator", "Autonomy lab")
	p.waitAgent("connected")
	const endpoint = "/api/v1/autonomy"
	read := func() labAutonomyState { var v labAutonomyState; p.getJSON(endpoint, &v); return v }
	put := func(v labAutonomyState, action, reason string) (int, string) {
		return putJSON(t, p, endpoint, map[string]any{"revision": v.Revision, "action": action, "scope": scope, "confirm_scope": scope, "reason": reason}, true)
	}
	before := read()
	if before.State != "off" {
		t.Fatal("new ledger did not start with autonomy off")
	}
	owned := map[string]bool{}
	t.Cleanup(func() {
		v := read()
		if v.Scope == scope && v.State != "off" {
			code, _ := put(v, "disarm", "Clean up the private lab delegation.")
			if code != 200 {
				t.Errorf("cleanup HTTP %d", code)
			}
		}
		for _, policy := range labPolicies(t) {
			if owned[policy.Name] {
				t.Errorf("owned policy remained after the test: %s", policy.Name)
			}
		}
	})
	if code, msg := put(before, "arm", "Programs in this private test directory must not initiate socket connections."); code != 200 {
		t.Fatalf("arm HTTP %d: %s", code, msg)
	}
	labWait(t, "the scoped observer", 15*time.Second, func() bool {
		v := read()
		if v.Observer != "" {
			owned[v.Observer] = true
		}
		return v.Observer != "" && slices.ContainsFunc(labPolicies(t), func(r labPolicy) bool { return r.Name == v.Observer && r.State == "TP_STATE_ENABLED" })
	})
	enforced := map[string]bool{}
	reviewed := 0
	approve := os.Getenv("OMETSUKE_LAB_ALLOW_ENFORCE") == "private-reviewed-clients"
	for _, path := range clients {
		connect(path)
		var target labAutonomousTarget
		find := func() bool {
			v := read()
			for _, r := range v.Targets {
				if r.Target == path {
					target = r
					if r.Monitor != "" {
						owned[r.Monitor] = true
					}
					if r.Enforce != "" {
						owned[r.Enforce] = true
					}
					return true
				}
			}
			return false
		}
		labWait(t, "a verified exact monitor for the new executable", 20*time.Second, func() bool {
			return find() && target.Monitor != "" && slices.ContainsFunc(labPolicies(t), func(r labPolicy) bool {
				return r.Name == target.Monitor && r.Mode == "TP_MODE_MONITOR" && r.State == "TP_STATE_ENABLED"
			})
		})
		connect(path)
		labWait(t, "the assessment outcome", 110*time.Second, func() bool {
			return find() && (target.State == "review" || target.State == "paused" || target.State == "enforcing")
		})
		if target.Enforce != "" || target.Blocked != 0 || target.State == "enforcing" {
			t.Fatal("enforcement preceded an exact operator seal")
		}
		if target.State == "review" {
			if target.Model != model {
				t.Fatal("proposal is missing the configured assessment model")
			}
			reviewed++
			connect(path)
			if approve {
				v := read()
				form := map[string]any{"revision": v.Revision, "action": "approve", "scope": scope, "confirm_scope": scope,
					"target": path, "confirm_target": path, "reason": "Approve the verified socket response for this disposable client."}
				if code, msg := putJSON(t, p, endpoint, form, true); code != 200 {
					t.Fatalf("exact operator approval HTTP %d: %s", code, msg)
				}
				labWait(t, "the sealed exact kernel response", 12*time.Second, func() bool { return find() && target.State == "enforcing" && target.Enforce != "" })
				denied(path)
				labWait(t, "an observed kernel denial", 12*time.Second, func() bool { return find() && target.Blocked > 0 })
				enforced[path] = true
			}
		} else {
			known := strings.Contains(target.Detail, "evidence insufficient") || strings.Contains(target.Detail, "citations were invalid") || strings.Contains(target.Detail, "provider declined")
			if expectBoth || !known || target.Enforce != "" || target.Blocked != 0 {
				t.Fatalf("unexpected held target: %s", target.Detail)
			}
			connect(path)
			t.Logf("Response held in monitor mode: %s", target.Detail)
		}
		connect("/usr/bin/python3")
	}
	active := read()
	if len(active.Targets) != 2 || (expectBoth && reviewed != len(clients)) {
		t.Fatal("one delegation did not assess both clients")
	}
	for _, path := range clients {
		if enforced[path] {
			denied(path)
		} else {
			connect(path)
		}
	}
	if code, msg := put(active, "disarm", "End the test delegation and release only its owned policies."); code != 200 {
		t.Fatalf("disarm HTTP %d: %s", code, msg)
	}
	labWait(t, "confirmed disarm", 20*time.Second, func() bool { return read().State == "off" })
	for _, path := range clients {
		connect(path)
	}
	var usage struct {
		Recent []struct {
			Model, Operation, Outcome string
			Tokens                    int64 `json:"input_tokens"`
		}
	}
	p.getJSON("/api/v1/model-usage", &usage)
	calls := 0
	for _, a := range usage.Recent {
		if a.Model == model && a.Operation == "autonomous_assessment" && a.Tokens > 0 && strings.TrimSpace(a.Outcome) != "" {
			calls++
		}
	}
	if calls < 2 {
		t.Fatalf("only %d provider assessments with input usage were visible", calls)
	}
	t.Logf("Model %s: %d assessments, %d exact proposals presented for operator review, %d operator-approved clients with verified EPERM; outside control and both released clients returned HTTP 204.", model, calls, reviewed, len(enforced))
}
