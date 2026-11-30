package httpapi_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/httpapi"
	appfleet "github.com/egeominotti/ometsuke/internal/app/fleet"
	domainauth "github.com/egeominotti/ometsuke/internal/domain/auth"
	domainfleet "github.com/egeominotti/ometsuke/internal/domain/fleet"
)

type scopedStubAuth struct {
	id domainauth.Identity
}

func (s scopedStubAuth) Authenticate(*http.Request) (domainauth.Identity, bool) { return s.id, true }
func (s scopedStubAuth) HandleLogin(w http.ResponseWriter, _ *http.Request)     {}
func (s scopedStubAuth) HandleCallback(w http.ResponseWriter, _ *http.Request)  {}
func (s scopedStubAuth) HandleLogout(w http.ResponseWriter, _ *http.Request)    {}

func TestMultiTenantClusterScopedRBAC(t *testing.T) {
	st := &govStubStore{}
	now := time.Now().UTC()
	fleetSvc := appfleet.New(st, nil, time.Now)
	_, _ = fleetSvc.RecordHeartbeat(t.Context(), domainfleet.Heartbeat{
		NodeID: "eu-node-01", Hostname: "eu-node-01", Cluster: "prod-eu", SentAt: now,
	})
	_, _ = fleetSvc.RecordHeartbeat(t.Context(), domainfleet.Heartbeat{
		NodeID: "us-node-01", Hostname: "us-node-01", Cluster: "prod-us", SentAt: now,
	})

	h := httpapi.New(httpapi.Deps{
		Auth: scopedStubAuth{id: domainauth.Identity{
			Subject:         "eu-admin",
			Email:           "eu@acme.io",
			Role:            domainauth.RoleAdmin,
			Source:          domainauth.SourceToken,
			AllowedClusters: []string{"prod-eu"},
		}},
		AllowedHosts: []string{"console.acme.io"},
		FleetService: fleetSvc,
		FleetBroker:  appfleet.NewBroker(0),
		Catalog:      govStubCatalog{},
		Log:          discardLog(),
	})

	do := func(method, target, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, "https://console.acme.io"+target, strings.NewReader(body))
		if method != http.MethodGet {
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Sec-Fetch-Site", "same-origin")
			req.Header.Set("Origin", "https://console.acme.io")
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}

	// 1. /api/v1/auth/me exposes allowed_clusters.
	if rec := do(http.MethodGet, "/api/v1/auth/me", ""); rec.Code != 200 || !strings.Contains(rec.Body.String(), `"prod-eu"`) {
		t.Fatalf("/auth/me -> %d %s", rec.Code, rec.Body.String())
	}

	// 2. /api/v1/nodes/page filters out prod-us nodes automatically.
	rec := do(http.MethodGet, "/api/v1/nodes/page", "")
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "eu-node-01") || strings.Contains(rec.Body.String(), "us-node-01") {
		t.Fatalf("/nodes/page leaked out-of-scope cluster: %d %s", rec.Code, rec.Body.String())
	}

	// 3. Explicit query for forbidden cluster returns 403.
	if rec := do(http.MethodGet, "/api/v1/nodes/page?cluster=prod-us", ""); rec.Code != http.StatusForbidden {
		t.Fatalf("forbidden cluster query -> %d, want 403", rec.Code)
	}

	// 4. Reverse RPC proxy to out-of-scope node returns 403.
	if rec := do(http.MethodGet, "/api/v1/kernel/live?node=us-node-01", ""); rec.Code != http.StatusForbidden {
		t.Fatalf("forbidden remote RPC node -> %d, want 403", rec.Code)
	}

	// 5. Policy rollout to forbidden cluster returns 403; allowed cluster succeeds!
	if rec := do(http.MethodPost, "/api/v1/nodes/policy-rollout", `{"cluster":"prod-us","mode":"monitor","canary_percent":100,"pack_id":"ai-agent-runtime-guard","reason":"blocked"}`); rec.Code != http.StatusForbidden {
		t.Fatalf("forbidden cluster rollout -> %d, want 403", rec.Code)
	}
	if rec := do(http.MethodPost, "/api/v1/nodes/policy-rollout", `{"cluster":"prod-eu","mode":"monitor","canary_percent":100,"pack_id":"ai-agent-runtime-guard","reason":"allowed"}`); rec.Code != http.StatusOK {
		t.Fatalf("allowed cluster rollout -> %d %s", rec.Code, rec.Body.String())
	}
}
