package httpapi_test

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/httpapi"
	"github.com/egeominotti/ometsuke/internal/app/apptest"
	appfleet "github.com/egeominotti/ometsuke/internal/app/fleet"
	"github.com/egeominotti/ometsuke/internal/domain/audit"
	domaincat "github.com/egeominotti/ometsuke/internal/domain/catalog"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	domainfleet "github.com/egeominotti/ometsuke/internal/domain/fleet"
	"github.com/egeominotti/ometsuke/internal/domain/forensics"
	"github.com/egeominotti/ometsuke/internal/domain/hardening"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
	"github.com/egeominotti/ometsuke/internal/domain/seal"
)

type govStubStore struct {
	nodes     []domainfleet.Node
	desired   []domainfleet.DesiredPolicy
	approvals map[string]seal.Approval
}

func (g *govStubStore) UpsertNode(_ context.Context, n domainfleet.Node) error {
	g.nodes = append(g.nodes, n)
	return nil
}
func (g *govStubStore) ListNodes(_ context.Context) ([]domainfleet.Node, error) { return g.nodes, nil }
func (g *govStubStore) GetNode(_ context.Context, id domainfleet.NodeID) (domainfleet.Node, error) {
	for _, n := range g.nodes {
		if n.ID == id {
			return n, nil
		}
	}
	return domainfleet.Node{}, errs.ErrNotFound
}
func (g *govStubStore) PutDesiredPolicy(_ context.Context, p domainfleet.DesiredPolicy) error {
	g.desired = append(g.desired, p)
	return nil
}
func (g *govStubStore) ListDesiredPolicies(_ context.Context, _ domainfleet.NodeID) ([]domainfleet.DesiredPolicy, error) {
	return g.desired, nil
}
func (g *govStubStore) VerifyAuditChain(context.Context) (audit.ChainReport, error) {
	return audit.ChainReport{Valid: true, TotalRows: 5, ChainedRows: 5, HeadHash: audit.GenesisHash}, nil
}
func (g *govStubStore) SaveDFIRSnapshot(context.Context, forensics.HostSweepReport) (forensics.SnapshotMeta, error) {
	return forensics.SnapshotMeta{}, nil
}
func (g *govStubStore) ListDFIRSnapshots(context.Context, int) ([]forensics.SnapshotMeta, error) {
	return nil, nil
}
func (g *govStubStore) LoadDFIRSnapshot(context.Context, int64) (forensics.HostSweepReport, bool, error) {
	return forensics.HostSweepReport{}, false, nil
}
func (g *govStubStore) LatestDFIRSnapshot(context.Context) (*forensics.HostSweepReport, error) {
	return nil, nil
}
func (g *govStubStore) SaveHardeningSnapshot(context.Context, time.Time, string, hardening.Report) (forensics.HardeningSnapshotMeta, error) {
	return forensics.HardeningSnapshotMeta{}, nil
}
func (g *govStubStore) ListHardeningSnapshots(context.Context, int) ([]forensics.HardeningSnapshotMeta, error) {
	return nil, nil
}
func (g *govStubStore) ListWatchlist(context.Context) ([]forensics.WatchlistItem, error) {
	return nil, nil
}
func (g *govStubStore) UpsertWatchlist(context.Context, []forensics.WatchlistItem) ([]forensics.WatchlistItem, error) {
	return nil, nil
}
func (g *govStubStore) DeleteWatchlistItem(context.Context, int64) (bool, error) { return false, nil }
func (g *govStubStore) ListFleetForensics(context.Context) ([]forensics.FleetNodeForensics, error) {
	return nil, nil
}
func (g *govStubStore) CreateFourEyesApproval(_ context.Context, a seal.Approval) error {
	g.approvals[a.ID] = a
	return nil
}
func (g *govStubStore) GetFourEyesApproval(_ context.Context, id string) (seal.Approval, error) {
	a, ok := g.approvals[id]
	if !ok {
		return seal.Approval{}, errs.ErrNotFound
	}
	return a, nil
}
func (g *govStubStore) ListFourEyesApprovals(_ context.Context, status string, _ int) ([]seal.Approval, error) {
	var out []seal.Approval
	for _, a := range g.approvals {
		if status == "" || string(a.Status) == status {
			out = append(out, a)
		}
	}
	return out, nil
}
func (g *govStubStore) UpdateFourEyesApproval(_ context.Context, a seal.Approval) error {
	g.approvals[a.ID] = a
	return nil
}

type govStubCatalog struct{}

func (govStubCatalog) Policies() []domaincat.PolicyTemplate {
	return []domaincat.PolicyTemplate{
		{ID: "ai-agent-credential-read", Name: "ometsuke-ai-agent-credential-read", YAML: "apiVersion: cilium.io/v1alpha1\nkind: TracingPolicy\n"},
	}
}
func (govStubCatalog) Packs() []domaincat.PolicyPack {
	return []domaincat.PolicyPack{
		{ID: "ai-agent-runtime-guard", Title: "AI-Agent Guard", PolicyIDs: []string{"ai-agent-credential-read"}},
	}
}
func (govStubCatalog) Graphs() []domaincat.GraphTemplate { return nil }

