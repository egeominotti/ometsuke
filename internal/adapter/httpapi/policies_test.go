package httpapi_test

import (
	"context"
	"github.com/egeominotti/ometsuke/internal/app"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/egeominotti/ometsuke/internal/adapter/httpapi"
)

func TestPolicyPathCheckedBeforeAreaLookup(t *testing.T) {
	h := httpapi.New(httpapi.Deps{Log: discardLog()})
	for _, suffix := range []string{"..%2Fx", "line%0Abreak", "%2E%2E"} {
		code, _ := getBody(t, h, "/api/v1/policies/"+suffix)
		if code != http.StatusBadRequest {
			t.Errorf("%q: status = %d", suffix, code)
		}
	}
}

type sealCapture struct {
	app.Policies
	calls                 int
	name, reason, confirm string
	err                   error
}

func (c *sealCapture) Enforce(_ context.Context, name, reason, confirm string) error {
	c.calls++
	c.name, c.reason, c.confirm = name, reason, confirm
	return c.err
}
func TestPolicyMutationRequiresOriginAndExactBody(t *testing.T) {
	c := &sealCapture{}
	h := httpapi.New(httpapi.Deps{Policies: c, Token: testToken, Log: discardLog()})
	for _, tc := range []struct {
		body, site string
		want       int
	}{
		{`{"reason":"review"}`, "same-origin", 400},
		{`{"reason":"review","confirm":"p"}`, "cross-site", 403},
		{`{"reason":"review","confirm":"p"}`, "same-origin", 204},
	} {
		req := mutation(tc.body)
		req.URL.Path = "/api/v1/policies/p/enforce"
		req.Header.Set("Sec-Fetch-Site", tc.site)
		if tc.site == "cross-site" {
			req.Header.Set("Origin", "https://other.example")
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != tc.want {
			t.Errorf("%s: status = %d, want %d", tc.site, rec.Code, tc.want)
		}
	}
	if c.calls != 1 || c.name != "p" || c.reason != "review" || c.confirm != "p" {
		t.Fatalf("mutation calls = %+v", c)
	}
	c.err = errs.Conflict("Cannot enforce", "Already loaded elsewhere")
	req := mutation(`{"reason":"why","confirm":"p"}`)
	req.URL.Path = "/api/v1/policies/p/enforce"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != 409 || !strings.Contains(rec.Body.String(), "Already loaded elsewhere") {
		t.Fatal(rec.Code, rec.Body.String())
	}
}
