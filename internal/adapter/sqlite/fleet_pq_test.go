package sqlite_test

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/sqlite"
	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	domainfleet "github.com/egeominotti/ometsuke/internal/domain/fleet"
	"github.com/egeominotti/ometsuke/internal/domain/forensics"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
	"github.com/egeominotti/ometsuke/internal/domain/pqc"
)

func openFleetPQStore(t *testing.T) *sqlite.Store {
	t.Helper()
	st, err := sqlite.Open(filepath.Join(t.TempDir(), "ometsuke.db"), nil)
	if err != nil {
		t.Fatalf("sqlite.Open: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return st
}

func TestFleetPQEnrollmentCollisionRevocationAndReEnroll(t *testing.T) {
	ctx := context.Background()
	st := openFleetPQStore(t)
	now := time.Date(2026, 11, 29, 20, 0, 0, 0, time.UTC)

	// Create unlimited enrollment token (MaxUses = 0).
	tokHash := pqc.SHA3Hex("omk_enr_unlimited_secret")
	tok, err := st.CreateEnrollmentToken(ctx, domainfleet.EnrollmentToken{
		TokenHash: tokHash,
		Label:     "prod-rollout",
		Cluster:   "prod-eu",
		Labels:    map[string]string{"env": "prod"},
		MaxUses:   0,
		ExpiresAt: now.Add(24 * time.Hour),
		CreatedBy: "admin",
		CreatedAt: now,
	})
	if err != nil {
		t.Fatalf("CreateEnrollmentToken: %v", err)
	}
	if tok.ID == 0 {
		t.Fatal("expected non-zero token ID")
	}

	id1, _ := pqc.GenerateIdentity()
	cred1 := domainfleet.NodeCredential{
		NodeID:       "srv-01",
		TokenHash:    pqc.SHA3Hex("omk_node_secret_1"),
		Public:       id1.Public(),
		CryptoSuite:  pqc.SuiteCompositeV1,
		TLSKex:       "X25519MLKEM768",
		AgentVersion: "0.1.0",
		EnrolledAt:   now,
	}
	node1 := domainfleet.Node{ID: "srv-01", Hostname: "srv-01.internal", Cluster: "prod-eu", LastSeen: now}
	if err := st.ConsumeEnrollmentAndStoreCred(ctx, tokHash, cred1, node1, now); err != nil {
		t.Fatalf("first enroll failed: %v", err)
	}

	// Duplicate active node_id MUST fail with ErrConflict (Review Focus #2).
	idDup, _ := pqc.GenerateIdentity()
	credDup := cred1
	credDup.TokenHash = pqc.SHA3Hex("omk_node_secret_dup")
	credDup.Public = idDup.Public()
	if err := st.ConsumeEnrollmentAndStoreCred(ctx, tokHash, credDup, node1, now); !errors.Is(err, errs.ErrConflict) {
		t.Fatalf("expected ErrConflict on duplicate active node_id, got %v", err)
	}

	// Insert historical ledger entry for srv-01.
	err = st.Do(ctx, func(r port.Repos) error {
		_, err := r.Entries().Add(ctx, ledger.Entry{
			ID: "e-srv-01", At: now, Node: "srv-01", Kind: ledger.KindExec, Severity: ledger.SeverityLow,
			Process: ledger.ProcessRef{ExecID: "exec-1", PID: 100, Binary: "/usr/bin/id", Started: now},
		})
		return err
	})
	if err != nil {
		t.Fatalf("add ledger entry: %v", err)
	}

	// Rotate credentials cleanly with CAS on previous token_hash.
	idRot, _ := pqc.GenerateIdentity()
	rotHash := pqc.SHA3Hex("omk_node_secret_rot")
	if err := st.RotateNodeCred(ctx, "srv-01", cred1.TokenHash, rotHash, idRot.Public(), now.Add(time.Minute)); err != nil {
		t.Fatalf("RotateNodeCred: %v", err)
	}
	// Stale token_hash MUST fail with ErrConflict (prevents concurrent rotation hijack).
	idStale, _ := pqc.GenerateIdentity()
	if err := st.RotateNodeCred(ctx, "srv-01", cred1.TokenHash, pqc.SHA3Hex("omk_node_hijack"), idStale.Public(), now.Add(time.Minute)); !errors.Is(err, errs.ErrConflict) {
		t.Fatalf("expected ErrConflict on stale rotation token_hash, got %v", err)
	}
	gotCred, ok, err := st.LookupActiveCredByNode(ctx, "srv-01")
	if err != nil || !ok || gotCred.TokenHash != rotHash || gotCred.Public != idRot.Public() {
		t.Fatalf("LookupActiveCredByNode after rotate = (%+v, %v, %v)", gotCred, ok, err)
	}

	// Revoke & delete node: credential revoked, node removed, historical entries preserved (Review Focus #3).
	if err := st.RevokeAndDeleteNode(ctx, "srv-01", now.Add(2*time.Minute)); err != nil {
		t.Fatalf("RevokeAndDeleteNode: %v", err)
	}
	if _, ok, err := st.LookupActiveCredByNode(ctx, "srv-01"); err != nil || ok {
		t.Fatalf("expected revoked node credential to be inactive, got ok=%v err=%v", ok, err)
	}
	if _, err := st.GetNode(ctx, "srv-01"); !errors.Is(err, errs.ErrNotFound) {
		t.Fatalf("expected ErrNotFound after delete, got %v", err)
	}
	var kept int
	_ = st.Read(ctx, func(r port.Repos) error {
		p, err := r.Entries().List(ctx, ledger.Query{Node: "srv-01", Limit: 10})
		kept = len(p.Entries)
		return err
	})
	if kept != 1 {
		t.Fatalf("expected historical ledger entry preserved, got %d", kept)
	}

	// Re-enroll same node_id later succeeds cleanly.
	id2, _ := pqc.GenerateIdentity()
	cred2 := domainfleet.NodeCredential{
		NodeID: "srv-01", TokenHash: pqc.SHA3Hex("omk_node_secret_2"), Public: id2.Public(),
		CryptoSuite: pqc.SuiteCompositeV1, EnrolledAt: now.Add(3 * time.Minute),
	}
	if err := st.ConsumeEnrollmentAndStoreCred(ctx, tokHash, cred2, node1, now.Add(3*time.Minute)); err != nil {
		t.Fatalf("re-enroll after revocation failed: %v", err)
	}

	// Revoking enrollment token blocks future enrollments.
	if err := st.RevokeEnrollmentToken(ctx, tok.ID, now.Add(4*time.Minute)); err != nil {
		t.Fatalf("RevokeEnrollmentToken: %v", err)
	}
	cred3 := cred2
	cred3.NodeID = "srv-02"
	cred3.TokenHash = pqc.SHA3Hex("omk_node_secret_3")
	if err := st.ConsumeEnrollmentAndStoreCred(ctx, tokHash, cred3, domainfleet.Node{ID: "srv-02", Hostname: "srv-02", LastSeen: now}, now.Add(5*time.Minute)); err == nil {
		t.Fatal("expected revoked enrollment token to fail")
	}
}

func TestFleetPQInfinitePaginationClusterPoliciesAndNodeSnapshots(t *testing.T) {
	ctx := context.Background()
	st := openFleetPQStore(t)
	now := time.Date(2026, 11, 29, 20, 0, 0, 0, time.UTC)

	for i := 1; i <= 120; i++ {
		cluster := "prod-eu"
		lastSeen := now.Add(-10 * time.Second)
		if i > 80 {
			cluster = "staging-us"
		}
		if i > 100 {
			lastSeen = now.Add(-5 * time.Minute) // offline
		}
		if err := st.UpsertNode(ctx, domainfleet.Node{
			ID:       domainfleet.NodeID(fmt.Sprintf("node-%03d", i)),
			Hostname: fmt.Sprintf("host-%03d.example", i),
			Cluster:  cluster,
			LastSeen: lastSeen,
		}); err != nil {
			t.Fatalf("UpsertNode %d: %v", i, err)
		}
	}

	var seen int
	cursor := ""
	for {
		page, err := st.QueryNodesPage(ctx, domainfleet.NodeQuery{Limit: 50, Cursor: cursor}, now)
		if err != nil {
			t.Fatalf("QueryNodesPage: %v", err)
		}
		if page.Summary.Total != 120 || page.Summary.Online != 100 || page.Summary.Offline != 20 {
			t.Fatalf("unexpected summary: %+v", page.Summary)
		}
		seen += len(page.Nodes)
		if page.NextCursor == "" {
			break
		}
		cursor = page.NextCursor
	}
	if seen != 120 {
		t.Fatalf("paginated count = %d, want 120", seen)
	}

	filtered, err := st.QueryNodesPage(ctx, domainfleet.NodeQuery{Cluster: "staging-us", Status: "online", Limit: 50}, now)
	if err != nil {
		t.Fatalf("filtered QueryNodesPage: %v", err)
	}
	if len(filtered.Nodes) != 20 {
		t.Fatalf("staging-us online count = %d, want 20", len(filtered.Nodes))
	}

	// Cluster policy inheritance.
	_ = st.PutDesiredPolicy(ctx, domainfleet.DesiredPolicy{Name: "global-p", YAML: "kind: TracingPolicy", Mode: "monitor", SealedBy: "op", Reason: "base", Updated: now})
	_ = st.PutDesiredPolicy(ctx, domainfleet.DesiredPolicy{Name: "eu-p", Cluster: "prod-eu", YAML: "kind: TracingPolicy", Mode: "monitor", SealedBy: "op", Reason: "eu", Updated: now})
	_ = st.PutDesiredPolicy(ctx, domainfleet.DesiredPolicy{Name: "us-p", Cluster: "staging-us", YAML: "kind: TracingPolicy", Mode: "monitor", SealedBy: "op", Reason: "us", Updated: now})
	_ = st.PutDesiredPolicy(ctx, domainfleet.DesiredPolicy{Name: "node-p", NodeID: "node-001", YAML: "kind: TracingPolicy", Mode: "monitor", SealedBy: "op", Reason: "one", Updated: now})

	pols, err := st.ListDesiredPoliciesForNode(ctx, "node-001", "prod-eu")
	if err != nil || len(pols) != 3 {
		t.Fatalf("ListDesiredPoliciesForNode(node-001, prod-eu) = %d (%v), want 3", len(pols), err)
	}

	// Node-scoped DFIR snapshots stay isolated per node_id.
	_, err = st.SaveDFIRSnapshotForNode(ctx, "node-001", forensics.HostSweepReport{CapturedAt: now, Hostname: "host-001", RiskScore: 10})
	if err != nil {
		t.Fatalf("SaveDFIRSnapshotForNode node-001: %v", err)
	}
	_, err = st.SaveDFIRSnapshotForNode(ctx, "node-002", forensics.HostSweepReport{CapturedAt: now, Hostname: "host-002", RiskScore: 45})
	if err != nil {
		t.Fatalf("SaveDFIRSnapshotForNode node-002: %v", err)
	}
	n1, err := st.LatestDFIRSnapshotForNode(ctx, "node-001")
	if err != nil || n1 == nil || n1.RiskScore != 10 {
		t.Fatalf("LatestDFIRSnapshotForNode(node-001) = %+v, %v", n1, err)
	}

	// Tenant AllowedClusters MUST filter BEFORE LIMIT so small pages return in-scope nodes and scoped summary.
	scopedPage, err := st.QueryNodesPage(ctx, domainfleet.NodeQuery{
		AllowedClusters: []string{"staging-us"},
		Limit:           5,
	}, now)
	if err != nil {
		t.Fatalf("scoped QueryNodesPage: %v", err)
	}
	if len(scopedPage.Nodes) != 5 {
		t.Fatalf("scoped page nodes = %d, want 5 (filtered before LIMIT)", len(scopedPage.Nodes))
	}
	if scopedPage.Summary.Total != 40 || len(scopedPage.Summary.Clusters) != 1 || scopedPage.Summary.Clusters[0] != "staging-us" {
		t.Fatalf("scoped summary leaked foreign clusters: %+v", scopedPage.Summary)
	}
	for _, n := range scopedPage.Nodes {
		if n.Cluster != "staging-us" {
			t.Fatalf("scoped page returned foreign node %s (%s)", n.ID, n.Cluster)
		}
	}
}
