package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	domainauth "github.com/egeominotti/ometsuke/internal/domain/auth"
)

type stubAuth struct {
	id domainauth.Identity
	ok bool
}

func (s stubAuth) Authenticate(*http.Request) (domainauth.Identity, bool) { return s.id, s.ok }
func (s stubAuth) HandleLogin(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusFound)
}
func (s stubAuth) HandleCallback(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusFound)
}
func (s stubAuth) HandleLogout(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusNoContent)
}

func TestAuthMiddlewareAndRBAC(t *testing.T) {
	// Unauthenticated API call returns 401.
	h := New(Deps{Auth: stubAuth{ok: false}, AllowedHosts: []string{"console.acme.io"}})
	req := httptest.NewRequest(http.MethodGet, "https://console.acme.io/api/v1/auth/me", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated status = %d, want 401", rec.Code)
	}

	// Viewer can read /api/v1/auth/me, cannot POST to settings or policies.
	viewer := New(Deps{
		Auth: stubAuth{
			ok: true,
			id: domainauth.Identity{Subject: "u1", Email: "v@acme.io", Role: domainauth.RoleViewer, Source: domainauth.SourceOIDC},
		},
		AllowedHosts: []string{"console.acme.io"},
	})
	reqMe := httptest.NewRequest(http.MethodGet, "https://console.acme.io/api/v1/auth/me", nil)
	recMe := httptest.NewRecorder()
	viewer.ServeHTTP(recMe, reqMe)
	if recMe.Code != http.StatusOK {
		t.Fatalf("viewer /me status = %d, want 200", recMe.Code)
	}
	var body map[string]string
	if err := json.Unmarshal(recMe.Body.Bytes(), &body); err != nil || body["role"] != "viewer" {
		t.Fatalf("unexpected /me body: %s", recMe.Body.String())
	}

	reqSeal := httptest.NewRequest(http.MethodPost, "https://console.acme.io/api/v1/policies/test/enforce", strings.NewReader(`{}`))
	reqSeal.Header.Set("Content-Type", "application/json")
	recSeal := httptest.NewRecorder()
	viewer.ServeHTTP(recSeal, reqSeal)
	if recSeal.Code != http.StatusForbidden {
		t.Fatalf("viewer mutation status = %d, want 403", recSeal.Code)
	}

	// Operator cannot mutate admin settings.
	op := New(Deps{
		Auth: stubAuth{
			ok: true,
			id: domainauth.Identity{Subject: "u2", Email: "op@acme.io", Role: domainauth.RoleOperator, Source: domainauth.SourceOIDC},
		},
		AllowedHosts: []string{"console.acme.io"},
	})
	reqAdmin := httptest.NewRequest(http.MethodPut, "https://console.acme.io/api/v1/settings/providers", strings.NewReader(`{}`))
	reqAdmin.Header.Set("Content-Type", "application/json")
	recAdmin := httptest.NewRecorder()
	op.ServeHTTP(recAdmin, reqAdmin)
	if recAdmin.Code != http.StatusForbidden {
		t.Fatalf("operator admin mutation status = %d, want 403", recAdmin.Code)
	}
}
