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
