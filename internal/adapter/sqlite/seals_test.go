package sqlite_test

import (
	"errors"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/sqlite"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/seal"
)

func TestFourEyesApprovalStoreRoundTrip(t *testing.T) {
	store, err := sqlite.Open(filepath.Join(t.TempDir(), "seals.db"), nil)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer store.Close()

	now := time.Date(2026, 11, 29, 22, 10, 0, 0, time.UTC)
	a, err := seal.NewApproval(now, seal.CreateRequest{
		Kind:        "policy-enforce",
		Subject:     "ometsuke-ai-agent-credential-read",
		NodeID:      "ai-gpu-01",
		Payload:     `{"mode":"enforce"}`,
		Reason:      "verified clean monitor period",
		RequestedBy: "alice@acme.io",
	})
	if err != nil {
		t.Fatalf("NewApproval: %v", err)
	}
	if err := store.CreateFourEyesApproval(t.Context(), a); err != nil {
		t.Fatalf("CreateFourEyesApproval: %v", err)
	}

	got, err := store.GetFourEyesApproval(t.Context(), a.ID)
	if err != nil || got.Subject != a.Subject || got.Status != seal.StatusPending {
		t.Fatalf("GetFourEyesApproval = %+v, err=%v", got, err)
	}

	sealed, err := got.Cosign(now.Add(time.Minute), seal.CosignRequest{
		CosignedBy: "bob@acme.io",
		Reason:     "approved by secondary responder",
	})
	if err != nil {
		t.Fatalf("Cosign: %v", err)
	}
	if err := store.UpdateFourEyesApproval(t.Context(), sealed); err != nil {
		t.Fatalf("UpdateFourEyesApproval: %v", err)
	}

	list, err := store.ListFourEyesApprovals(t.Context(), string(seal.StatusSealed), 10)
	if err != nil || len(list) != 1 || list[0].CosignedBy != "bob@acme.io" {
		t.Fatalf("ListFourEyesApprovals = %+v, err=%v", list, err)
	}
}

func TestFourEyesApprovalAtomicCASPreventsConcurrentOverwrite(t *testing.T) {
	store, err := sqlite.Open(filepath.Join(t.TempDir(), "seals-cas.db"), nil)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer store.Close()

	now := time.Date(2026, 11, 29, 22, 10, 0, 0, time.UTC)
	req, err := seal.NewApproval(now, seal.CreateRequest{
		Kind: "policy-enforce", Subject: "ometsuke-ai-agent-shell-escape",
		Reason: "TLA+ CAS concurrency verification", RequestedBy: "alice@acme.io",
	})
	if err != nil {
		t.Fatalf("NewApproval: %v", err)
	}
	if err := store.CreateFourEyesApproval(t.Context(), req); err != nil {
		t.Fatalf("CreateFourEyesApproval: %v", err)
	}

	// Simulate the exact TOCTOU race caught by specs/tla/FourEyesSeal.tla:
	// Two goroutines read the same pending row, one cosigns and one rejects concurrently.
	cosigned, err := req.Cosign(now.Add(time.Second), seal.CosignRequest{
		CosignedBy: "bob@acme.io", Reason: "approved",
	})
	if err != nil {
		t.Fatalf("Cosign: %v", err)
	}
	rejected, err := req.Reject(now.Add(time.Second), "carol@acme.io", "rejected")
	if err != nil {
		t.Fatalf("Reject: %v", err)
	}

	errsCh := make(chan error, 2)
	var wg sync.WaitGroup
	wg.Add(2)
	go func() { defer wg.Done(); errsCh <- store.UpdateFourEyesApproval(t.Context(), cosigned) }()
	go func() { defer wg.Done(); errsCh <- store.UpdateFourEyesApproval(t.Context(), rejected) }()
	wg.Wait()
	close(errsCh)

	var okCount, conflictCount int
	for e := range errsCh {
		switch {
		case e == nil:
			okCount++
		case errors.Is(e, errs.ErrConflict):
			conflictCount++
		default:
			t.Fatalf("unexpected CAS error: %v", e)
		}
	}
	if okCount != 1 || conflictCount != 1 {
		t.Fatalf("concurrent CAS outcomes: ok=%d conflict=%d, want 1 and 1", okCount, conflictCount)
	}

	// Verify TerminalImmutability: a subsequent overwrite MUST fail with ErrConflict.
	final, err := store.GetFourEyesApproval(t.Context(), req.ID)
	if err != nil {
		t.Fatalf("GetFourEyesApproval: %v", err)
	}
	if err := store.UpdateFourEyesApproval(t.Context(), rejected); !errors.Is(err, errs.ErrConflict) {
		t.Fatalf("overwrite of terminal %q = %v, want ErrConflict", final.Status, err)
	}
}

