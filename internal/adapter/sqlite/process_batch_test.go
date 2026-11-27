package sqlite

import (
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

func TestProcessBatchWritesEachObservedExecOnce(t *testing.T) {
	store := openInternal(t)
	ctx := t.Context()
	err := store.Do(ctx, func(r port.Repos) error {
		processes := r.Processes()
		if err := processes.Upsert(ctx, []ledger.Process{{ExecID: "a", Cwd: "/original"}}); err != nil {
			return err
		}
		changes := func() int {
			var count int
			if err := r.(repos).tx.QueryRowContext(ctx, "SELECT total_changes()").Scan(&count); err != nil {
				t.Fatal(err)
			}
			return count
		}
		before := changes()
		exit := time.Unix(20, 0).UTC()
		updates := []ledger.Process{
			{ExecID: "a", Binary: "/inferred", Cwd: "/later"},
			{ExecID: "b", Binary: "/other"},
			{ExecID: "a", Binary: "/observed", ExecSeen: true},
			{ExecID: "b", PID: 41},
			{ExecID: "a", Exited: exit},
		}
		if err := processes.Upsert(ctx, updates); err != nil {
			return err
		}
		if written := changes() - before; written != 2 {
			t.Errorf("batch wrote %d rows for two distinct processes", written)
		}
		a, err := processes.Get(ctx, "a")
		if err != nil {
			return err
		}
		if a.Binary != "/observed" || a.Cwd != "/original" || !a.Exited.Equal(exit) || !a.ExecSeen {
			t.Errorf("first process lost its history: %+v", a)
		}
		b, err := processes.Get(ctx, "b")
		if err == nil && (b.Binary != "/other" || b.PID != 41) {
			t.Errorf("second process lost an observation: %+v", b)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}
