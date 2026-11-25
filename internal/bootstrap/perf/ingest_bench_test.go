package perf_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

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
