package httpapi_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/httpapi"
	"github.com/egeominotti/ometsuke/internal/app/egresscontrol"
	appfleet "github.com/egeominotti/ometsuke/internal/app/fleet"
	"github.com/egeominotti/ometsuke/internal/app/policies"
	domainfleet "github.com/egeominotti/ometsuke/internal/domain/fleet"
	"github.com/egeominotti/ometsuke/internal/domain/seal"
)

func TestFourEyesPayloadSubstitutionRejectedOnAssignNodePolicy(t *testing.T) {
	st := &consumingGovStore{approvals: map[string]seal.Approval{}}
	fleetSvc := appfleet.New(st, nil, time.Now)
	now := time.Now().UTC()
	_, _ = fleetSvc.RecordHeartbeat(t.Context(), domainfleet.Heartbeat{
		NodeID: "eu-node-01", Hostname: "eu-node-01", Cluster: "prod-eu", SentAt: now,
	})

	benignYAML := "apiVersion: cilium.io/v1alpha1\nkind: TracingPolicy\nmetadata:\n  name: cred-guard\n"
	evilYAML := "apiVersion: cilium.io/v1alpha1\nkind: TracingPolicy\nmetadata:\n  name: cred-guard\n# Sigkill swapped\n"

	a, err := seal.NewApproval(now, seal.CreateRequest{
		Kind:        "policy-enforce",
		Subject:     "cred-guard",
		NodeID:      "eu-node-01",
		Payload:     benignYAML,
		Reason:      "reviewed exact policy yaml",
		RequestedBy: "alice@acme.io",
	})
	if err != nil {
		t.Fatal(err)
	}
	sealed, err := a.Cosign(now.Add(time.Second), seal.CosignRequest{CosignedBy: "bob@acme.io", Reason: "approved"})
	if err != nil {
		t.Fatal(err)
	}
	_ = st.CreateFourEyesApproval(t.Context(), sealed)

	const tok = "payload-bind-token"
	h := httpapi.New(httpapi.Deps{
		FleetService: fleetSvc, Enterprise: st, RequireFourEyes: true,
		Token: tok, Operator: "alice@acme.io", Log: discardLog(),
	})

	// Substituted YAML MUST fail 400 and MUST NOT burn the approval.
	rec := doLoopback(h, tok, http.MethodPost, "/api/v1/nodes/eu-node-01/policies",
		`{"name":"cred-guard","yaml":`+jsonQuote(evilYAML)+`,"mode":"enforce","reason":"deploy","four_eyes_approval_id":"`+sealed.ID+`"}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("substituted YAML -> %d %s, want 400", rec.Code, rec.Body.String())
	}
	still, err := st.GetFourEyesApproval(t.Context(), sealed.ID)
	if err != nil || still.Status != seal.StatusSealed {
		t.Fatalf("approval was burned on payload mismatch: status=%v err=%v", still.Status, err)
	}

	// Exact reviewed YAML MUST succeed and consume the approval.
	rec = doLoopback(h, tok, http.MethodPost, "/api/v1/nodes/eu-node-01/policies",
		`{"name":"cred-guard","yaml":`+jsonQuote(benignYAML)+`,"mode":"enforce","reason":"deploy","four_eyes_approval_id":"`+sealed.ID+`"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("matching YAML -> %d %s, want 201", rec.Code, rec.Body.String())
	}
	used, _ := st.GetFourEyesApproval(t.Context(), sealed.ID)
	if used.Status != seal.StatusConsumed {
		t.Fatalf("approval status after valid deploy = %v, want consumed", used.Status)
	}
}

func TestFourEyesBlocksAutonomyApproveAndEgressTrialConfirm(t *testing.T) {
	st := &consumingGovStore{approvals: map[string]seal.Approval{}}
	const tok = "autonomy-egress-fe-token"
	// Non-nil zero services let us test the Four-Eyes gate directly before hitting backend execution;
	// Wait: zero *policies.Autonomy and *egresscontrol.Service fail inside Change if invoked,
	// so reaching 403/400 from enforceFourEyesGate proves the gate runs BEFORE service.Change!
	h := httpapi.New(httpapi.Deps{
		Autonomy:        &policies.Autonomy{},
		Egress:          &egresscontrol.Service{},
		Enterprise:      st,
		RequireFourEyes: true,
		Token:           tok,
		Operator:        "alice@acme.io",
		Log:             discardLog(),
	})

	// Autonomy approve without X-Ometsuke-Four-Eyes-Approval MUST be refused (seal_required).
	rec := doLoopback(h, tok, http.MethodPut, "/api/v1/autonomy",
		`{"revision":"1","action":"approve","scope":"/tmp/demo","confirm_scope":"/tmp/demo","reason":"enable enforce"}`)
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), `"seal_required"`) {
		t.Fatalf("autonomy approve without four-eyes -> %d %s, want 400 seal_required", rec.Code, rec.Body.String())
	}

	// Egress trial without header MUST be refused (seal_required).
	rec = doLoopback(h, tok, http.MethodPut, "/api/v1/egress",
		`{"key":"svc/api","generation":"g1","revision":"r1","operation_id":"op-1","action":"trial","reason":"trial egress"}`)
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), `"seal_required"`) {
		t.Fatalf("egress trial without four-eyes -> %d %s, want 400 seal_required", rec.Code, rec.Body.String())
	}

	// Egress confirm with an uncosigned approval header MUST be refused (seal_required).
	now := time.Now().UTC()
	pending, _ := seal.NewApproval(now, seal.CreateRequest{
		Kind: "policy-enforce", Subject: "svc/api", Reason: "req", RequestedBy: "alice@acme.io",
	})
	_ = st.CreateFourEyesApproval(t.Context(), pending)

	req := httptest.NewRequest(http.MethodPut, "http://127.0.0.1:7070/api/v1/egress",
		strings.NewReader(`{"key":"svc/api","generation":"g1","revision":"r1","operation_id":"op-2","action":"confirm","reason":"confirm egress"}`))
	req.Host = "127.0.0.1:7070"
	req.Header.Set("Origin", "http://127.0.0.1:7070")
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	req.Header.Set("Ometsuke-Token", tok)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(httpapi.FourEyesHeader, pending.ID)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), `"seal_required"`) {
		t.Fatalf("egress confirm with pending four-eyes header -> %d %s, want 400 seal_required", rec.Code, rec.Body.String())
	}
}

func jsonQuote(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `"`, `\"`)
	s = strings.ReplaceAll(s, "\n", `\n`)
	return `"` + s + `"`
}
