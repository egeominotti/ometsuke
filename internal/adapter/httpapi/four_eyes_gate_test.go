package httpapi_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/httpapi"
	"github.com/egeominotti/ometsuke/internal/app/actions"
	appfleet "github.com/egeominotti/ometsuke/internal/app/fleet"
	"github.com/egeominotti/ometsuke/internal/domain/action"
	domainauth "github.com/egeominotti/ometsuke/internal/domain/auth"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	domainfleet "github.com/egeominotti/ometsuke/internal/domain/fleet"
	"github.com/egeominotti/ometsuke/internal/domain/seal"
)

type consumingGovStore struct {
	govStubStore
	mu sync.Mutex
}

func (c *consumingGovStore) CreateFourEyesApproval(_ context.Context, a seal.Approval) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.approvals[a.ID] = a
	return nil
}

func (c *consumingGovStore) GetFourEyesApproval(_ context.Context, id string) (seal.Approval, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	a, ok := c.approvals[id]
	if !ok {
		return seal.Approval{}, errs.ErrNotFound
	}
	return a, nil
}

func (c *consumingGovStore) ListFourEyesApprovals(_ context.Context, status string, _ int) ([]seal.Approval, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	var out []seal.Approval
	for _, a := range c.approvals {
		if status == "" || string(a.Status) == status {
			out = append(out, a)
		}
	}
	return out, nil
}

func (c *consumingGovStore) UpdateFourEyesApproval(_ context.Context, a seal.Approval) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	cur, ok := c.approvals[a.ID]
	if !ok {
		return errs.ErrNotFound
	}
	if cur.Status != seal.StatusPending || (!a.CosignedAt.IsZero() && a.CosignedAt.After(cur.ExpiresAt)) {
		return errs.ErrConflict
	}
	c.approvals[a.ID] = a
	return nil
}

func (c *consumingGovStore) ConsumeFourEyesApproval(_ context.Context, id, kind, subject, nodeID, actor string, now time.Time) (seal.Approval, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	cur, ok := c.approvals[id]
	if !ok {
		return seal.Approval{}, errs.ErrNotFound
	}
	if err := cur.ValidateForExecution(now, kind, subject, nodeID); err != nil {
		return seal.Approval{}, err
	}
	cur.Status = seal.StatusConsumed
	cur.ConsumedAt = now.UTC()
	cur.ConsumedBy = actor
	c.approvals[id] = cur
	return cur, nil
}

type switchStubAuth struct{ id domainauth.Identity }

func (s *switchStubAuth) Authenticate(*http.Request) (domainauth.Identity, bool) { return s.id, true }
func (s *switchStubAuth) HandleLogin(http.ResponseWriter, *http.Request)         {}
func (s *switchStubAuth) HandleCallback(http.ResponseWriter, *http.Request)      {}
func (s *switchStubAuth) HandleLogout(http.ResponseWriter, *http.Request)        {}

type stubActionExec struct{ calls int }

func (e *stubActionExec) Execute(_ context.Context, req action.Request) (action.Outcome, error) {
	if err := req.Check(); err != nil {
		return action.Outcome{}, err
	}
	e.calls++
	return action.Outcome{ExecutedAt: time.Now().UTC(), Kind: req.Kind, Target: "ok", Success: true}, nil
}

