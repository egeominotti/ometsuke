package bootstrap

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

// Lose the transaction acknowledgement after the audit and revision commit.
type lostProviderAck struct {
	port.UnitOfWork
	loseRead  bool
	committed bool
}

func (s *lostProviderAck) Do(ctx context.Context, fn func(port.Repos) error) error {
	if err := s.UnitOfWork.Do(ctx, fn); err != nil {
		return err
	}
	s.committed = true
	return context.DeadlineExceeded
}
func (s *lostProviderAck) Read(ctx context.Context, fn func(port.Repos) error) error {
	if s.loseRead && s.committed {
		s.loseRead = false
		return context.DeadlineExceeded
	}
	return s.UnitOfWork.Read(ctx, fn)
}

func TestProviderJournalRecoversALostCommitAcknowledgement(t *testing.T) {
	for _, late := range []bool{false, true} {
		p, edit := providerFixture(t)
		edit.BudgetUSD = "9.25"
		store := &lostProviderAck{UnitOfWork: p.uow, loseRead: late}
		p.uow = store
		applied := 0
		p.prepare = func(a, b Config) (func(), error) { return func() { applied++ }, nil }
		_, err := p.SaveProviders(t.Context(), edit)
		if late {
			if !errors.Is(err, errs.ErrUnavailable) || applied != 0 {
				t.Fatalf("unconfirmed commit: applied %d, err %v", applied, err)
			}
			// rename may succeed even though syncing the containing directory
			// reports failure. Recovery must then find the active file.
			if err := os.Rename(p.path+".pending", p.path); err != nil {
				t.Fatal(err)
			}
			if _, err = p.SaveProviders(t.Context(), edit); !errors.Is(err, errs.ErrConflict) {
				t.Fatalf("recovery accepted a stale revision: %v", err)
			}
		} else if err != nil {
			t.Fatal(err)
		}
		if applied != 1 || p.Providers().BudgetUSD != "9.25" {
			t.Fatalf("ambiguous save applied %d times", applied)
		}
		restarted, err := openProviderStore(t.Context(), p.base, store)
		if err != nil || restarted.Providers() != p.Providers() {
			t.Fatal("restarted view differs from the acknowledged durable configuration")
		}
		if err = store.Read(t.Context(), func(r port.Repos) error {
			rows, err := r.Audit().Newest(t.Context(), 5)
			if len(rows) != 1 {
				t.Fatalf("audit records=%d", len(rows))
			}
			return err
		}); err != nil {
			t.Fatal(err)
		}
	}
}
func TestProviderJournalDiscardsUncommittedPartialWrites(t *testing.T) {
	p, edit := providerFixture(t)
	for i := range 2 {
		if i == 1 {
			if _, err := p.SaveProviders(t.Context(), edit); err != nil {
				t.Fatal(err)
			}
		}
		if err := os.WriteFile(p.path+".pending", []byte("{"), 0600); err != nil {
			t.Fatal(err)
		}
		next, err := openProviderStore(t.Context(), p.base, p.uow)
		if err != nil || next.record.Revision != p.record.Revision {
			t.Fatal("partial staging prevented recovery of committed state")
		}
		if _, err = os.Lstat(p.path + ".pending"); !errors.Is(err, os.ErrNotExist) {
			t.Fatal("uncommitted partial write was retained")
		}
	}
}
