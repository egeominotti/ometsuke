package sqlite

import (
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

func benchmarkStore(b *testing.B) *Store {
	b.Helper()
	store, err := Open(filepath.Join(b.TempDir(), "ledger.db"), nil)
	if err != nil {
		b.Fatal(err)
	}
	b.Cleanup(func() { store.Close() })
	return store
}

func BenchmarkLedgerPageDepth(b *testing.B) {
	store := benchmarkStore(b)
	// Equal timestamps every five rows exercise the ID tie-break at each cursor.
	_, err := store.db.ExecContext(b.Context(), `WITH RECURSIVE seq(n) AS
		(VALUES(1) UNION ALL SELECT n+1 FROM seq WHERE n<300000)
		INSERT INTO entries (`+entryColumns+`) SELECT printf('%012d',n),0,n/5,'lab','exec',
		'p','',1,1,'/bin/client','','',0,0,'','[]','','[]','','[]','','',NULL,NULL,0 FROM seq`)
	if err != nil {
		b.Fatal(err)
	}
	for _, position := range []int{299000, 150000, 1000} {
		b.Run(fmt.Sprintf("cursor-%d", position), func(b *testing.B) {
			q := ledger.Query{Limit: 100, Before: &ledger.Cursor{
				At: time.Unix(0, int64(position/5)), ID: ledger.EntryID(fmt.Sprintf("%012d", position)),
			}}
			want := ledger.EntryID(fmt.Sprintf("%012d", position-1))
			read := func(r port.Repos) error {
				page, err := r.Entries().List(b.Context(), q)
				if err == nil && (len(page.Entries) != 100 || page.Entries[0].ID != want) {
					b.Fatalf("expected 100 entries starting at %s", want)
				}
				return err
			}
			for b.Loop() {
				if err := store.Read(b.Context(), read); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkProcessObservationBatch(b *testing.B) {
	store := benchmarkStore(b)
	for _, distinct := range []int{5, 500} {
		b.Run(fmt.Sprintf("%d-processes", distinct), func(b *testing.B) {
			updates := make([]ledger.Process, 500)
			for i := range updates {
				updates[i] = ledger.Process{ExecID: ledger.ExecID(fmt.Sprint(i % distinct)), Binary: "/bin/client", PID: uint32(i%distinct + 1)}
			}
			write := func(r port.Repos) error { return r.Processes().Upsert(b.Context(), updates) }
			if err := store.Do(b.Context(), write); err != nil {
				b.Fatal(err)
			}
			b.ReportAllocs()
			for b.Loop() {
				if err := store.Do(b.Context(), write); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