func TestFourEyesApprovalSingleUseConsumeCASPreventsReplay(t *testing.T) {
	store, err := sqlite.Open(filepath.Join(t.TempDir(), "seals-consume.db"), nil)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer store.Close()

	now := time.Date(2026, 11, 29, 22, 10, 0, 0, time.UTC)
	req, err := seal.NewApproval(now, seal.CreateRequest{
		Kind: "policy-enforce", Subject: "ometsuke-ai-agent-credential-read",
		Reason: "TLA+ NoApprovalReplay test", RequestedBy: "alice@acme.io",
	})
	if err != nil {
		t.Fatalf("NewApproval: %v", err)
	}
	if err := store.CreateFourEyesApproval(t.Context(), req); err != nil {
		t.Fatalf("CreateFourEyesApproval: %v", err)
	}
	sealed, err := req.Cosign(now.Add(time.Second), seal.CosignRequest{
		CosignedBy: "bob@acme.io", Reason: "independent review",
	})
	if err != nil {
		t.Fatalf("Cosign: %v", err)
	}
	if err := store.UpdateFourEyesApproval(t.Context(), sealed); err != nil {
		t.Fatalf("UpdateFourEyesApproval: %v", err)
	}

	// Wrong subject must fail without consuming the seal.
	if _, err := store.ConsumeFourEyesApproval(t.Context(), req.ID, "policy-enforce", "other-policy", "", "bob@acme.io", now.Add(2*time.Second)); err == nil {
		t.Fatal("expected wrong subject consume to fail")
	}

	// 8 concurrent goroutines race to consume the exact same sealed approval -> ONLY ONE may succeed.
	const racers = 8
	errsCh := make(chan error, racers)
	var wg sync.WaitGroup
	for range racers {
		wg.Go(func() {
			_, cerr := store.ConsumeFourEyesApproval(t.Context(), req.ID, "policy-enforce", "ometsuke-ai-agent-credential-read", "", "carol@acme.io", now.Add(3*time.Second))
			errsCh <- cerr
		})
	}
	wg.Wait()
	close(errsCh)

	var okCount, conflictCount int
	for e := range errsCh {
		switch {
		case e == nil:
			okCount++
		case errors.Is(e, errs.ErrConflict):
			conflictCount++
		default:
			t.Fatalf("unexpected consume error: %v", e)
		}
	}
	if okCount != 1 || conflictCount != racers-1 {
		t.Fatalf("concurrent consume CAS: ok=%d conflict=%d, want 1 and %d", okCount, conflictCount, racers-1)
	}

	got, err := store.GetFourEyesApproval(t.Context(), req.ID)
	if err != nil || got.Status != seal.StatusConsumed || got.ConsumedBy != "carol@acme.io" || got.ConsumedAt.IsZero() {
		t.Fatalf("consumed approval state = %+v, err=%v", got, err)
	}
}

func TestFourEyesApprovalNodeScopeAndExpirySQLiteCAS(t *testing.T) {
	store, err := sqlite.Open(filepath.Join(t.TempDir(), "seals-scope.db"), nil)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer store.Close()

	now := time.Date(2026, 11, 29, 22, 10, 0, 0, time.UTC)
	req, err := seal.NewApproval(now, seal.CreateRequest{
		Kind: "policy-enforce", Subject: "cred-guard", NodeID: "ai-gpu-01",
		Reason: "node scoped enforce", RequestedBy: "alice@acme.io",
	})
	if err != nil {
		t.Fatalf("NewApproval: %v", err)
	}
	if err := store.CreateFourEyesApproval(t.Context(), req); err != nil {
		t.Fatalf("CreateFourEyesApproval: %v", err)
	}

	// SQLite CAS must refuse updating past expires_at even if domain check is bypassed.
	expiredWrite := req
	expiredWrite.Status = seal.StatusSealed
	expiredWrite.CosignedBy = "bob@acme.io"
	expiredWrite.CosignedAt = req.ExpiresAt.Add(time.Second)
	expiredWrite.CosignReason = "late race"
	if err := store.UpdateFourEyesApproval(t.Context(), expiredWrite); !errors.Is(err, errs.ErrConflict) {
		t.Fatalf("expired UpdateFourEyesApproval = %v, want ErrConflict", err)
	}

	sealed, err := req.Cosign(now.Add(time.Second), seal.CosignRequest{
		CosignedBy: "bob@acme.io", Reason: "approved",
	})
	if err != nil {
		t.Fatalf("Cosign: %v", err)
	}
	if err := store.UpdateFourEyesApproval(t.Context(), sealed); err != nil {
		t.Fatalf("UpdateFourEyesApproval: %v", err)
	}

	// H2: Node-scoped seal MUST be rejected on local hub ("") and other nodes without consuming it.
	if _, err := store.ConsumeFourEyesApproval(t.Context(), req.ID, "policy-enforce", "cred-guard", "", "carol@acme.io", now.Add(2*time.Second)); !errors.Is(err, errs.ErrInvalid) {
		t.Fatalf("local hub consume of node-scoped seal = %v, want ErrInvalid", err)
	}
	if _, err := store.ConsumeFourEyesApproval(t.Context(), req.ID, "policy-enforce", "cred-guard", "other-node", "carol@acme.io", now.Add(2*time.Second)); !errors.Is(err, errs.ErrInvalid) {
		t.Fatalf("wrong node consume = %v, want ErrInvalid", err)
	}
	if _, err := store.ConsumeFourEyesApproval(t.Context(), req.ID, "policy-enforce", "cred-guard", "ai-gpu-01", "carol@acme.io", now.Add(3*time.Second)); err != nil {
		t.Fatalf("matching node consume failed: %v", err)
	}
}
