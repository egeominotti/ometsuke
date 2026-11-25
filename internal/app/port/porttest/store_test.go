package porttest_test

import (
	"context"
	"errors"
	"testing"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

func TestStoreFakeMeetsContract(t *testing.T) {
	porttest.RunStoreContract(t, func(*testing.T) port.UnitOfWork { return porttest.NewStore() })
}

func TestStoreFakeLeavesNothingOnFailureAcrossRepos(t *testing.T) {
	store := porttest.NewStore()
	boom := errors.New("boom")
	err := store.Do(context.Background(), func(r port.Repos) error {
		ctx := context.Background()
		if err := r.Containers().Put(ctx, ledger.Container{ID: "c1"}); err != nil {
			return err
		}
		if err := r.Processes().Upsert(ctx, []ledger.Process{{ProcessRef: ledger.ProcessRef{ExecID: "e1"}}}); err != nil {
			return err
		}
		return boom
	})
	if !errors.Is(err, boom) {
		t.Fatalf("Do = %v, want boom", err)
	}
	_ = store.Do(context.Background(), func(r port.Repos) error {
		if _, err := r.Containers().Get(context.Background(), "c1"); err == nil {
			t.Error("container survived a failed Do")
		}
		if _, err := r.Processes().Get(context.Background(), "e1"); err == nil {
			t.Error("process survived a failed Do")
		}
		return nil
	})
}

func TestContextAwareRefusesDoneContext(t *testing.T) {
	u := porttest.ContextAware(porttest.NewStore())
	ran := false
	if err := u.Do(context.Background(), func(port.Repos) error { ran = true; return nil }); err != nil || !ran {
		t.Fatalf("Do on a live context = %v, ran %v, want nil, true", err, ran)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	ran = false
	if err := u.Do(ctx, func(port.Repos) error { ran = true; return nil }); err != context.Canceled || ran {
		t.Fatalf("Do on a done context = %v, ran %v, want context.Canceled, false", err, ran)
	}
}
