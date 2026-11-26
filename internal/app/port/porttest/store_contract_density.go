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

func densityWindow(t *testing.T) ledger.DensityWindow {
	t.Helper()
	w, err := ledger.NewDensityWindow(epoch, 0, 0) // 11:45:30 to 12:00:30 in 30 steps
	if err != nil {
		t.Fatalf("NewDensityWindow: %v", err)
	}
	return w
}

func density(t *testing.T, u port.UnitOfWork, w ledger.DensityWindow) ledger.Density {
	t.Helper()
	var d ledger.Density
	do(t, u, func(ctx context.Context, r port.Repos) (err error) {
		d, err = r.Entries().Density(ctx, w)
		return err
	})
	return d
}

func sev(name string) []string { return []string{"severity:" + name} }

func densityCountsBySeverity(t *testing.T, u port.UnitOfWork) {
	w := densityWindow(t)
	es := []ledger.Entry{
		MakeEntry(t, Spec{Kind: ledger.KindExec, Exec: "l1", At: epoch}),
		MakeEntry(t, Spec{Kind: ledger.KindExec, Exec: "l2", At: epoch.Add(time.Second)}),
		MakeEntry(t, Spec{Kind: ledger.KindExec, Exec: "l3", At: epoch.Add(29*time.Second + 999*time.Millisecond)}),
		MakeEntry(t, Spec{Kind: ledger.KindKprobe, Exec: "c1", Hook: "h", Tags: sev("critical"), At: epoch.Add(2 * time.Second)}),
		MakeEntry(t, Spec{Kind: ledger.KindKprobe, Exec: "m1", Hook: "h", Tags: sev("medium"), At: epoch.Add(-10 * time.Second)}),
		MakeEntry(t, Spec{Kind: ledger.KindExec, Exec: "after", At: w.Until}),
		MakeEntry(t, Spec{Kind: ledger.KindExec, Exec: "before", At: w.From.Add(-time.Millisecond)}),
	}
	do(t, u, func(ctx context.Context, r port.Repos) error { return AddEntries(ctx, r.Entries(), es...) })

	d := density(t, u, w)
	if d.Total != 5 || len(d.Buckets) != w.Buckets {
		t.Fatalf("Total = %d over %d buckets, want 5 over %d", d.Total, len(d.Buckets), w.Buckets)
	}
	for i, b := range d.Buckets {
		want := ledger.DensityBucket{Start: w.From.Add(time.Duration(i) * w.Step)}
		switch i {
		case 28:
			want.Medium = 1
		case 29:
			want.Low, want.Critical = 3, 1
		}
		if !b.Start.Equal(want.Start) || b.Low != want.Low || b.Medium != want.Medium || b.High != want.High || b.Critical != want.Critical {
			t.Errorf("bucket %d = %+v, want %+v", i, b, want)
		}
	}
}

func densityOfEmptyStore(t *testing.T, u port.UnitOfWork) {
	w := densityWindow(t)
	d := density(t, u, w)
	if d.Total != 0 || len(d.Buckets) != w.Buckets {
		t.Fatalf("Total = %d over %d buckets, want 0 over %d", d.Total, len(d.Buckets), w.Buckets)
	}
	for i, b := range d.Buckets {
		if !b.Start.Equal(w.From.Add(time.Duration(i)*w.Step)) || b.Low+b.Medium+b.High+b.Critical != 0 {
			t.Errorf("bucket %d = %+v, want an empty bucket starting at %v", i, b, w.From.Add(time.Duration(i)*w.Step))
		}
	}
}

func densityRejectsEmptyWindow(t *testing.T, u port.UnitOfWork) {
	err := u.Do(context.Background(), func(r port.Repos) error {
		_, err := r.Entries().Density(context.Background(), ledger.DensityWindow{})
		return err
	})
	if !errors.Is(err, errs.ErrInvalid) {
		t.Errorf("Density of a zero window = %v, want ErrInvalid", err)
	}
}

// containersList checks that List returns every container ID carried by a
// process or a stored container, named ones first by name, then the unnamed
// by ID, and never the empty ID.
func containersList(t *testing.T, u port.UnitOfWork) {
	upsertBoth(t, u,
		MakeEntry(t, Spec{Kind: ledger.KindExec, Exec: "p1", Container: "b1", At: epoch}),
		MakeEntry(t, Spec{Kind: ledger.KindExec, Exec: "p2", Container: "a2", At: epoch}),
		MakeEntry(t, Spec{Kind: ledger.KindExec, Exec: "p3", At: epoch}),
	)
	do(t, u, func(ctx context.Context, r port.Repos) error {
		for _, c := range []ledger.Container{{ID: "b1", Name: "zeta"}, {ID: "c3", Name: "alpha"}} {
			if err := r.Containers().Put(ctx, c); err != nil {
				return err
			}
		}
		return nil
	})
	var got []ledger.Container
	do(t, u, func(ctx context.Context, r port.Repos) (err error) {
		got, err = r.Containers().List(ctx)
		return err
	})
	want := []ledger.Container{{ID: "c3", Name: "alpha"}, {ID: "b1", Name: "zeta"}, {ID: "a2"}}
	if !slices.Equal(got, want) {
		t.Errorf("List = %+v, want %+v", got, want)
	}
}

func densityTrailingBoundaries(t *testing.T, u port.UnitOfWork) {
	end := epoch.Add(1475 * time.Millisecond)
	w, err := ledger.NewLiveDensityWindow(end, 5*time.Minute, 30)
	if err != nil {
		t.Fatal(err)
	}
	for id, at := range map[string]time.Time{
		"old": w.From.Add(-1), "first": w.From, "middle": w.From.Add(3 * w.Step),
		"last": w.Until.Add(-1), "future": w.Until,
	} {
		e := MakeEntry(t, Spec{Kind: ledger.KindExec, Exec: ledger.ExecID(id), At: at})
		do(t, u, func(ctx context.Context, r port.Repos) error { return AddEntries(ctx, r.Entries(), e) })
	}
	d := density(t, u, w)
	if d.Total != 3 || d.Buckets[0].Low != 1 || d.Buckets[3].Low != 1 || d.Buckets[29].Low != 1 {
		t.Fatalf("unaligned window buckets: %+v", d)
	}
}
