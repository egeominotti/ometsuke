package porttest

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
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

func checkMerged(t *testing.T, u port.UnitOfWork, exitAt time.Time, signal string) {
	t.Helper()
	do(t, u, func(ctx context.Context, r port.Repos) error {
		p, err := r.Processes().Get(ctx, "e1")
		if err != nil {
			t.Fatalf("Get: %v", err)
		}
		if p.Binary != "/bin/ls" || !p.Exited.Equal(exitAt) || p.ExitSignal != signal {
			t.Errorf("process = binary %q exited %v signal %q, want /bin/ls exited %v signal %q",
				p.Binary, p.Exited, p.ExitSignal, exitAt, signal)
		}
		return nil
	})
}

func upsertMergesExit(t *testing.T, u port.UnitOfWork) {
	exec := MakeEntry(t, Spec{Kind: ledger.KindExec, Exec: "e1", Binary: "/bin/ls", At: epoch})
	exit := MakeEntry(t, Spec{Kind: ledger.KindExit, Exec: "e1", At: epoch.Add(time.Second), ExitSignal: "SIGTERM"})
	upsertBoth(t, u, exec, exit)
	checkMerged(t, u, exit.At, "SIGTERM")
}

func upsertExitFirst(t *testing.T, u port.UnitOfWork) {
	exec := MakeEntry(t, Spec{Kind: ledger.KindExec, Exec: "e1", Binary: "/bin/ls", At: epoch})
	exit := MakeEntry(t, Spec{Kind: ledger.KindExit, Exec: "e1", At: epoch.Add(time.Second), ExitSignal: "SIGTERM"})
	upsertBoth(t, u, exit, exec)
	checkMerged(t, u, exit.At, "SIGTERM")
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
		return nil
	})
	do(t, u, func(ctx context.Context, r port.Repos) error {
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
	kept := MakeEntry(t, Spec{Kind: ledger.KindExec, Exec: "kept", Binary: "/bin/kept", Container: "ck", At: epoch})
	do(t, u, func(ctx context.Context, r port.Repos) error {
		if err := r.Entries().Add(ctx, []ledger.Entry{kept}); err != nil {
			return err
		}
		if err := r.Processes().Upsert(ctx, ledger.ProcessUpdates([]ledger.Entry{kept})); err != nil {
			return err
		}
		return r.Containers().Put(ctx, ledger.Container{ID: "ck", Name: "kept", Image: "img"})
	})

	boom := errors.New("boom")
	lost := MakeEntry(t, Spec{Kind: ledger.KindExec, Exec: "lost", Container: "cl", At: epoch.Add(time.Second)})
	err := u.Do(context.Background(), func(r port.Repos) error {
		ctx := context.Background()
		if err := r.Entries().Add(ctx, []ledger.Entry{lost}); err != nil {
			t.Fatalf("Add: %v", err)
		}
		if err := r.Processes().Upsert(ctx, ledger.ProcessUpdates([]ledger.Entry{lost})); err != nil {
			t.Fatalf("Upsert: %v", err)
		}
		if err := r.Containers().Put(ctx, ledger.Container{ID: "cl", Name: "lost"}); err != nil {
			t.Fatalf("Put: %v", err)
		}
		return boom
	})
	if !errors.Is(err, boom) {
		t.Fatalf("Do = %v, want boom", err)
	}

	if got := list(t, u, ledger.Query{}).Entries; len(got) != 1 || got[0].ID != kept.ID {
		t.Fatalf("List = %v after a failed Do, want just the committed %s", ids(got), kept.ID)
	}
	do(t, u, func(ctx context.Context, r port.Repos) error {
		if _, err := r.Processes().Get(ctx, "lost"); !errors.Is(err, errs.ErrNotFound) {
			t.Errorf("rolled-back process: Get = %v, want ErrNotFound", err)
		}
		if _, err := r.Containers().Get(ctx, "cl"); !errors.Is(err, errs.ErrNotFound) {
			t.Errorf("rolled-back container: Get = %v, want ErrNotFound", err)
		}
		if p, err := r.Processes().Get(ctx, "kept"); err != nil || p.Binary != "/bin/kept" {
			t.Errorf("committed process = %+v, %v, want binary /bin/kept", p, err)
		}
		if c, err := r.Containers().Get(ctx, "ck"); err != nil || c.Name != "kept" {
			t.Errorf("committed container = %+v, %v, want name kept", c, err)
		}
		return nil
	})
}