func doLoopback(h http.Handler, tok, method, target, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, "http://127.0.0.1:7070"+target, strings.NewReader(body))
	req.Host = "127.0.0.1:7070"
	if method != http.MethodGet {
		req.Header.Set("Origin", "http://127.0.0.1:7070")
		req.Header.Set("Sec-Fetch-Site", "same-origin")
		req.Header.Set("Ometsuke-Token", tok)
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestRequireFourEyesEnforcementGateBlocksAndConsumesSingleUse(t *testing.T) {
	st := &consumingGovStore{approvals: map[string]seal.Approval{}}
	pols := &sealCapture{}
	const tok = "four-eyes-gate-token"
	h := httpapi.New(httpapi.Deps{
		Policies: pols, Enterprise: st, RequireFourEyes: true,
		Token: tok, Operator: "alice@acme.io", Log: discardLog(),
	})
	do := func(m, p, b string) *httptest.ResponseRecorder { return doLoopback(h, tok, m, p, b) }

	if rec := do(http.MethodGet, "/api/v1/auth/me", ""); rec.Code != 200 || !strings.Contains(rec.Body.String(), `"require_four_eyes":true`) {
		t.Fatalf("GET /api/v1/auth/me -> %d %s", rec.Code, rec.Body.String())
	}
	if rec := do(http.MethodPost, "/api/v1/policies/cred-guard/enforce", `{"reason":"missing approval","confirm":"cred-guard"}`); rec.Code < 400 || pols.calls != 0 {
		t.Fatalf("enforce without four-eyes -> %d calls=%d body=%s", rec.Code, pols.calls, rec.Body.String())
	}

	rec := do(http.MethodPost, "/api/v1/seals/approvals", `{"kind":"policy-enforce","subject":"cred-guard","reason":"req","actor":"alice@acme.io"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create seal -> %d %s", rec.Code, rec.Body.String())
	}
	var created seal.Approval
	_ = json.Unmarshal(rec.Body.Bytes(), &created)

	if rec := do(http.MethodPost, "/api/v1/policies/cred-guard/enforce", `{"reason":"pending","confirm":"cred-guard","four_eyes_approval_id":"`+created.ID+`"}`); rec.Code < 400 || pols.calls != 0 {
		t.Fatalf("enforce with pending seal -> %d calls=%d", rec.Code, pols.calls)
	}
	if rec := do(http.MethodPost, "/api/v1/seals/approvals/"+created.ID+"/cosign", `{"actor":"bob@acme.io","reason":"approved"}`); rec.Code != http.StatusOK {
		t.Fatalf("cosign -> %d %s", rec.Code, rec.Body.String())
	}

	// L1: Client typo in confirm or blank reason MUST fail BEFORE burning the single-use seal.
	if rec := do(http.MethodPost, "/api/v1/policies/cred-guard/enforce", `{"reason":"verified","confirm":"typo","four_eyes_approval_id":"`+created.ID+`"}`); rec.Code != http.StatusBadRequest || pols.calls != 0 {
		t.Fatalf("typo confirm -> %d calls=%d", rec.Code, pols.calls)
	}
	if rec := do(http.MethodPost, "/api/v1/policies/cred-guard/enforce", `{"reason":"   ","confirm":"cred-guard","four_eyes_approval_id":"`+created.ID+`"}`); rec.Code != http.StatusBadRequest || pols.calls != 0 {
		t.Fatalf("empty reason -> %d calls=%d", rec.Code, pols.calls)
	}
	if rec := do(http.MethodPost, "/api/v1/policies/other-policy/enforce", `{"reason":"wrong target","confirm":"other-policy","four_eyes_approval_id":"`+created.ID+`"}`); rec.Code != http.StatusBadRequest || pols.calls != 0 {
		t.Fatalf("enforce wrong subject -> %d calls=%d", rec.Code, pols.calls)
	}
	if rec := do(http.MethodPost, "/api/v1/policies/cred-guard/enforce", `{"reason":"verified","confirm":"cred-guard","four_eyes_approval_id":"`+created.ID+`"}`); rec.Code != http.StatusNoContent || pols.calls != 1 {
		t.Fatalf("enforce valid four-eyes -> %d calls=%d body=%s", rec.Code, pols.calls, rec.Body.String())
	}
	if rec := do(http.MethodPost, "/api/v1/policies/cred-guard/enforce", `{"reason":"replay","confirm":"cred-guard","four_eyes_approval_id":"`+created.ID+`"}`); rec.Code != http.StatusConflict || pols.calls != 1 {
		t.Fatalf("replay consumed four-eyes -> %d calls=%d body=%s", rec.Code, pols.calls, rec.Body.String())
	}
}

func TestFourEyesAuthenticatedActorAntiSpoofAndClusterScope(t *testing.T) {
	st := &consumingGovStore{approvals: map[string]seal.Approval{}}
	now := time.Now().UTC()
	fleetSvc := appfleet.New(st, nil, time.Now)
	_, _ = fleetSvc.RecordHeartbeat(t.Context(), domainfleet.Heartbeat{NodeID: "eu-node-01", Hostname: "eu-node-01", Cluster: "prod-eu", SentAt: now})
	_, _ = fleetSvc.RecordHeartbeat(t.Context(), domainfleet.Heartbeat{NodeID: "us-node-01", Hostname: "us-node-01", Cluster: "prod-us", SentAt: now})

	auth := &switchStubAuth{id: domainauth.Identity{
		Subject: "sub-alice", Email: "alice@acme.io", Role: domainauth.RoleAdmin,
		Source: domainauth.SourceOIDC, AllowedClusters: []string{"prod-eu"},
	}}
	h := httpapi.New(httpapi.Deps{
		Auth: auth, AllowedHosts: []string{"console.acme.io"},
		Enterprise: st, FleetService: fleetSvc, Log: discardLog(),
	})
	do := func(method, target, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, "https://console.acme.io"+target, strings.NewReader(body))
		if method != http.MethodGet {
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Origin", "https://console.acme.io")
			req.Header.Set("Sec-Fetch-Site", "same-origin")
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}

	if rec := do(http.MethodPost, "/api/v1/seals/approvals", `{"kind":"policy-enforce","subject":"cred-guard","reason":"global"}`); rec.Code != http.StatusForbidden {
		t.Fatalf("global create by scoped caller -> %d, want 403", rec.Code)
	}
	if rec := do(http.MethodPost, "/api/v1/seals/approvals", `{"kind":"policy-enforce","subject":"cred-guard","node_id":"us-node-01","reason":"cross"}`); rec.Code != http.StatusForbidden {
		t.Fatalf("cross-cluster create -> %d, want 403", rec.Code)
	}

	// C1: Spoofed body.Actor MUST be ignored when authenticated; self-cosign MUST fail.
	rec := do(http.MethodPost, "/api/v1/seals/approvals", `{"kind":"policy-enforce","subject":"cred-guard","node_id":"eu-node-01","reason":"req","actor":"spoofed@evil.io"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("scoped create -> %d %s", rec.Code, rec.Body.String())
	}
	var euSeal seal.Approval
	_ = json.Unmarshal(rec.Body.Bytes(), &euSeal)
	if euSeal.RequestedBy != "alice@acme.io" {
		t.Fatalf("RequestedBy = %q, want alice@acme.io", euSeal.RequestedBy)
	}
	if rec := do(http.MethodPost, "/api/v1/seals/approvals/"+euSeal.ID+"/cosign", `{"actor":"bob@acme.io","reason":"self spoof"}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("authenticated self-cosign with spoofed actor -> %d, want 400", rec.Code)
	}

	// Distinct authenticated operator bob@acme.io succeeds and ignores body.Actor on cosign & reject.
	auth.id = domainauth.Identity{
		Subject: "sub-bob", Email: "bob@acme.io", Role: domainauth.RoleAdmin,
		Source: domainauth.SourceOIDC, AllowedClusters: []string{"prod-eu"},
	}
	rec = do(http.MethodPost, "/api/v1/seals/approvals/"+euSeal.ID+"/cosign", `{"actor":"carol@acme.io","reason":"second eyes"}`)
	var cosigned seal.Approval
	_ = json.Unmarshal(rec.Body.Bytes(), &cosigned)
	if rec.Code != http.StatusOK || cosigned.CosignedBy != "bob@acme.io" {
		t.Fatalf("bob cosign -> %d by=%q", rec.Code, cosigned.CosignedBy)
	}
	euPend, _ := seal.NewApproval(now, seal.CreateRequest{Kind: "policy-enforce", Subject: "rej-pol", NodeID: "eu-node-01", Reason: "r", RequestedBy: "alice@acme.io"})
	_ = st.CreateFourEyesApproval(t.Context(), euPend)
	rec = do(http.MethodPost, "/api/v1/seals/approvals/"+euPend.ID+"/reject", `{"actor":"spoofed@evil.io","reason":"denied"}`)
	var rejected seal.Approval
	_ = json.Unmarshal(rec.Body.Bytes(), &rejected)
	if rec.Code != http.StatusOK || rejected.CosignedBy != "bob@acme.io" {
		t.Fatalf("bob reject -> %d by=%q", rec.Code, rejected.CosignedBy)
	}

	// Global & prod-us approvals must be invisible in list and forbidden for cosign/reject.
	globalSeal, _ := seal.NewApproval(now, seal.CreateRequest{Kind: "policy-enforce", Subject: "global-pol", Reason: "r", RequestedBy: "ops@acme.io"})
	usSeal, _ := seal.NewApproval(now, seal.CreateRequest{Kind: "policy-enforce", Subject: "us-pol", NodeID: "us-node-01", Reason: "r", RequestedBy: "ops@acme.io"})
	_ = st.CreateFourEyesApproval(t.Context(), globalSeal)
	_ = st.CreateFourEyesApproval(t.Context(), usSeal)

	listRec := do(http.MethodGet, "/api/v1/seals/approvals", "")
	if listRec.Code != http.StatusOK || !strings.Contains(listRec.Body.String(), euSeal.ID) || strings.Contains(listRec.Body.String(), globalSeal.ID) || strings.Contains(listRec.Body.String(), usSeal.ID) {
		t.Fatalf("list leaked out-of-scope approvals: %d %s", listRec.Code, listRec.Body.String())
	}
	if rec := do(http.MethodPost, "/api/v1/seals/approvals/"+globalSeal.ID+"/reject", `{"reason":"nope"}`); rec.Code != http.StatusForbidden {
		t.Fatalf("scoped reject global -> %d, want 403", rec.Code)
	}
	if rec := do(http.MethodPost, "/api/v1/seals/approvals/"+usSeal.ID+"/cosign", `{"reason":"nope"}`); rec.Code != http.StatusForbidden {
		t.Fatalf("scoped cosign prod-us -> %d, want 403", rec.Code)
	}
}

func TestFourEyesActionEscalationAndNodeScopeRejected(t *testing.T) {
	st := &consumingGovStore{approvals: map[string]seal.Approval{}}
	pols, exec := &sealCapture{}, &stubActionExec{}
	const tok = "four-eyes-c3-h2-token"
	h := httpapi.New(httpapi.Deps{
		Policies: pols, Actions: actions.New(exec, nil, "alice@acme.io", time.Now),
		Enterprise: st, RequireFourEyes: true, Token: tok, Operator: "alice@acme.io", Log: discardLog(),
	})
	do := func(m, p, b string) *httptest.ResponseRecorder { return doLoopback(h, tok, m, p, b) }
	seedSealed := func(kind, subject, nodeID string) string {
		now := time.Now().UTC()
		a, _ := seal.NewApproval(now, seal.CreateRequest{Kind: kind, Subject: subject, NodeID: nodeID, Reason: "req", RequestedBy: "alice@acme.io"})
		s, _ := a.Cosign(now.Add(time.Second), seal.CosignRequest{CosignedBy: "bob@acme.io", Reason: "ok"})
		_ = st.CreateFourEyesApproval(t.Context(), s)
		return s.ID
	}

	freezeID := seedSealed("action-execute", "freeze-process:4201", "")
	if rec := do(http.MethodPost, "/api/v1/actions/execute", `{"kind":"freeze-process","pid":4201,"container_id":"abcdef123456","reason":"both","four_eyes_approval_id":"`+freezeID+`"}`); rec.Code != http.StatusBadRequest || exec.calls != 0 {
		t.Fatalf("both pid+container -> %d calls=%d", rec.Code, exec.calls)
	}
	if rec := do(http.MethodPost, "/api/v1/actions/execute", `{"kind":"kill-process","pid":4201,"reason":"escalate","four_eyes_approval_id":"`+freezeID+`"}`); rec.Code != http.StatusBadRequest || exec.calls != 0 {
		t.Fatalf("freeze->kill escalation -> %d calls=%d", rec.Code, exec.calls)
	}
	bareID := seedSealed("action-execute", "4201", "")
	if rec := do(http.MethodPost, "/api/v1/actions/execute", `{"kind":"kill-process","pid":4201,"reason":"bare","four_eyes_approval_id":"`+bareID+`"}`); rec.Code != http.StatusBadRequest || exec.calls != 0 {
		t.Fatalf("bare subject accepted -> %d calls=%d", rec.Code, exec.calls)
	}
	if rec := do(http.MethodPost, "/api/v1/actions/execute", `{"kind":"freeze-process","pid":4201,"reason":"valid freeze","four_eyes_approval_id":"`+freezeID+`"}`); rec.Code != http.StatusOK || exec.calls != 1 {
		t.Fatalf("exact freeze -> %d calls=%d body=%s", rec.Code, exec.calls, rec.Body.String())
	}

	// H2: Node-scoped approval MUST be rejected on local hub enforce endpoint.
	nodeSealID := seedSealed("policy-enforce", "cred-guard", "eu-node-01")
	if rec := do(http.MethodPost, "/api/v1/policies/cred-guard/enforce", `{"reason":"wrong scope","confirm":"cred-guard","four_eyes_approval_id":"`+nodeSealID+`"}`); rec.Code != http.StatusBadRequest || pols.calls != 0 {
		t.Fatalf("node-scoped seal on local hub -> %d calls=%d", rec.Code, pols.calls)
	}
}
