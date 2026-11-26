package porttest

import (
	"context"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/health"
)

// lossCases are the contract's cases for the LossRepository.
var lossCases = []struct {
	name string
	run  func(*testing.T, port.UnitOfWork)
}{
	{"LossSinceOldestFirst", lossSinceOldestFirst},
	{"LossSinceOfAnEmptyStore", lossSinceOfAnEmptyStore},
	{"LossAddInsideReadFails", lossAddInsideReadFails},
	{"LossRollsBack", lossRollsBack},
	{"LossTotalsByStage", lossTotalsByStage},
	{"LossTotalsAreExactAndSaturate", lossTotalsAreExactAndSaturate},
	{"LossPruneDropsTheOlder", lossPruneDropsTheOlder},
	{"LossPruneInsideReadFails", lossPruneInsideReadFails},
}

func lossTotalsAreExactAndSaturate(t *testing.T, u port.UnitOfWork) {
	last := lossBase.Add(time.Second)
	addLosses(t, u,
		health.LossEvent{At: lossBase, Stage: health.StageRingBuffer, Lost: 9_007_199_254_740_987},
		health.LossEvent{At: last, Stage: health.StageRingBuffer, Lost: 2},
		health.LossEvent{At: lossBase, Stage: health.StageLedger, Lost: 9_223_372_036_854_775_807},
		health.LossEvent{At: last, Stage: health.StageLedger, Lost: 5},
	)
	got := lossTotals(t, u, lossBase, time.Time{})
	want := map[health.Stage]uint64{health.StageRingBuffer: 9_007_199_254_740_989, health.StageLedger: 9_007_199_254_740_991}
	for _, g := range got {
		if g.Lost != want[g.Stage] || !g.Last.Equal(last) {
			t.Errorf("total = %+v, want %d at %v", g, want[g.Stage], last)
		}
		delete(want, g.Stage)
	}
	if len(want) != 0 {
		t.Errorf("missing stage totals: %v", want)
	}
}

// lossSince reads the events since from in a Read.
func lossSince(t *testing.T, u port.UnitOfWork, from time.Time) []health.LossEvent {
	t.Helper()
	ctx := context.Background()
	var es []health.LossEvent
	if err := u.Read(ctx, func(r port.Repos) (err error) {
		es, err = r.Loss().Since(ctx, from)
		return err
	}); err != nil {
		t.Fatalf("Since: %v", err)
	}
	return es
}

var lossBase = time.Date(2026, 11, 25, 13, 41, 0, 0, time.UTC)

func lossSinceOldestFirst(t *testing.T, u port.UnitOfWork) {
	added := []health.LossEvent{
		{At: lossBase.Add(30 * time.Second), Stage: health.StageLedger, Lost: 1},
		{At: lossBase, Stage: health.StageRingBuffer, Lost: 3},
		{At: lossBase.Add(15 * time.Second), Stage: health.StageAgentQueue, Lost: 2},
		{At: lossBase.Add(15 * time.Second), Stage: health.StageStream, Lost: 4},
		{At: lossBase.Add(-time.Second), Stage: health.StageRingBuffer, Lost: 9},
	}
	do(t, u, func(ctx context.Context, r port.Repos) error {
		for _, e := range added {
			if err := r.Loss().Add(ctx, e); err != nil {
				return err
			}
		}
		return nil
	})
	got := lossSince(t, u, lossBase)
	want := []health.LossEvent{added[1], added[2], added[3], added[0]}
	if len(got) != len(want) {
		t.Fatalf("Since = %+v, want %+v", got, want)
	}
	for i := range want {
		if !got[i].At.Equal(want[i].At) || got[i].Stage != want[i].Stage || got[i].Lost != want[i].Lost {
			t.Errorf("event %d = %+v, want %+v", i, got[i], want[i])
		}
	}
}

func lossSinceOfAnEmptyStore(t *testing.T, u port.UnitOfWork) {
	if got := lossSince(t, u, time.Time{}); len(got) != 0 {
		t.Errorf("Since of an empty store = %+v", got)
	}
}

func lossAddInsideReadFails(t *testing.T, u port.UnitOfWork) {
	ctx := context.Background()
	err := u.Read(ctx, func(r port.Repos) error {
		return r.Loss().Add(ctx, health.LossEvent{At: lossBase, Stage: health.StageLedger, Lost: 1})
	})
	if err == nil {
		t.Fatal("an Add inside a Read succeeded")
	}
	if got := lossSince(t, u, time.Time{}); len(got) != 0 {
		t.Errorf("the Add inside a Read was kept: %+v", got)
	}
}

