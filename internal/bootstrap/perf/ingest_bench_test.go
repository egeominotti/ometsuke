package perf_test

import (
	"context"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/replay/replaytest"
)

// BenchmarkIngest replays a recording into a new SQLite ledger in a temporary
// directory, the whole path from the file to committed rows, and reports
// stored events per second. Each iteration starts from an empty database.
func BenchmarkIngest(b *testing.B) {
	cases := []struct {
		name string
		path func(testing.TB) string
	}{
		{"lab", func(tb testing.TB) string { return replaytest.RepoFile(tb, replaytest.LabRecording) }},
		{"synthetic-50k", func(tb testing.TB) string { return synthetic(tb, 50_000) }},
		{"synthetic-300k", func(tb testing.TB) string { return synthetic(tb, largeLines) }},
	}
	if p := os.Getenv("OMETSUKE_BENCH_RECORDING"); p != "" {
		cases = append(cases, struct {
			name string
			path func(testing.TB) string
		}{"recording", func(testing.TB) string { return p }})
	}
	for _, c := range cases {
		b.Run(c.name, func(b *testing.B) {
			rec := c.path(b)
			b.ReportAllocs()
			stored, i := 0, 0
			dir := b.TempDir()
			for b.Loop() {
				i++
				db := filepath.Join(dir, "ingest.db")
				stored += ingestFile(b, context.Background(), rec, db)
				for _, f := range []string{db, db + "-wal", db + "-shm"} {
					os.Remove(f)
				}
			}
			b.ReportMetric(float64(stored)/b.Elapsed().Seconds(), "events/s")
			b.ReportMetric(float64(stored)/float64(i), "events/op")
		})
	}
}

// BenchmarkIngestUnderReaders ingests the large synthetic recording into a
// new ledger while 8 viewers read through the API without a pause, and
// reports stored events per second and the largest the -wal file grew.
func BenchmarkIngestUnderReaders(b *testing.B) {
	rec := synthetic(b, largeLines)
	b.ReportAllocs()
	stored := 0
	var maxWAL int64
	for b.Loop() {
		db := filepath.Join(b.TempDir(), "readers.db")
		store := openStore(b, db)
		h := api(store)
		var stop atomic.Bool
		var wg sync.WaitGroup
		for range 8 {
			wg.Go(func() {
				for !stop.Load() {
					get(b, h, "/api/v1/entries")
				}
			})
		}
		wg.Go(func() {
			for !stop.Load() {
				if fi, err := os.Stat(db + "-wal"); err == nil {
					maxWAL = max(maxWAL, fi.Size())
				}
				time.Sleep(time.Millisecond)
			}
		})
		stored += ingestInto(b, context.Background(), rec, store)
		stop.Store(true)
		wg.Wait()
	}
	b.ReportMetric(float64(stored)/b.Elapsed().Seconds(), "events/s")
	b.ReportMetric(float64(maxWAL)/(1<<20), "wal-max-MB")
}
