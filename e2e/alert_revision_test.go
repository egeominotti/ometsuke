package e2e

import (
	"encoding/json"
	"net/http"
	"testing"
)

func TestAlertSettingsStaleFormCannotEnableReplacedDestination(t *testing.T) {
	localDecisionEnv(t)
	p := replayAlert(t, t.TempDir(), nil, "2026-01-02T12:00:00Z", "/usr/bin/true")
	type settings struct {
		Enabled  bool
		Revision string
		Host     string `json:"destination_host"`
	}
	read := func() settings {
		t.Helper()
		var result struct{ Settings settings }
		p.getJSON(alertsPath, &result)
		return result.Settings
	}
	save := func(body map[string]any) settings {
		t.Helper()
		code, text := putJSON(t, p, alertsPath+"/settings", body, true)
		assertNoCredentialValues(t, text, []string{"private-first", "private-second"})
		var out settings
		if code != http.StatusOK || json.Unmarshal([]byte(text), &out) != nil || out.Revision == "" {
			t.Fatalf("save returned %d without valid settings", code)
		}
		return out
	}
	initial := read()
	if initial.Revision == "" {
		t.Fatal("settings read omitted the revision")
	}
	first := save(map[string]any{"enabled": false, "webhook_url": "https://example.test/private-first", "expected_revision": initial.Revision})
	second := save(map[string]any{"enabled": false, "webhook_url": "https://example.test/private-second", "expected_revision": first.Revision})
	if first.Revision == second.Revision || first.Host != second.Host || second.Enabled {
		t.Fatal("a changed private path on the same host must replace the revision")
	}
	code, body := putJSON(t, p, alertsPath+"/settings", map[string]any{"enabled": true, "expected_revision": first.Revision}, true)
	var problem struct{ Code string }
	if code != http.StatusConflict || json.Unmarshal([]byte(body), &problem) != nil || problem.Code != "conflict" {
		t.Fatalf("stale enable returned %d, code %q", code, problem.Code)
	}
	if got := read(); got != second {
		t.Fatal("stale form modified current settings")
	}
	if unchanged := save(map[string]any{"enabled": false, "expected_revision": second.Revision}); unchanged != second {
		t.Fatal("no-op settings save changed revision")
	}
}
