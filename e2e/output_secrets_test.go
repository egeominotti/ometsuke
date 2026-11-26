package e2e

import (
	"net/http"
	"slices"
	"strings"
	"testing"
)

// assertNoServiceKeys scans the actual console responses, including the
// privileged operator's local audit export, without printing their bodies.
func assertNoServiceKeys(t *testing.T, p *proc, casePath string) {
	t.Helper()
	keys := []string{"local-judge", "local-model", "local-liquid-unused"}
	paths := []string{"/", "/api/v1/status", "/api/v1/agent", "/api/v1/health", "/api/v1/health/overview", "/api/v1/audit", "/api/v1/audit/export", "/api/v1/entries", "/api/v1/containers", "/api/v1/density", "/api/v1/decisions", "/api/v1/decisions/overview", casePath, "/api/v1/graphs", "/api/v1/settings", "/api/v1/policies", "/api/v1/policies/overview"}
	var page struct{ Entries []wireEntry }
	p.getJSON("/api/v1/entries?limit=1", &page)
	if len(page.Entries) > 0 {
		id := page.Entries[0].ID
		base := "/api/v1/entries/" + id
		paths = append(paths, base, base+"/insight")
	}
	check := func(where, text string) {
		if slices.ContainsFunc(keys, func(k string) bool { return strings.Contains(text, k) }) {
			t.Errorf("%s exposed a configured key", where)
		}
	}
	for _, path := range paths {
		_, body := p.fetch(http.MethodGet, path, "")
		check(path, body)
	}
	check("process log", p.stderr.String())
}
func TestNoKeyInAnyOutput(t *testing.T) {
	localDecisionEnv(t)
	judgeStub(t, .94)
	modelStub(t, localDraft)
	t.Setenv("LIQUID_API_KEY", "local-liquid-unused")
	t.Setenv("LIQUID_BASE_URL", "http://127.0.0.1:1")
	p, _ := startLab(t)
	r := p.waitingDecision()
	assertNoServiceKeys(t, p, "/api/v1/decisions/"+r.ID)
}
