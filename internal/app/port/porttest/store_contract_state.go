package porttest

import (
	"context"
	"errors"
	"slices"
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

// upsertClosesReplacedImage checks that the updates of an exec that replaced
// its parent's image close that parent through Upsert, keeping its exec
// record, and that a later sighting of the parent does not reopen it.
func upsertClosesReplacedImage(t *testing.T, u port.UnitOfWork) {
	first := MakeEntry(t, Spec{Kind: ledger.KindExec, Exec: "old", PID: 9, Binary: "/proc/self/exe", At: epoch})
	second := MakeEntry(t, Spec{Kind: ledger.KindExec, Exec: "new", Parent: "old", PID: 9, Binary: "/dev/fd/6", At: epoch.Add(time.Second)})
	second.ReplacesParent = true
	second.ParentProcess = first.Process
	exit := MakeEntry(t, Spec{Kind: ledger.KindExit, Exec: "new", Parent: "old", PID: 9, At: epoch.Add(2 * time.Second)})
	exit.ExitStatus = new(uint32(0))
	exit.ParentProcess = first.Process
	upsertBoth(t, u, first, second, exit)
	do(t, u, func(ctx context.Context, r port.Repos) error {
		old, err := r.Processes().Get(ctx, "old")
		if err != nil {
			t.Fatalf("Get: %v", err)
		}
		if !old.Exited.Equal(second.At) || old.ReplacedBy != "new" || old.ExitStatus != nil || !old.ExecSeen || old.Binary != "/proc/self/exe" {
			t.Errorf("replaced image = %+v, want the exec record closed at %v by new", old, second.At)
		}
		cur, err := r.Processes().Get(ctx, "new")
		if err != nil {
			t.Fatalf("Get: %v", err)
		}
		if !cur.Exited.Equal(exit.At) || cur.ReplacedBy != "" || !sameUint(cur.ExitStatus, exit.ExitStatus) {
			t.Errorf("new image = %+v, want exited at %v with status 0", cur, exit.At)
		}
		return nil
	})
}

// upsertKprobeOnlyContainer checks that a kprobe whose process was never
// seen to exec still records that process, inferred, so its container is
// known: listed, with a tree, and its parent on the host recorded too.
func upsertKprobeOnlyContainer(t *testing.T, u port.UnitOfWork) {
	kprobe := MakeEntry(t, Spec{Kind: ledger.KindKprobe, Exec: "k", Parent: "host-sh", PID: 7,
		Binary: "/tmp/x", Container: "k1", Hook: "tcp_connect", At: epoch})
	kprobe.ParentProcess = ledger.ProcessRef{ExecID: "host-sh", PID: 6, Binary: "/bin/sh"}
	upsertBoth(t, u, kprobe)
	do(t, u, func(ctx context.Context, r port.Repos) error {
		p, err := r.Processes().Get(ctx, "k")
		if err != nil || p.Binary != "/tmp/x" || p.Container != "k1" || p.ExecSeen || !p.Exited.IsZero() {
			t.Errorf("kprobe's process = %+v, %v, want an inferred, running /tmp/x in k1", p, err)
		}
		parent, err := r.Processes().Get(ctx, "host-sh")
		if err != nil || parent.PID != 6 || parent.Binary != "/bin/sh" || parent.Container != "" || parent.ExecSeen || !parent.Exited.IsZero() {
			t.Errorf("kprobe's parent = %+v, %v, want an inferred, running /bin/sh, PID 6, on the host", parent, err)
		}
		byc, err := r.Processes().ByContainer(ctx, "k1", 10)
		if err != nil || len(byc) != 1 || byc[0].ExecID != "k" {
			t.Errorf("ByContainer(k1) = %+v, %v, want the kprobe's process", byc, err)
		}
		cs, err := r.Containers().List(ctx)
		if err != nil || !slices.Equal(cs, []ledger.Container{{ID: "k1"}}) {
			t.Errorf("Containers().List = %+v, %v, want k1", cs, err)
		}
		return nil
	})
}

// byContainer checks that ByContainer keeps to the container and, within
// the limit, returns the most recently started processes, newest first, ties
// by exec ID descending, and an unknown start counts as the oldest.
func byContainer(t *testing.T, u port.UnitOfWork) {
	es := []ledger.Entry{
		MakeEntry(t, Spec{Kind: ledger.KindExec, Exec: "a", Container: "c1", At: epoch}),
		MakeEntry(t, Spec{Kind: ledger.KindExec, Exec: "b", Container: "c2", At: epoch}),
		MakeEntry(t, Spec{Kind: ledger.KindExec, Exec: "c", Container: "c1", At: epoch.Add(time.Second)}),
		MakeEntry(t, Spec{Kind: ledger.KindExec, Exec: "d", Container: "c1", At: epoch.Add(time.Second)}),
	}
	unstarted := ledger.Process{ExecID: "e", Container: "c1"}
	do(t, u, func(ctx context.Context, r port.Repos) error {
		return r.Processes().Upsert(ctx, append(ledger.ProcessUpdates(es), unstarted))
	})
	for _, c := range []struct {
		limit int
		want  []ledger.ExecID
	}{
		{10, []ledger.ExecID{"d", "c", "a", "e"}},
		{2, []ledger.ExecID{"d", "c"}},
	} {
		do(t, u, func(ctx context.Context, r port.Repos) error {
			got, err := r.Processes().ByContainer(ctx, "c1", c.limit)
			if err != nil {
				t.Fatalf("ByContainer: %v", err)
			}
			var ids []ledger.ExecID
			for _, p := range got {
				ids = append(ids, p.ExecID)
			}
			if !slices.Equal(ids, c.want) {
				t.Errorf("ByContainer(c1, %d) = %v, want %v", c.limit, ids, c.want)
			}
			return nil
		})
	}
	err := u.Do(context.Background(), func(r port.Repos) error {
		_, err := r.Processes().ByContainer(context.Background(), "c1", 0)
		return err
	})
	if !errors.Is(err, errs.ErrInvalid) {
		t.Errorf("ByContainer with limit 0 = %v, want ErrInvalid", err)
	}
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
		if _, err := r.Entries().Add(ctx, kept); err != nil {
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
		if _, err := r.Entries().Add(ctx, lost); err != nil {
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
