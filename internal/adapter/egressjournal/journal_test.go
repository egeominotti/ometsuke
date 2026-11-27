package egressjournal

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egeominotti/ometsuke/internal/domain/egress"
)

func journalForTest(t *testing.T) *Journal {
	t.Helper()
	owner := filepath.Join(t.TempDir(), "owner")
	if err := os.Mkdir(owner, 0700); err != nil {
		t.Fatal(err)
	}
	j := New(owner)
	j.runtime = filepath.Join(t.TempDir(), "fallback")
	j.uid = uint32(os.Geteuid())
	return j
}

func TestInterruptedRecoveryImportsOnlyIntentAndRetriesAfterError(t *testing.T) {
	j := journalForTest(t)
	r, err := j.Begin("systemd:backup.service", strings.Repeat("a", 64))
	if err != nil {
		t.Fatal(err)
	}
	stop := errors.New("transaction rolled back")
	if err := j.Import(t.Context(), func(context.Context, egress.RecoveryReceipt) error { return stop }); !errors.Is(err, stop) {
		t.Fatal(err)
	}
	var imported []egress.RecoveryReceipt
	collect := func(_ context.Context, next egress.RecoveryReceipt) error {
		imported = append(imported, next)
		return nil
	}
	if err := j.Import(t.Context(), collect); err != nil {
		t.Fatal(err)
	}
	if len(imported) != 1 || imported[0].Mode != "requested" || imported[0].Key != r.Key || imported[0].ID != r.ID {
		t.Fatalf("interrupted recovery: %+v", imported)
	}
	if err := j.Finish(r, "observe"); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := j.Import(t.Context(), collect); err != nil {
			t.Fatal(err)
		}
	}
	if len(imported) != 2 || imported[1].Mode != "observe" || imported[1].ID != r.ID || imported[1].Generation != r.Generation {
		t.Fatalf("completed recovery: %+v", imported)
	}
}

func TestUnavailableOrUnsafeOwnerDirectoryUsesPrivateFallback(t *testing.T) {
	j := journalForTest(t)
	if err := os.Remove(j.owner); err != nil {
		t.Fatal(err)
	}
	unsafe := t.TempDir()
	if err := os.Symlink(unsafe, j.owner); err != nil {
		t.Fatal(err)
	}
	r, err := j.Begin("systemd:backup.service", strings.Repeat("a", 64))
	if err != nil {
		t.Fatal(err)
	}
	if entries, err := os.ReadDir(unsafe); err != nil || len(entries) != 0 {
		t.Fatalf("wrote through unverified owner directory: %v %v", entries, err)
	}
	other := journalForTest(t)
	other.runtime = j.runtime
	if err := other.Import(t.Context(), func(context.Context, egress.RecoveryReceipt) error { t.Fatal("imported foreign receipt"); return nil }); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(j.owner); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(j.owner, 0700); err != nil {
		t.Fatal(err)
	}
	var got []egress.RecoveryReceipt
	if err := j.Import(t.Context(), func(_ context.Context, next egress.RecoveryReceipt) error { got = append(got, next); return nil }); err != nil || len(got) != 1 || got[0].ID != r.ID {
		t.Fatalf("lost fallback receipt after owner directory returned: %+v %v", got, err)
	}
}

func TestImportRefusesReplacedReceipt(t *testing.T) {
	j := journalForTest(t)
	r, err := j.Begin("systemd:backup.service", strings.Repeat("f", 64))
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(j.owner, "egress-recovery", fileName(r))
	buf, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	external := filepath.Join(t.TempDir(), "receipt")
	if err := os.WriteFile(external, buf, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(external, path); err != nil {
		t.Fatal(err)
	}
	if err := j.Import(t.Context(), func(context.Context, egress.RecoveryReceipt) error {
		t.Fatal("followed a replaced receipt")
		return nil
	}); err == nil {
		t.Fatal("unsafe journal entry not reported")
	}
	if _, err := os.Stat(external); err != nil {
		t.Fatalf("removed external file: %v", err)
	}
}
