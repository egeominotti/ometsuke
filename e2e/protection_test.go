package e2e

import (
	"bytes"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/shared/apitypes"
	"github.com/egeominotti/ometsuke/internal/domain/policy"
)

func TestProtectionStartsManualWithNoEligiblePolicyInReplay(t *testing.T) {
	localDecisionEnv(t)
	p := startSettings(t, nil, "-replay", "../testdata/recordings/lab-docker-exec.jsonl")
	var v struct {
		State, Revision string
		Candidates      []struct{ Name string }
	}
	p.getJSON("/api/v1/protection", &v)
	if v.State != "manual" || v.Revision == "" || v.Candidates == nil || len(v.Candidates) != 0 {
		t.Fatalf("unexpected protection state: %q with %d eligible policies", v.State, len(v.Candidates))
	}
}

func TestProtectionRequiresOperatorAndRecordsFreshMatchesWithoutChangingMode(t *testing.T) {
	localDecisionEnv(t)
	p, fake, text := policyBinary(t)
	p.policyPost("/load", map[string]string{"text": text, "reason": "Observe on the fake agent."}, 200)
	var v apitypes.ProtectionView
	p.getJSON("/api/v1/protection", &v)
	if len(v.Candidates) != 1 || v.Candidates[0].Name != markerName {
		t.Fatalf("eligible candidate count %d", len(v.Candidates))
	}
	change := map[string]string{"revision": v.Revision, "mode": "automatic", "policy_name": markerName, "confirm_name": markerName, "reason": "Review the next withheld action.", "binding": v.Candidates[0].Binding}
	put := func(operator bool, want int) {
		t.Helper()
		raw, err := json.Marshal(change)
		if err != nil {
			t.Fatal(err)
		}
		req, err := http.NewRequest(http.MethodPut, p.base+"/api/v1/protection", bytes.NewReader(raw))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Origin", p.base)
		if operator {
			req.Header.Set("Ometsuke-Token", p.token())
		}
		res, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != want {
			t.Fatalf("PUT protection %d, want %d", res.StatusCode, want)
		}
	}
	put(false, 403)
	change["confirm_name"] = "wrong"
	put(true, 400)
	change["confirm_name"] = markerName
	fake.SetCounters(markerName, policy.Counters{Post: 4, MonitorSignal: 4})
	put(true, 200)
	put(true, 409)
	p.getJSON("/api/v1/protection", &v)
	if v.State != "armed" || v.Operator != "Ada" || v.Reason != change["reason"] {
		t.Fatalf("arm returned %s", v.State)
	}
	fake.SetCounters(markerName, policy.Counters{Post: 5, MonitorSignal: 5})
	deadline := time.Now().Add(8 * time.Second)
	for {
		p.getJSON("/api/v1/protection", &v)
		if v.State == "review" {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("new matched evidence left profile in %s", v.State)
		}
		time.Sleep(50 * time.Millisecond)
	}
	var preview apitypes.PolicyEnforcePreview
	previewPath := policyBase + "/" + markerName + "/enforce?protection_revision="
	p.getJSON(previewPath+v.Revision, &preview)
	if !preview.CanEnforce || preview.CanWatch {
		t.Fatal("automatic review changed the kernel mode")
	}
	if code, _ := p.status(previewPath + "expired"); code != http.StatusConflict {
		t.Fatalf("preview of expired review returned %d", code)
	}
	p.policyPost("/"+markerName+"/enforce", map[string]string{"reason": "Review this proposal.", "confirm": markerName, "protection_revision": "expired"}, 409)
	p.newestPolicyAction("Proposed a policy review after a new withheld intervention")
	change["revision"], change["mode"] = v.Revision, "manual"
	put(true, 200)
	p.getJSON("/api/v1/protection", &v)
	if v.State != "manual" {
		t.Fatal("review remained active after disarm")
	}
}
