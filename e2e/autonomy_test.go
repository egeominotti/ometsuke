package e2e

import (
	"net/http"
	"testing"

	"github.com/egeominotti/ometsuke/internal/adapter/shared/apitypes"
)

func TestAutonomyRequiresOperatorAndLiveAgent(t *testing.T) {
	localDecisionEnv(t)
	p := startSettings(t, nil, "-replay", "../testdata/recordings/lab-docker-exec.jsonl", "-operator", "Replay operator")
	const endpoint = "/api/v1/autonomy"
	var v apitypes.AutonomyView
	p.getJSON(endpoint, &v)
	if v.State != "off" || v.AgentConnected || !v.OperatorAvailable || v.Capacity != 4 || v.Targets == nil {
		t.Fatalf("initial delegation %+v", v)
	}
	body := map[string]any{"revision": v.Revision, "action": "arm", "scope": "/tmp/private", "confirm_scope": "/tmp/private", "reason": "Review this delegation."}
	if code, _ := putJSON(t, p, endpoint, body, false); code != http.StatusForbidden {
		t.Fatalf("unsealed request: HTTP %d", code)
	}
	if code, _ := putJSON(t, p, endpoint, body, true); code != http.StatusServiceUnavailable {
		t.Fatalf("replay approval: HTTP %d", code)
	}
	body["action"], body["target"], body["confirm_target"] = "approve", "/tmp/private/program", "/tmp/private/program"
	if code, _ := putJSON(t, p, endpoint, body, false); code != http.StatusForbidden {
		t.Fatalf("unsealed target approval: HTTP %d", code)
	}
	if code, _ := putJSON(t, p, endpoint, body, true); code != http.StatusConflict {
		t.Fatalf("approval without an observed target: HTTP %d", code)
	}
	p.getJSON(endpoint, &v)
	if v.State != "off" || v.ObserverPolicy != "" {
		t.Fatalf("replay changed the delegation: %+v", v)
	}
}
