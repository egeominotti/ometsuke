package httpapi_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/httpapi"
	"github.com/egeominotti/ometsuke/internal/app/apptest"
	appfleet "github.com/egeominotti/ometsuke/internal/app/fleet"
	domainauth "github.com/egeominotti/ometsuke/internal/domain/auth"
	domainfleet "github.com/egeominotti/ometsuke/internal/domain/fleet"
	"github.com/egeominotti/ometsuke/internal/domain/forensics"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
	"github.com/egeominotti/ometsuke/internal/domain/pqc"
)

type scopedStubAuth struct {
	id domainauth.Identity
}

func (s scopedStubAuth) Authenticate(*http.Request) (domainauth.Identity, bool) { return s.id, true }
func (s scopedStubAuth) HandleLogin(w http.ResponseWriter, _ *http.Request)     {}
func (s scopedStubAuth) HandleCallback(w http.ResponseWriter, _ *http.Request)  {}
func (s scopedStubAuth) HandleLogout(w http.ResponseWriter, _ *http.Request)    {}

func TestMultiTenantClusterScopedRBAC(t *testing.T) {
	now := time.Now().UTC()
	st := &scopedAuditStore{
		nodeSnaps: map[string][]forensics.SnapshotMeta{
			"eu-node-01": {{ID: 1, CapturedAt: now, Hostname: "eu-node-01"}},
			"us-node-01": {{ID: 2, CapturedAt: now, Hostname: "us-node-01"}},
		},
		snapBodies: map[int64]forensics.HostSweepReport{
			1: {CapturedAt: now, Hostname: "eu-node-01"},
			2: {CapturedAt: now, Hostname: "us-node-01"},
		},
		fleetForen: []forensics.FleetNodeForensics{
			{NodeID: "eu-node-01", Hostname: "eu-node-01", DFIRRiskScore: 10},
			{NodeID: "us-node-01", Hostname: "us-node-01", DFIRRiskScore: 90},
		},
	}
	fleetSvc := appfleet.New(st, nil, time.Now)
	_, _ = fleetSvc.RecordHeartbeat(t.Context(), domainfleet.Heartbeat{
		NodeID: "eu-node-01", Hostname: "eu-node-01", Cluster: "prod-eu", SentAt: now,
	})
	_, _ = fleetSvc.RecordHeartbeat(t.Context(), domainfleet.Heartbeat{
		NodeID: "us-node-01", Hostname: "us-node-01", Cluster: "prod-us", SentAt: now,
	})
	_, _ = fleetSvc.RecordHeartbeat(t.Context(), domainfleet.Heartbeat{
		NodeID: "us-node-02", Hostname: "us-node-02", Cluster: "prod-us", SentAt: now,
	})

	hubID, err := pqc.GenerateIdentity()
	if err != nil {
		t.Fatal(err)
	}
	broker := appfleet.NewBroker(0)
	fleetPQ := appfleet.NewHubSecurity(hubID, st, broker, time.Now)
	rawEUTok, euTok, err := fleetPQ.CreateEnrollmentToken(t.Context(), appfleet.CreateTokenInput{
		Label: "eu-tok", Cluster: "prod-eu", CreatedBy: "root",
	})
	if err != nil {
		t.Fatal(err)
	}
	_, usTok, err := fleetPQ.CreateEnrollmentToken(t.Context(), appfleet.CreateTokenInput{
		Label: "us-tok", Cluster: "prod-us", CreatedBy: "root",
	})
	if err != nil {
		t.Fatal(err)
	}
	_, globalTok, err := fleetPQ.CreateEnrollmentToken(t.Context(), appfleet.CreateTokenInput{
		Label: "global-tok", Cluster: "", CreatedBy: "root",
	})
	if err != nil {
		t.Fatal(err)
	}

	// C6: Enrollment token cluster MUST take precedence; mismatched cluster MUST fail.
	agentID, _ := pqc.GenerateIdentity()
	if _, err := fleetPQ.EnrollNode(t.Context(), appfleet.EnrollInput{
		EnrollmentToken: rawEUTok, NodeID: "hijack-01", Hostname: "hijack-01",
		Cluster: "prod-us", Public: agentID.Public(),
	}); err == nil {
		t.Fatal("expected EnrollNode to reject cluster mismatch against minted token cluster")
	}

	eEU, err := ledger.NewEntry(ledger.EntryFields{
		At: now, Node: "eu-node-01", Kind: ledger.KindExec, Policy: "cred-guard",
		Process: ledger.ProcessRef{ExecID: "eu-1", PID: 101, Binary: "/usr/local/bin/claude", Args: "curl https://eu-only.example.org/api"},
	})
	if err != nil {
		t.Fatal(err)
	}
	eUS, err := ledger.NewEntry(ledger.EntryFields{
		At: now, Node: "us-node-01", Kind: ledger.KindExec, Policy: "cred-guard",
		Process: ledger.ProcessRef{ExecID: "us-1", PID: 202, Binary: "/usr/bin/ssh", Args: "ssh eu-node-01 && curl https://us-secret.example.org/api"},
	})
	if err != nil {
		t.Fatal(err)
	}
	eUSAgent, err := ledger.NewEntry(ledger.EntryFields{
		At: now, Node: "us-node-01", Kind: ledger.KindExec, Policy: "cred-guard",
		Process: ledger.ProcessRef{ExecID: "us-2", PID: 203, Binary: "/usr/local/bin/codex", Args: "codex run"},
	})
	if err != nil {
		t.Fatal(err)
	}

	h := httpapi.New(httpapi.Deps{
		Auth: scopedStubAuth{id: domainauth.Identity{
			Subject: "eu-admin", Email: "eu@acme.io", Role: domainauth.RoleAdmin,
			Source: domainauth.SourceToken, AllowedClusters: []string{"prod-eu"},
		}},
		AllowedHosts:    []string{"console.acme.io"},
		FleetService:    fleetSvc,
		FleetPQ:         fleetPQ,
		FleetBroker:     broker,
		Enterprise:      st,
		Viewer:          &apptest.Viewer{Page: ledger.Page{Entries: []ledger.Entry{eEU, eUS, eUSAgent}}},
		Catalog:         govStubCatalog{},
		RequireFourEyes: true,
		Log:             discardLog(),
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

	// 2. H1: /api/v1/nodes/page filters out prod-us nodes AND never leaks out-of-scope next_cursor.
	rec := do(http.MethodGet, "/api/v1/nodes/page?limit=2", "")
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "eu-node-01") || strings.Contains(rec.Body.String(), "us-node-01") || strings.Contains(rec.Body.String(), "us-node-02") {
		t.Fatalf("/nodes/page leaked out-of-scope cluster or cursor: %d %s", rec.Code, rec.Body.String())
	}
	var pg domainfleet.NodePage
	if err := json.Unmarshal(rec.Body.Bytes(), &pg); err != nil || pg.NextCursor == "us-node-01" {
		t.Fatalf("next_cursor leaked out-of-scope node: %+v (%v)", pg, err)
	}
	// Page containing only out-of-scope nodes clears next_cursor completely.
	rec = do(http.MethodGet, "/api/v1/nodes/page?cursor=eu-node-01&limit=1", "")
	if rec.Code != 200 || strings.Contains(rec.Body.String(), "us-node-") {
		t.Fatalf("cursor page leaked out-of-scope node: %d %s", rec.Code, rec.Body.String())
	}

	// 3. Explicit forbidden cluster query, remote RPC, and policy rollout checks.
	if rec := do(http.MethodGet, "/api/v1/nodes/page?cluster=prod-us", ""); rec.Code != http.StatusForbidden {
		t.Fatalf("forbidden cluster query -> %d, want 403", rec.Code)
	}
	if rec := do(http.MethodGet, "/api/v1/kernel/live?node=us-node-01", ""); rec.Code != http.StatusForbidden {
		t.Fatalf("forbidden remote RPC node -> %d, want 403", rec.Code)
	}
	if rec := do(http.MethodPost, "/api/v1/nodes/policy-rollout", `{"cluster":"prod-us","mode":"monitor","canary_percent":100,"pack_id":"ai-agent-runtime-guard","reason":"blocked"}`); rec.Code != http.StatusForbidden {
		t.Fatalf("forbidden cluster rollout -> %d, want 403", rec.Code)
	}
	if rec := do(http.MethodPost, "/api/v1/nodes/policy-rollout", `{"cluster":"prod-eu","mode":"monitor","canary_percent":100,"pack_id":"ai-agent-runtime-guard","reason":"allowed"}`); rec.Code != http.StatusOK {
		t.Fatalf("allowed cluster rollout -> %d %s", rec.Code, rec.Body.String())
	}

	// 4. C6: Token listing, creation, revocation, and SSH deploy isolation.
	rec = do(http.MethodGet, "/api/v1/nodes/tokens", "")
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "eu-tok") || strings.Contains(rec.Body.String(), "us-tok") || strings.Contains(rec.Body.String(), "global-tok") || !strings.Contains(rec.Body.String(), `"ssh_deploy_allowed":false`) {
		t.Fatalf("/nodes/tokens leaked out-of-scope tokens: %d %s", rec.Code, rec.Body.String())
	}
	if rec := do(http.MethodPost, "/api/v1/nodes/tokens", `{"label":"no-cluster"}`); rec.Code != http.StatusForbidden {
		t.Fatalf("unscoped token create -> %d, want 403", rec.Code)
	}
	if rec := do(http.MethodPost, "/api/v1/nodes/tokens", `{"label":"wrong","cluster":"prod-us"}`); rec.Code != http.StatusForbidden {
		t.Fatalf("foreign cluster token create -> %d, want 403", rec.Code)
	}
	if rec := do(http.MethodPost, "/api/v1/nodes/tokens", `{"label":"ok-eu","cluster":"prod-eu"}`); rec.Code != http.StatusCreated {
		t.Fatalf("allowed cluster token create -> %d %s", rec.Code, rec.Body.String())
	}
	if rec := do(http.MethodDelete, "/api/v1/nodes/tokens/"+strconv.FormatInt(usTok.ID, 10), ""); rec.Code != http.StatusForbidden {
		t.Fatalf("revoke foreign token -> %d, want 403", rec.Code)
	}
	if rec := do(http.MethodDelete, "/api/v1/nodes/tokens/"+strconv.FormatInt(globalTok.ID, 10), ""); rec.Code != http.StatusForbidden {
		t.Fatalf("revoke global token -> %d, want 403", rec.Code)
	}
	if rec := do(http.MethodDelete, "/api/v1/nodes/tokens/"+strconv.FormatInt(euTok.ID, 10), ""); rec.Code != http.StatusOK {
		t.Fatalf("revoke own token -> %d %s", rec.Code, rec.Body.String())
	}
	if rec := do(http.MethodPost, "/api/v1/nodes/ssh-deploy", `{"targets":["10.0.0.1"],"reason":"test"}`); rec.Code != http.StatusForbidden {
		t.Fatalf("scoped ssh-deploy POST -> %d, want 403", rec.Code)
	}
	if rec := do(http.MethodGet, "/api/v1/nodes/ssh-deploy?job_id=x", ""); rec.Code != http.StatusForbidden {
		t.Fatalf("scoped ssh-deploy GET -> %d, want 403", rec.Code)
	}

	// 5. C5: ListNodePolicies("all"), evidence bundle, forensics history/diff/DNS, fleet forensics/IOC, blast radius, AI agents, lateral movement.
	if rec := do(http.MethodGet, "/api/v1/nodes/all/policies", ""); rec.Code < 400 {
		t.Fatalf("GET /nodes/all/policies scoped -> %d, want 4xx", rec.Code)
	}
	for _, path := range []string{
		"/api/v1/forensics/bundle",
		"/api/v1/forensics/bundle?node=us-node-01",
		"/api/v1/forensics/history",
		"/api/v1/forensics/history?node=us-node-01",
		"/api/v1/forensics/diff",
		"/api/v1/forensics/diff?node=us-node-01",
		"/api/v1/forensics/diff?node=eu-node-01&from=2",
		"/api/v1/forensics/diff?node=eu-node-01&to=2",
		"/api/v1/forensics/dns?node=us-node-01",
	} {
		if rec := do(http.MethodGet, path, ""); rec.Code != http.StatusForbidden {
			t.Fatalf("GET %s -> %d (%s), want 403", path, rec.Code, rec.Body.String())
		}
	}
	if rec := do(http.MethodGet, "/api/v1/forensics/dns", ""); rec.Code != 200 || !strings.Contains(rec.Body.String(), "eu-only.example.org") || strings.Contains(rec.Body.String(), "us-secret.example.org") {
		t.Fatalf("/forensics/dns leaked cross-cluster domain: %d %s", rec.Code, rec.Body.String())
	}
	if rec := do(http.MethodGet, "/api/v1/nodes/forensics", ""); rec.Code != 200 || !strings.Contains(rec.Body.String(), "eu-node-01") || strings.Contains(rec.Body.String(), "us-node-01") {
		t.Fatalf("/nodes/forensics leaked out-of-scope node: %d %s", rec.Code, rec.Body.String())
	}
	if rec := do(http.MethodGet, "/api/v1/nodes/ioc-hunt", ""); rec.Code != 200 || !strings.Contains(rec.Body.String(), "eu-node-01") || strings.Contains(rec.Body.String(), "us-node-01") {
		t.Fatalf("/nodes/ioc-hunt leaked out-of-scope node: %d %s", rec.Code, rec.Body.String())
	}
	if rec := do(http.MethodGet, "/api/v1/policies/cred-guard/blast-radius", ""); rec.Code != 200 || !strings.Contains(rec.Body.String(), "eu-node-01") || strings.Contains(rec.Body.String(), "us-node-01") {
		t.Fatalf("blast-radius leaked or missed node: %d %s", rec.Code, rec.Body.String())
	}
	if rec := do(http.MethodGet, "/api/v1/ai-agents", ""); rec.Code != 200 || !strings.Contains(rec.Body.String(), "Claude Code") || strings.Contains(rec.Body.String(), "us-node-01") || strings.Contains(rec.Body.String(), "Codex") {
		t.Fatalf("/ai-agents leaked or missed agent: %d %s", rec.Code, rec.Body.String())
	}
	if rec := do(http.MethodGet, "/api/v1/nodes/lateral-movement", ""); rec.Code != 200 || strings.Contains(rec.Body.String(), "us-node-01") {
		t.Fatalf("/nodes/lateral-movement leaked out-of-scope node: %d %s", rec.Code, rec.Body.String())
	}

	// 6. C2: Four-Eyes enforcement on remote node actions and AssignNodePolicy(enforce).
	if rec := do(http.MethodPost, "/api/v1/nodes/eu-node-01/actions", `{"kind":"kill-process","pid":1,"reason":"bad pid"}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("remote kill PID 1 -> %d, want 400", rec.Code)
	}
	if rec := do(http.MethodPost, "/api/v1/nodes/eu-node-01/actions", `{"kind":"kill-process","pid":4242,"reason":"missing four-eyes"}`); rec.Code != http.StatusForbidden {
		t.Fatalf("remote kill without four-eyes -> %d %s, want 403", rec.Code, rec.Body.String())
	}
	if rec := do(http.MethodPost, "/api/v1/nodes/eu-node-01/policies", `{"name":"cred-guard","yaml":"kind: TracingPolicy","mode":"enforce","reason":"missing four-eyes"}`); rec.Code < 400 {
		t.Fatalf("AssignNodePolicy enforce without four-eyes -> %d %s, want 4xx", rec.Code, rec.Body.String())
	}
}
