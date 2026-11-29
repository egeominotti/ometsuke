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
