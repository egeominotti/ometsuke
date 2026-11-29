package sqlite_test

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/sqlite"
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
