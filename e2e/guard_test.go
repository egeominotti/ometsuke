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

var tokenMeta = regexp.MustCompile(`<meta name="ometsuke-token" content="([A-Za-z0-9_-]{16,})" />`)

// token returns the mutation token the console's page carries.
func (p *proc) token() string {
	p.t.Helper()
	_, index := p.fetch(http.MethodGet, "/", "")
	m := tokenMeta.FindStringSubmatch(index)
	if m == nil {
		p.t.Fatalf("the console's page carries no token:\n%s", index)
	}
	return m[1]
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
// this run, gets past it, and a new run has a new token.
func TestBinaryGuardsEveryRequestThatChangesSomething(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "data")
	p := start(t, dir)
	token := p.token()
	if again := p.token(); again != token {
		t.Errorf("the token changed within a run: %q, then %q", token, again)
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

	next := start(t, dir)
	if fresh := next.token(); fresh == token {
		t.Error("a new run kept the old token")
	}
	if status, code := next.post("/api/v1/entries", map[string]string{"Origin": next.base, "Content-Type": "application/json", "Ometsuke-Token": token}); status != http.StatusForbidden || code != "forbidden_token" {
		t.Errorf("the old run's token: %d %q, want 403 forbidden_token", status, code)
	}
}
