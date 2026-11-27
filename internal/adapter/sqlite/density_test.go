package sqlite

import (
	"database/sql"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

func TestDensityRollupMatchesExactCounts(t *testing.T) {
	s := openInternal(t)
	ctx := t.Context()
	base := time.Date(2026, 11, 25, 10, 0, 0, 0, time.UTC)

	offsets := []struct {
		off time.Duration
		sev []string
	}{
		{0, nil},
		{15 * time.Second, []string{"severity:medium"}},
		{29*time.Second + 999*time.Millisecond, []string{"severity:high"}},
		{30 * time.Second, []string{"severity:critical"}},
		{47*time.Second + 500*time.Millisecond, nil},
		{2*time.Minute + 12*time.Second, []string{"severity:high"}},
		{11*time.Minute + 59*time.Second, []string{"severity:medium"}},
		{12*time.Minute + 1*time.Second, []string{"severity:critical"}},
		{3*time.Hour + 27*time.Minute + 41*time.Second, []string{"severity:high"}},
	}

	var stored []ledger.Entry
	if err := s.Do(ctx, func(r port.Repos) error {
		for i, tc := range offsets {
			e := porttest.MakeEntry(t, porttest.Spec{
				Kind: ledger.KindExec, Exec: ledger.ExecID("e" + string(rune('a'+i))),
				Binary: "/bin/true", At: base.Add(tc.off), Tags: tc.sev,
			})
			ok, err := r.Entries().Add(ctx, e)
			if err != nil || !ok {
				t.Fatalf("Add %d: ok=%v err=%v", i, ok, err)
			}
			// Duplicate insert must not inflate the rollup count.
			dup, err := r.Entries().Add(ctx, e)
			if err != nil || dup {
				t.Fatalf("duplicate Add %d: ok=%v err=%v", i, dup, err)
			}
			stored = append(stored, e)
		}
		// Read-your-own-writes inside the same Do transaction before commit.
		w := ledger.DensityWindow{From: base, Until: base.Add(15 * time.Minute), Step: 30 * time.Second, Buckets: 30}
		got, err := r.Entries().Density(ctx, w)
		if err != nil {
			return err
		}
		want := expectedDensity(w, stored)
		assertDensityEqual(t, "uncommitted-aligned", got, want)
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	windows := []struct {
		name string
		w    ledger.DensityWindow
	}{
		{"aligned-15m-30s", ledger.DensityWindow{From: base, Until: base.Add(15 * time.Minute), Step: 30 * time.Second, Buckets: 30}},
		{"aligned-24h-12m", ledger.DensityWindow{From: base, Until: base.Add(24 * time.Hour), Step: 12 * time.Minute, Buckets: 120}},
		{"unaligned-24h-12m", ledger.DensityWindow{From: base.Add(17*time.Second + 300*time.Millisecond), Until: base.Add(24*time.Hour + 17*time.Second + 300*time.Millisecond), Step: 12 * time.Minute, Buckets: 120}},
		{"unaligned-1h-1m", ledger.DensityWindow{From: base.Add(43*time.Second + 100*time.Millisecond), Until: base.Add(time.Hour + 43*time.Second + 100*time.Millisecond), Step: time.Minute, Buckets: 60}},
		{"unaligned-15m-30s", ledger.DensityWindow{From: base.Add(11 * time.Second), Until: base.Add(15*time.Minute + 11*time.Second), Step: 30 * time.Second, Buckets: 30}},
		{"subslot-1m-1s", ledger.DensityWindow{From: base, Until: base.Add(time.Minute), Step: time.Second, Buckets: 60}},
	}
	if err := s.Read(ctx, func(r port.Repos) error {
		for _, tc := range windows {
			got, err := r.Entries().Density(ctx, tc.w)
			if err != nil {
				return err
			}
			assertDensityEqual(t, tc.name, got, expectedDensity(tc.w, stored))
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

func TestMigration20BackfillsDensityRollup(t *testing.T) {
	all, err := loadMigrations(migrationFiles)
	if err != nil {
		t.Fatal(err)
	}
	ctx := t.Context()
	path := filepath.Join(t.TempDir(), "ometsuke.db")
	db, err := sql.Open("sqlite", dsn(path, writerPragmas))
	if err != nil {
		t.Fatal(err)
	}
	if err := migrate(ctx, db, all[:19]); err != nil {
		t.Fatal(err)
	}
	base := time.Date(2026, 11, 25, 10, 0, 0, 0, time.UTC)
	if _, err := db.ExecContext(ctx, `INSERT INTO entries (`+entryColumns+`) VALUES
		('e1', 3, ?, 'n', 'exec', 'p1', '', 1, 0, '/bin/sh', '', '', 0, 0, '', '[]', '', '[]', '', '[]', '', '', NULL, NULL, 0),
		('e2', 1, ?, 'n', 'exec', 'p2', '', 2, 0, '/bin/sh', '', '', 0, 0, '', '[]', '', '[]', '', '[]', '', '', NULL, NULL, 0)`,
		base.Add(5*time.Second).UnixNano(), base.Add(35*time.Second).UnixNano()); err != nil {
		t.Fatal(err)
	}
	db.Close()

	s, err := Open(path, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err := s.Read(ctx, func(r port.Repos) error {
		w := ledger.DensityWindow{From: base, Until: base.Add(15 * time.Minute), Step: 30 * time.Second, Buckets: 30}
		got, err := r.Entries().Density(ctx, w)
		if err != nil {
			return err
		}
		if got.Total != 2 || got.Buckets[0].High != 1 || got.Buckets[1].Low != 1 {
			t.Fatalf("backfilled density = %+v, want total=2, b0.High=1, b1.Low=1", got)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

func TestDensityAndPeerQueryPlans(t *testing.T) {
	got := plan(t, selectDensityRollup, 0, 100)
	if strings.Contains(got, "TEMP B-TREE") || !strings.Contains(got, "entry_density_30s") {
		t.Fatalf("rollup plan = %q", got)
	}
	peer := plan(t, "SELECT "+entryColumns+" FROM entries WHERE node=? AND proc_exec_id=? AND proc_binary=? AND (proc_binary GLOB '/tmp/*' OR proc_binary GLOB '/var/tmp/*' OR proc_binary GLOB '/dev/shm/*') AND kind='kprobe' AND hook='tcp_connect' AND at>? ORDER BY at DESC,id DESC", "n", "e", "/tmp/x", int64(1))
	if !strings.Contains(peer, "entries_signal_peer") || strings.Contains(peer, "TEMP B-TREE") {
		t.Fatalf("alert peer plan = %q", peer)
	}
}

func expectedDensity(w ledger.DensityWindow, es []ledger.Entry) ledger.Density {
	d := ledger.NewDensity(w)
	for _, e := range es {
		d.Add(e.At, e.Severity, 1)
	}
	return d
}

func assertDensityEqual(t *testing.T, name string, got, want ledger.Density) {
	t.Helper()
	if got.Total != want.Total || len(got.Buckets) != len(want.Buckets) {
		t.Fatalf("%s: total=%d/%d buckets=%d/%d", name, got.Total, want.Total, len(got.Buckets), len(want.Buckets))
	}
	for i := range want.Buckets {
		if got.Buckets[i] != want.Buckets[i] {
			t.Fatalf("%s bucket %d: got %+v, want %+v", name, i, got.Buckets[i], want.Buckets[i])
		}
	}
}
