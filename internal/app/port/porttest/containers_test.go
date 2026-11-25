package porttest_test

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

func TestContainersFakeMeetsContract(t *testing.T) {
	known := ledger.Container{ID: "c1", Name: "web", Image: "nginx"}
	fake := &porttest.Containers{Known: map[ledger.ContainerID]ledger.Container{known.ID: known}}
	porttest.RunContainerDirectoryContract(t, fake, known, "nope")
}

func TestContainersCountsEveryLookup(t *testing.T) {
	fake := &porttest.Containers{Known: map[ledger.ContainerID]ledger.Container{"c1": {ID: "c1"}}}
	var wg sync.WaitGroup
	for range 10 {
		wg.Go(func() {
			_, _ = fake.Lookup(context.Background(), "c1")
			_, _ = fake.Lookup(context.Background(), "missing")
		})
	}
	wg.Wait()
	if fake.Lookups != 20 {
		t.Fatalf("Lookups = %d, want 20", fake.Lookups)
	}
}

func TestContainersErrReplacesNotFound(t *testing.T) {
	boom := errors.New("boom")
	fake := &porttest.Containers{Err: boom}
	_, err := fake.Lookup(context.Background(), "x")
	if !errors.Is(err, boom) || errors.Is(err, errs.ErrNotFound) {
		t.Fatalf("err = %v, want boom only", err)
	}
}
