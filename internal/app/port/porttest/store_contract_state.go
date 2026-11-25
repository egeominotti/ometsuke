package porttest

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

// upsertBoth upserts the processes of the given entries in order, one Do each.
func upsertBoth(t *testing.T, u port.UnitOfWork, es ...ledger.Entry) {
	for _, e := range es {
		do(t, u, func(ctx context.Context, r port.Repos) error {
			return r.Processes().Upsert(ctx, ledger.ProcessUpdates([]ledger.Entry{e}))
		})
	}
}

func checkMerged(t *testing.T, u port.UnitOfWork, exitAt time.Time) {
	t.Helper()
	do(t, u, func(ctx context.Context, r port.Repos) error {
		p, err := r.Processes().Get(ctx, "e1")
		if err != nil {
			t.Fatalf("Get: %v", err)
		}
		if p.Binary != "/bin/ls" || !p.Exited.Equal(exitAt) {
			t.Errorf("process = binary %q exited %v, want /bin/ls exited %v", p.Binary, p.Exited, exitAt)
		}
		return nil
	})
}

func upsertMergesExit(t *testing.T, u port.UnitOfWork) {
	exec := MakeEntry(t, Spec{Kind: ledger.KindExec, Exec: "e1", Binary: "/bin/ls", At: epoch})
	exit := MakeEntry(t, Spec{Kind: ledger.KindExit, Exec: "e1", At: epoch.Add(time.Second), ExitSignal: "SIGTERM"})
	upsertBoth(t, u, exec, exit)
	checkMerged(t, u, exit.At)
}

func upsertExitFirst(t *testing.T, u port.UnitOfWork) {
	exec := MakeEntry(t, Spec{Kind: ledger.KindExec, Exec: "e1", Binary: "/bin/ls", At: epoch})
	exit := MakeEntry(t, Spec{Kind: ledger.KindExit, Exec: "e1", At: epoch.Add(time.Second)})
	upsertBoth(t, u, exit, exec)
	checkMerged(t, u, exit.At)
}

func byContainer(t *testing.T, u port.UnitOfWork) {
	es := []ledger.Entry{
		MakeEntry(t, Spec{Kind: ledger.KindExec, Exec: "a", Container: "c1", At: epoch}),
		MakeEntry(t, Spec{Kind: ledger.KindExec, Exec: "b", Container: "c2", At: epoch}),
		MakeEntry(t, Spec{Kind: ledger.KindExec, Exec: "c", Container: "c1", At: epoch.Add(time.Second)}),
	}
	do(t, u, func(ctx context.Context, r port.Repos) error {
		return r.Processes().Upsert(ctx, ledger.ProcessUpdates(es))
	})
	do(t, u, func(ctx context.Context, r port.Repos) error {
		got, err := r.Processes().ByContainer(ctx, "c1")
		if err != nil {
			t.Fatalf("ByContainer: %v", err)
		}
		if len(got) != 2 {
			t.Fatalf("ByContainer(c1) = %d processes, want 2", len(got))
		}
		for _, p := range got {
			if p.Container != "c1" {
				t.Errorf("process %s is in %q, want c1", p.ExecID, p.Container)
			}
		}
		return nil
	})
}

func containersPutGet(t *testing.T, u port.UnitOfWork) {
	do(t, u, func(ctx context.Context, r port.Repos) error {
		for _, c := range []ledger.Container{
			{ID: "c1", Name: "web", Image: "nginx:1"},
			{ID: "c1", Name: "api", Image: "nginx:2"},
		} {
			if err := r.Containers().Put(ctx, c); err != nil {
				t.Fatalf("Put: %v", err)
			}
		}
		got, err := r.Containers().Get(ctx, "c1")
		if err != nil {
			t.Fatalf("Get: %v", err)
		}
		if want := (ledger.Container{ID: "c1", Name: "api", Image: "nginx:2"}); got != want {
			t.Errorf("Get = %+v, want %+v", got, want)
		}
		return nil
	})
}

func rollbackOnError(t *testing.T, u port.UnitOfWork) {
	boom := errors.New("boom")
	e := MakeEntry(t, Spec{Kind: ledger.KindExec, Exec: "e1", At: epoch})
	err := u.Do(context.Background(), func(r port.Repos) error {
		if err := r.Entries().Add(context.Background(), []ledger.Entry{e}); err != nil {
			t.Fatalf("Add: %v", err)
		}
		return boom
	})
	if !errors.Is(err, boom) {
		t.Fatalf("Do = %v, want boom", err)
	}
	if got := list(t, u, ledger.Query{}).Entries; len(got) != 0 {
		t.Fatalf("List = %v after a failed Do, want empty", ids(got))
	}
}
