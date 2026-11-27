package alerts

import (
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/domain/alert"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

func TestUncertainEmailQueueReachesBeyondRecentAlerts(t *testing.T) {
	ctx := t.Context()
	store := porttest.NewStore()
	s := New(store, nil, "operator", slog.Default())
	now := time.Now().UTC()
	if err := store.Do(ctx, func(r port.Repos) error {
		for i := 1; i <= 152; i++ {
			a := alert.Record{ID: fmt.Sprintf("%064x", i), Kind: ledger.SignalTemporaryExec, ObservedAt: now.Add(time.Second * time.Duration(i)), State: alert.Disabled}
			if i <= 52 {
				a.Deliveries = []alert.Receipt{{Channel: alert.Email, State: alert.Uncertain, Attempts: 1, AttemptRevision: "original"}}
			}
			if err := r.Alerts().Add(ctx, a); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	v, err := s.Overview(ctx)
	if err != nil || len(v.Alerts) != 100 || !v.HasUncertainEmail {
		t.Fatalf("overview lost older uncertain mail: %d recent, error %v", len(v.Alerts), err)
	}
	for _, a := range v.Alerts {
		if a.Deliveries[1].State == alert.Uncertain {
			t.Fatal("test did not put the entire uncertain queue outside the latest 100")
		}
	}
	first, next, err := s.UncertainEmails(ctx, "")
	if err != nil || len(first) != 50 || first[0].ID != fmt.Sprintf("%064x", 1) || next != fmt.Sprintf("%064x", 50) {
		t.Fatalf("first page: size=%d next=%q error=%v", len(first), next, err)
	}
	second, next, err := s.UncertainEmails(ctx, next)
	if err != nil || len(second) != 2 || second[0].ID != fmt.Sprintf("%064x", 51) || second[1].ID != fmt.Sprintf("%064x", 52) || next != "" {
		t.Fatalf("last page: size=%d next=%q error=%v", len(second), next, err)
	}
}

func TestInvalidEmailIDsAndCursorsHaveNoSideEffects(t *testing.T) {
	ctx := t.Context()
	s, _, revision := emailFixture(t)
	for _, bad := range []string{"short", strings.Repeat("A", 64), strings.Repeat("0", 63) + "g"} {
		if _, _, err := s.UncertainEmails(ctx, bad); !errors.Is(err, errs.ErrInvalid) {
			t.Fatalf("malformed cursor returned %v", err)
		}
		if err := s.ResolveEmail(ctx, bad, 1, revision, "delivered"); !errors.Is(err, errs.ErrInvalid) {
			t.Fatalf("malformed alert ID returned %v", err)
		}
	}
	checkEmail(t, s, alert.Pending, 0)
	if err := s.store.Read(ctx, func(r port.Repos) error {
		audit, err := r.Audit().Newest(ctx, 10)
		if err == nil && len(audit) != 1 {
			t.Fatalf("invalid resolution changed the audit log: %d records", len(audit))
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
}
