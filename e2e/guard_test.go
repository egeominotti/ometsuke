package e2e

import (
	"encoding/json"
	"io"
	"maps"
	"net/http"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

var consoleLink = regexp.MustCompile(`Open the console: (http://[^/\s]+)/#k=([A-Za-z0-9_-]{16,})\n`)

// token returns the mutation token of the one-time link the process
// printed to standard error, and checks that it printed exactly one link
// for its own address.
func (p *proc) token() string {
	p.t.Helper()
	deadline := time.NewTimer(5 * time.Second)
	defer deadline.Stop()
	for {
		stderr, changed := p.stderr.snapshot()
		links := consoleLink.FindAllStringSubmatch(stderr, -1)
		if len(links) > 0 {
			if len(links) != 1 || links[0][1] != p.base {
				p.t.Fatalf("expected one console link for %s; received %d", p.base, len(links))
			}
			return links[0][2]
		}
		select {
		case <-changed:
		case <-deadline.C:
			p.t.Fatalf("the console link for %s did not reach stderr within 5 seconds", p.base)
		}
	}
}

// The child's stderr pipe may reach the parent after the first successful HTTP response.
func TestConsoleLinkWaitsForStderr(t *testing.T) {
	p := &proc{t: t, base: "http://127.0.0.1:12345", stderr: new(syncBuffer), exited: make(chan struct{})}
	go func() {
		time.Sleep(20 * time.Millisecond)
		_, _ = p.stderr.Write([]byte("Open the console: " + p.base + "/#k=abcdefghijklmnop\n"))
	}()
	if got := p.token(); got != "abcdefghijklmnop" {
		t.Fatal("wrong token")
	}
}

// post sends a POST of {} to path with the given headers and returns the
// status and the problem's code, if any.
func (p *proc) post(path string, header map[string]string) (int, string) {
	p.t.Helper()
	req, err := http.NewRequest(http.MethodPost, p.base+path, strings.NewReader("{}"))
	if err != nil {
		p.t.Fatal(err)
	}
	for k, v := range header {
		req.Header.Set(k, v)
	}
	resp, err := client.Do(req)
	if err != nil {
		p.t.Fatalf("POST %s: %v", path, err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	var problem struct{ Code string }
	_ = json.Unmarshal(body, &problem)
	if strings.Contains(string(body), header["Ometsuke-Token"]) && header["Ometsuke-Token"] != "" {
		p.t.Errorf("POST %s repeats the token: %s", path, body)
	}
	return resp.StatusCode, problem.Code
}

// TestBinaryGuardsEveryRequestThatChangesSomething drives the guard from
// outside: only a request from the console's own origin, with the token of
// the link this run printed, gets past it; the token is printed once and is
// in no page, answer or log line; a new run has a new token.
func TestBinaryGuardsEveryRequestThatChangesSomething(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "data")
	p := start(t, dir)
	token := p.token()
	for _, path := range []string{"/", "/index.html", "/events", "/api/v1/entries"} {
		if _, body := p.fetch(http.MethodGet, path, ""); strings.Contains(body, token) {
			t.Errorf("GET %s carries the token", path)
		}
	}
	own := map[string]string{"Origin": p.base, "Content-Type": "application/json", "Ometsuke-Token": token}
	with := func(k, v string) map[string]string {
		h := maps.Clone(own)
		if v == "" {
			delete(h, k)
		} else {
			h[k] = v
		}
		return h
	}
	for _, tc := range []struct {
		what   string
		header map[string]string
		status int
		code   string
	}{
		// Past the guard, the router answers: no operation changes anything yet.
		{"the console's own request", own, http.StatusMethodNotAllowed, ""},
		{"no Origin (curl, an agent's shell)", with("Origin", ""), http.StatusForbidden, "forbidden_origin"},
		{"another site", with("Origin", "https://evil.example"), http.StatusForbidden, "forbidden_origin"},
		{"no token", with("Ometsuke-Token", ""), http.StatusForbidden, "forbidden_token"},
		{"a wrong token", with("Ometsuke-Token", strings.Repeat("A", len(token))), http.StatusForbidden, "forbidden_token"},
		{"a form", with("Content-Type", "application/x-www-form-urlencoded"), http.StatusUnsupportedMediaType, "not_json"},
	} {
		if status, code := p.post("/api/v1/entries", tc.header); status != tc.status || code != tc.code {
			t.Errorf("%s: %d %q, want %d %q", tc.what, status, code, tc.status, tc.code)
		}
	}
	if err := p.stop(5 * time.Second); err != nil {
		t.Fatalf("stop: %v", err)
	}
	stderr := p.stderr.String()
	if n := strings.Count(stderr, token); n != 1 {
		t.Errorf("the token is %d times on standard error, want once, in the link:\n%s", n, stderr)
	}
	if !strings.Contains(stderr, `msg="console link printed" to="standard error"`) {
		t.Errorf("no log line says where the link went:\n%s", stderr)
	}

	next := start(t, dir)
	if fresh := next.token(); fresh == token {
		t.Error("a new run kept the old token")
	}
	if status, code := next.post("/api/v1/entries", map[string]string{"Origin": next.base, "Content-Type": "application/json", "Ometsuke-Token": token}); status != http.StatusForbidden || code != "forbidden_token" {
		t.Errorf("the old run's token: %d %q, want 403 forbidden_token", status, code)
	}
}