func TestGovernanceEndpointsEndToEnd(t *testing.T) {
	st := &govStubStore{approvals: map[string]seal.Approval{}}
	seed := make([]byte, ed25519.SeedSize)
	_, _ = rand.Read(seed)
	now := time.Now().UTC()

	e1, _ := ledger.NewEntry(ledger.EntryFields{
		At: now, Node: "ai-gpu-01", Kind: ledger.KindExec,
		Process: ledger.ProcessRef{ExecID: "ex-1", PID: 4182, Binary: "/usr/local/bin/claude", Args: "claude --print"},
	})
	fleetSvc := appfleet.New(st, nil, time.Now)
	_, _ = fleetSvc.RecordHeartbeat(t.Context(), domainfleet.Heartbeat{
		NodeID: "ai-gpu-01", Hostname: "ai-gpu-01", Cluster: "prod-eu", SentAt: now,
	})

	const tok = "test-governance-token"
	h := httpapi.New(httpapi.Deps{
		Viewer:       &apptest.Viewer{Page: ledger.Page{Entries: []ledger.Entry{e1}}},
		Enterprise:   st,
		FleetService: fleetSvc,
		Catalog:      govStubCatalog{},
		SigningSeed:  seed,
		Token:        tok,
		Operator:     "alice@acme.io",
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

	if rec := do(http.MethodGet, "/api/v1/ai-agents", ""); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Claude Code") {
		t.Fatalf("GET /api/v1/ai-agents -> %d %s", rec.Code, rec.Body.String())
	}
	if rec := do(http.MethodGet, "/api/v1/nodes/lateral-movement", ""); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"edges"`) {
		t.Fatalf("GET /api/v1/nodes/lateral-movement -> %d %s", rec.Code, rec.Body.String())
	}
	if rec := do(http.MethodPost, "/api/v1/nodes/policy-rollout", `{"cluster":"prod-eu","mode":"enforce","pack_id":"ai-agent-runtime-guard","reason":"nope"}`); rec.Code != http.StatusForbidden {
		t.Fatalf("enforce rollout -> %d, want 403", rec.Code)
	}
	if rec := do(http.MethodPost, "/api/v1/nodes/policy-rollout", `{"cluster":"prod-eu","mode":"monitor","canary_percent":100,"pack_id":"ai-agent-runtime-guard","reason":"stage ai guard"}`); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"assignments":1`) {
		t.Fatalf("monitor rollout -> %d %s", rec.Code, rec.Body.String())
	}

	rec := do(http.MethodPost, "/api/v1/seals/approvals", `{"kind":"policy-enforce","subject":"ometsuke-ai-agent-credential-read","reason":"ready for enforce","actor":"alice@acme.io"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create seal -> %d %s", rec.Code, rec.Body.String())
	}
	var created seal.Approval
	_ = json.Unmarshal(rec.Body.Bytes(), &created)

	if rec := do(http.MethodPost, "/api/v1/seals/approvals/"+created.ID+"/cosign", `{"actor":"alice@acme.io","reason":"self"}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("self cosign -> %d, want 400", rec.Code)
	}
	if rec := do(http.MethodPost, "/api/v1/seals/approvals/"+created.ID+"/cosign", `{"actor":"bob@acme.io","reason":"second eyes approved"}`); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"status":"sealed"`) {
		t.Fatalf("valid cosign -> %d %s", rec.Code, rec.Body.String())
	}
	if rec := do(http.MethodGet, "/api/v1/compliance/posture", ""); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "EU AI Act") {
		t.Fatalf("compliance posture -> %d %s", rec.Code, rec.Body.String())
	}
	if rec := do(http.MethodGet, "/api/v1/compliance/export?framework=nis2&format=markdown", ""); rec.Code != http.StatusOK || !strings.HasPrefix(rec.Header().Get("X-Ometsuke-Signature"), "ed25519:") {
		t.Fatalf("compliance export -> %d sig=%q", rec.Code, rec.Header().Get("X-Ometsuke-Signature"))
	}
	if rec := do(http.MethodGet, "/api/v1/gitops/export?pack=ai-agent-runtime-guard&cluster=prod-eu", ""); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "argocd-application.yaml") {
		t.Fatalf("gitops export -> %d %s", rec.Code, rec.Body.String())
	}

	rec = do(http.MethodGet, "/api/v1/audit/worm-archive", "")
	if rec.Code != http.StatusOK || !strings.HasPrefix(rec.Header().Get("X-Ometsuke-Signature"), "ed25519:") {
		t.Fatalf("worm archive -> %d sig=%q", rec.Code, rec.Header().Get("X-Ometsuke-Signature"))
	}
	gz, err := gzip.NewReader(bytes.NewReader(rec.Body.Bytes()))
	if err != nil {
		t.Fatalf("gzip reader: %v", err)
	}
	tr := tar.NewReader(gz)
	files := map[string]bool{}
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatalf("tar next: %v", err)
		}
		files[hdr.Name] = true
	}
	if !files["worm-manifest.json"] || !files["manifest.sig.json"] || !files["chain-proof.json"] {
		t.Fatalf("missing WORM archive files: %+v", files)
	}
}
