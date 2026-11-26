package view

import (
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

func TestDensityNowUsesExactTrailingWallClockWindow(t *testing.T) {
	for _, span := range []time.Duration{time.Minute, 5 * time.Minute} {
		t.Run(span.String(), func(t *testing.T) {
			end := time.Date(2026, 11, 26, 12, 0, 1, 475_000_000, time.UTC)
			start := end.Add(-span)
			u := porttest.NewStore()
			ctx := t.Context()
			if err := u.Do(ctx, func(r port.Repos) error {
				for tag, at := range map[string]time.Time{"too-old": start.Add(-1), "start": start, "last": end.Add(-1), "end": end, "future": end.Add(time.Second / 4)} {
					e := porttest.MakeEntry(t, porttest.Spec{Kind: ledger.KindExec, Exec: ledger.ExecID(tag), At: at})
					if err := porttest.AddEntries(ctx, r.Entries(), e); err != nil {
						return err
					}
				}
				return nil
			}); err != nil {
				t.Fatal(err)
			}
			v := New(u)
			v.now = func() time.Time { return end }
			d, err := v.DensityNow(ctx, span, 30)
			if err != nil {
				t.Fatal(err)
			}
			if !d.Window.From.Equal(start) || !d.Window.Until.Equal(end) || d.Total != 2 || d.Buckets[0].Low != 1 || d.Buckets[29].Low != 1 {
				t.Fatalf("from %s to %s, total %d, first/last %d/%d", d.Window.From, d.Window.Until, d.Total, d.Buckets[0].Low, d.Buckets[29].Low)
			}
			v.now = func() time.Time { return end.Add(2 * span) }
			d, err = v.DensityNow(ctx, span, 30)
			if err != nil || d.Total != 0 {
				t.Fatalf("quiet window total %d: %v", d.Total, err)
			}
		})
	}
}