func lossRollsBack(t *testing.T, u port.UnitOfWork) {
	ctx := context.Background()
	_ = u.Do(ctx, func(r port.Repos) error {
		if err := r.Loss().Add(ctx, health.LossEvent{At: lossBase, Stage: health.StageLedger, Lost: 1}); err != nil {
			return err
		}
		return context.Canceled
	})
	if got := lossSince(t, u, time.Time{}); len(got) != 0 {
		t.Errorf("a failed Do kept %+v", got)
	}
}

// lossTotals reads the totals since from in a Read.
func lossTotals(t *testing.T, u port.UnitOfWork, from, until time.Time) []health.LossTotal {
	t.Helper()
	ctx := context.Background()
	var ts []health.LossTotal
	if err := u.Read(ctx, func(r port.Repos) (err error) {
		ts, err = r.Loss().Totals(ctx, from, until)
		return err
	}); err != nil {
		t.Fatalf("Totals: %v", err)
	}
	return ts
}

func addLosses(t *testing.T, u port.UnitOfWork, es ...health.LossEvent) {
	t.Helper()
	do(t, u, func(ctx context.Context, r port.Repos) error {
		for _, e := range es {
			if err := r.Loss().Add(ctx, e); err != nil {
				return err
			}
		}
		return nil
	})
}

func lossTotalsByStage(t *testing.T, u port.UnitOfWork) {
	addLosses(t, u,
		health.LossEvent{At: lossBase.Add(-time.Second), Stage: health.StageRingBuffer, Lost: 100},
		health.LossEvent{At: lossBase, Stage: health.StageRingBuffer, Lost: 3},
		health.LossEvent{At: lossBase.Add(30 * time.Second), Stage: health.StageRingBuffer, Lost: 2},
		health.LossEvent{At: lossBase.Add(15 * time.Second), Stage: health.StageLedger, Lost: 1},
	)
	got := lossTotals(t, u, lossBase, time.Time{})
	want := []health.LossTotal{
		{Stage: health.StageRingBuffer, Lost: 5, Last: lossBase.Add(30 * time.Second)},
		{Stage: health.StageLedger, Lost: 1, Last: lossBase.Add(15 * time.Second)},
	}
	if len(got) != len(want) {
		t.Fatalf("Totals = %+v, want %+v", got, want)
	}
	for _, w := range want {
		found := false
		for _, g := range got {
			if g.Stage == w.Stage {
				found = true
				if g.Lost != w.Lost || !g.Last.Equal(w.Last) {
					t.Errorf("total of %s = %+v, want %+v", w.Stage, g, w)
				}
			}
		}
		if !found {
			t.Errorf("no total of %s in %+v", w.Stage, got)
		}
	}
	if got := lossTotals(t, u, lossBase.Add(time.Hour), time.Time{}); len(got) != 0 {
		t.Errorf("Totals after every loss = %+v, want none", got)
	}
	upper := lossBase.Add(15 * time.Second)
	if got := lossTotals(t, u, lossBase, upper); len(got) != 1 || got[0] != (health.LossTotal{Stage: health.StageRingBuffer, Lost: 3, Last: lossBase}) {
		t.Errorf("Totals before %v = %+v, want just the first ring-buffer loss", upper, got)
	}
}

func lossPruneDropsTheOlder(t *testing.T, u port.UnitOfWork) {
	addLosses(t, u,
		health.LossEvent{At: lossBase.Add(-time.Hour), Stage: health.StageRingBuffer, Lost: 1},
		health.LossEvent{At: lossBase.Add(-time.Nanosecond), Stage: health.StageAgentQueue, Lost: 2},
		health.LossEvent{At: lossBase, Stage: health.StageLedger, Lost: 3},
	)
	var n int
	do(t, u, func(ctx context.Context, r port.Repos) (err error) {
		n, err = r.Loss().Prune(ctx, lossBase)
		return err
	})
	got := lossSince(t, u, time.Time{})
	if n != 2 || len(got) != 1 || got[0].Stage != health.StageLedger {
		t.Fatalf("Prune removed %d and kept %+v, want 2 removed and the loss at the bound kept", n, got)
	}
}

func lossPruneInsideReadFails(t *testing.T, u port.UnitOfWork) {
	addLosses(t, u, health.LossEvent{At: lossBase, Stage: health.StageLedger, Lost: 3})
	ctx := context.Background()
	if err := u.Read(ctx, func(r port.Repos) error { _, err := r.Loss().Prune(ctx, lossBase.Add(time.Hour)); return err }); err == nil {
		t.Fatal("a Prune inside a Read succeeded")
	}
	if got := lossSince(t, u, time.Time{}); len(got) != 1 {
		t.Errorf("the Prune inside a Read was kept: %+v", got)
	}
}
