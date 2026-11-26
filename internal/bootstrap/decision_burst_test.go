package bootstrap

import (
	"context"
	"fmt"
	"github.com/egeominotti/ometsuke/internal/adapter/sqlite"
	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestDecisionPublisherBoundsABurst(t *testing.T) {
	if testing.Short() {
		t.Skip("stores and evaluates two bursts through the production graph")
	}
	for _, size := range []int{2000, 20000} {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			store, err := sqlite.Open(filepath.Join(t.TempDir(), "ledger.db"), nil)
			if err != nil {
				t.Fatal(err)
			}
			defer store.Close()
			ds, err := wireDecide(Config{BudgetMicros: 1000}, store, nil)
			if err != nil {
				t.Fatal(err)
			}
			es := make([]ledger.Entry, size)
			for i := range es {
				es[i] = porttest.MakeEntry(t, porttest.Spec{Kind: ledger.KindExec, Exec: ledger.ExecID(fmt.Sprint(i)), Binary: "/bin/true", Container: "web", At: time.Unix(int64(i), 0)})
			}
			if err = store.Do(t.Context(), func(r port.Repos) error { return porttest.AddEntries(t.Context(), r.Entries(), es...) }); err != nil {
				t.Fatal(err)
			}
			runtime.GC()
			var before, after runtime.MemStats
			runtime.ReadMemStats(&before)
			var worst time.Duration
			start := time.Now()
			for _, e := range es {
				at := time.Now()
				ds.evaluation.Publish(e)
				worst = max(worst, time.Since(at))
			}
			elapsed := time.Since(start)
			runtime.ReadMemStats(&after)
			// The race build checks the same queue, memory, and durable counts.
			// The dedicated CI job enforces the production per-call time budget.
			if after.HeapAlloc > before.HeapAlloc+64<<20 || (!raceInstrumented && worst > time.Millisecond) {
				t.Fatalf("publication took %v, peak call %v, heap before/after %d/%d", elapsed, worst, before.HeapAlloc, after.HeapAlloc)
			}
			t.Logf("published %d in %v, slowest %v", size, elapsed, worst)
			ctx, cancel := context.WithCancel(t.Context())
			done := make(chan struct{})
			go func() { defer close(done); ds.evaluation.Run(ctx) }()
			defer func() { cancel(); <-done }()
			want := min(size, 10000)
			deadline := time.Now().Add(2 * time.Minute)
			for {
				var n, c, p, d int
				err := store.Read(t.Context(), func(r port.Repos) (err error) {
					n, c, p, d, err = r.Evaluations().Counts(t.Context(), time.Time{})
					return
				})
				if err != nil {
					t.Fatal(err)
				}
				if n == want && c == want && d == size-want && p == 0 {
					break
				}
				if time.Now().After(deadline) {
					t.Fatalf("reached %d closed %d cases %d dropped %d", n, c, p, d)
				}
				time.Sleep(30 * time.Millisecond)
			}
		})
	}
}
