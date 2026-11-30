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
	"github.com/egeominotti/ometsuke/internal/domain/errs"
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

func (c *consumingGovStore) UpdateFourEyesApproval(_ context.Context, a seal.Approval) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	cur, ok := c.approvals[a.ID]
	if !ok {
		return errs.ErrNotFound
	}
	if cur.Status != seal.StatusPending {
		return errs.ErrConflict
	}
	c.approvals[a.ID] = a
	return nil
}

func (c *consumingGovStore) ConsumeFourEyesApproval(_ context.Context, id, kind, subject, actor string, now time.Time) (seal.Approval, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	cur, ok := c.approvals[id]
	if !ok {
		return seal.Approval{}, errs.ErrNotFound
	}
	if err := cur.ValidateForExecution(now, kind, subject); err != nil {
		return seal.Approval{}, err
	}
	cur.Status = seal.StatusConsumed
	cur.ConsumedAt = now.UTC()
	cur.ConsumedBy = actor
	c.approvals[id] = cur
	return cur, nil
}

func TestRequireFourEyesEnforcementGateBlocksAndConsumesSingleUse(t *testing.T) {
	st := &consumingGovStore{approvals: map[string]seal.Approval{}}
	pols := &sealCapture{}
	const tok = "four-eyes-gate-token"
	h := httpapi.New(httpapi.Deps{
		Policies:        pols,
		Enterprise:      st,
		RequireFourEyes: true,
		Token:           tok,
		Operator:        "alice@acme.io",
		Log:             discardLog(),
	})

	do := func(method, target, body string) *httptest.ResponseRecorder {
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

	// 1. /api/v1/auth/me advertises require_four_eyes: true
	if rec := do(http.MethodGet, "/api/v1/auth/me", ""); rec.Code != 200 || !strings.Contains(rec.Body.String(), `"require_four_eyes":true`) {
		t.Fatalf("GET /api/v1/auth/me -> %d %s", rec.Code, rec.Body.String())
	}

	// 2. Enforce WITHOUT approval ID MUST be blocked (400/403 from ErrSealRequired).
	if rec := do(http.MethodPost, "/api/v1/policies/cred-guard/enforce", `{"reason":"missing approval","confirm":"cred-guard"}`); rec.Code < 400 || pols.calls != 0 {
		t.Fatalf("enforce without four-eyes -> %d calls=%d body=%s", rec.Code, pols.calls, rec.Body.String())
	}

	// 3. Create pending approval -> enforce with UN-COSIGNED approval MUST fail!
	rec := do(http.MethodPost, "/api/v1/seals/approvals", `{"kind":"policy-enforce","subject":"cred-guard","reason":"req","actor":"alice@acme.io"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create seal -> %d %s", rec.Code, rec.Body.String())
	}
	var created seal.Approval
	_ = json.Unmarshal(rec.Body.Bytes(), &created)

	if rec := do(http.MethodPost, "/api/v1/policies/cred-guard/enforce", `{"reason":"pending","confirm":"cred-guard","four_eyes_approval_id":"`+created.ID+`"}`); rec.Code < 400 || pols.calls != 0 {
		t.Fatalf("enforce with pending seal -> %d calls=%d", rec.Code, pols.calls)
	}

	// 4. Cosign as distinct second operator bob@acme.io.
	if rec := do(http.MethodPost, "/api/v1/seals/approvals/"+created.ID+"/cosign", `{"actor":"bob@acme.io","reason":"approved"}`); rec.Code != http.StatusOK {
		t.Fatalf("cosign -> %d %s", rec.Code, rec.Body.String())
	}

	// 5. Wrong policy subject MUST fail without consuming the approval.
	if rec := do(http.MethodPost, "/api/v1/policies/other-policy/enforce", `{"reason":"wrong target","confirm":"other-policy","four_eyes_approval_id":"`+created.ID+`"}`); rec.Code != http.StatusBadRequest || pols.calls != 0 {
		t.Fatalf("enforce wrong subject -> %d calls=%d", rec.Code, pols.calls)
	}

	// 6. Valid subject MUST succeed (204) and consume the approval atomically.
	if rec := do(http.MethodPost, "/api/v1/policies/cred-guard/enforce", `{"reason":"verified","confirm":"cred-guard","four_eyes_approval_id":"`+created.ID+`"}`); rec.Code != http.StatusNoContent || pols.calls != 1 {
		t.Fatalf("enforce valid four-eyes -> %d calls=%d body=%s", rec.Code, pols.calls, rec.Body.String())
	}

	// 7. Replaying the exact same approval ID MUST return 409 Conflict (NoApprovalReplay!).
	if rec := do(http.MethodPost, "/api/v1/policies/cred-guard/enforce", `{"reason":"replay","confirm":"cred-guard","four_eyes_approval_id":"`+created.ID+`"}`); rec.Code != http.StatusConflict || pols.calls != 1 {
		t.Fatalf("replay consumed four-eyes -> %d calls=%d body=%s", rec.Code, pols.calls, rec.Body.String())
	}
}
