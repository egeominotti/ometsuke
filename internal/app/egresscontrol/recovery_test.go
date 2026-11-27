package egresscontrol

import (
	"strings"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/domain/egress"
)

func TestRepeatedLocalReceiptAppendsOneAuditPerPhase(t *testing.T) {
	store := porttest.NewStore()
	s := New(nil, nil, store, "Alice")
	r := egress.RecoveryReceipt{ID: strings.Repeat("b", 64), Owner: strings.Repeat("c", 64), At: time.Now().UTC(), Key: "systemd:backup.service", Generation: strings.Repeat("d", 64), Mode: "requested"}
	for _, mode := range []string{"requested", "requested", "inactive", "inactive"} {
		r.Mode = mode
		if err := s.ImportRecovery(t.Context(), r); err != nil {
			t.Fatal(err)
		}
	}
	r.Mode = "observe"
	if err := s.ImportRecovery(t.Context(), r); err == nil {
		t.Fatal("two different outcomes accepted for one command")
	}
	if err := store.Read(t.Context(), func(repos port.Repos) error {
		rows, err := repos.Audit().Newest(t.Context(), 3)
		if err == nil && (len(rows) != 2 || rows[0].Subject != r.Key || !strings.Contains(rows[0].Detail, r.Generation) || !strings.Contains(rows[0].Detail, "inactive") || !strings.Contains(rows[1].Detail, "requested")) {
			t.Fatalf("unexpected audit rows: %+v", rows)
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
}
