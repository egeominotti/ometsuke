package e2e

import (
	"encoding/json"
	"net/http"
	"testing"
)

func TestRecordedEgressCannotAttachToHost(t *testing.T) {
	localDecisionEnv(t)
	p := replayAlert(t, t.TempDir(), nil, "2026-01-02T12:00:00Z", "/usr/bin/true")
	var view struct {
		ReadOnly   bool   `json:"read_only"`
		DataSource string `json:"data_source"`
		Targets    json.RawMessage
	}
	p.getJSON("/api/v1/egress", &view)
	if view.DataSource != "replay" || !view.ReadOnly || string(view.Targets) != "[]" {
		t.Fatalf("a fresh replay must expose only recorded workloads: %+v", view)
	}
	change := map[string]any{"action": "observe", "key": "systemd:recorded.service", "generation": "recorded", "revision": "initial", "operation_id": "test-recorded-observation", "reason": "Inspect recorded evidence"}
	if status, _ := putJSON(t, p, "/api/v1/egress", change, false); status != http.StatusForbidden {
		t.Fatalf("unguarded change returned HTTP %d", status)
	}
	if status, _ := putJSON(t, p, "/api/v1/egress", change, true); status != http.StatusServiceUnavailable {
		t.Fatalf("replay accepted or misreported a host mutation: HTTP %d", status)
	}
}
