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
