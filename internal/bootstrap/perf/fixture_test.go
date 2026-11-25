package perf_test

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/httpapi"
	"github.com/egeominotti/ometsuke/internal/adapter/replay"
	"github.com/egeominotti/ometsuke/internal/adapter/replay/replaytest"
	"github.com/egeominotti/ometsuke/internal/adapter/sqlite"
	"github.com/egeominotti/ometsuke/internal/app/ingest"
	"github.com/egeominotti/ometsuke/internal/app/live"
	"github.com/egeominotti/ometsuke/internal/app/view"
)

// largeLines is the size of the large synthetic recording and ledger.
const largeLines = 300_000

var (
	discard = slog.New(slog.DiscardHandler)
	// scratch holds what the benchmarks of one run share: the synthetic
	// recordings and the large ledger, each built once.
	scratch string
	built   sync.Map // name -> *lazy
)

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "ometsuke-perf-")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	scratch = dir
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

type lazy struct {
	once sync.Once
	path string
}

// shared builds the file named name in scratch once per run with build.
func shared(tb testing.TB, name string, build func(path string)) string {
	tb.Helper()
	l, _ := built.LoadOrStore(name, &lazy{})
	lz := l.(*lazy)
	lz.once.Do(func() {
		path := filepath.Join(scratch, name)
		build(path)
		lz.path = path
	})
	if lz.path == "" {
		tb.Fatalf("building %s failed in an earlier benchmark", name)
	}
	return lz.path
}

// synthetic returns a synthetic recording of n lines.
func synthetic(tb testing.TB, n int) string {
	dir := shared(tb, fmt.Sprintf("synthetic-%d", n), func(path string) {
		if err := os.MkdirAll(path, 0o700); err != nil {
			tb.Fatal(err)
		}
		replaytest.WriteSynthetic(tb, path, n)
	})
	return filepath.Join(dir, fmt.Sprintf("synthetic-%d.jsonl", n))
}

// largeLedger returns the path of a database that holds the large synthetic
// recording.
func largeLedger(tb testing.TB) string {
	rec := synthetic(tb, largeLines)
	return shared(tb, "large.db", func(path string) {
		if n := ingestFile(tb, context.Background(), rec, path); n < largeLines {
			tb.Fatalf("large ledger holds %d entries, want %d", n, largeLines)
		}
	})
}

// ingestFile replays the recording into the database at dbPath as fast as
// possible, the way the binary does, and returns how many entries it stored.
func ingestFile(tb testing.TB, ctx context.Context, recording, dbPath string) int {
	tb.Helper()
	store, err := sqlite.Open(dbPath, nil)
	if err != nil {
		tb.Fatal(err)
	}
	defer store.Close()
	return ingestInto(tb, ctx, recording, store)
}

// ingestInto replays the recording into store and returns how many entries
// it stored.
func ingestInto(tb testing.TB, ctx context.Context, recording string, store *sqlite.Store) int {
	tb.Helper()
	rec, err := replay.Open(recording, replay.Options{Logger: discard})
	if err != nil {
		tb.Fatal(err)
	}
	svc := ingest.New(rec, rec, store, live.NewHub(4*ingest.DefaultBatchSize), ingest.Config{}, discard)
	if err := svc.Run(ctx); err != nil && ctx.Err() == nil {
		tb.Error(err)
	}
	return svc.Stored()
}

// openStore opens the store at dbPath until the benchmark ends.
func openStore(tb testing.TB, dbPath string) *sqlite.Store {
	tb.Helper()
	store, err := sqlite.Open(dbPath, nil)
	if err != nil {
		tb.Fatal(err)
	}
	tb.Cleanup(func() { store.Close() })
	return store
}

// api returns the HTTP API on store, as the binary wires it.
func api(store *sqlite.Store) http.Handler {
	return httpapi.New(httpapi.Deps{Viewer: view.New(store), Feed: live.NewHub(1), Log: discard})
}

// get serves one GET request and fails unless it answers 200.
func get(tb testing.TB, h http.Handler, target string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, target, nil)
	req.Host = "127.0.0.1"
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		tb.Fatalf("GET %s: %d %s", target, w.Code, w.Body.String())
	}
	return w
}

// latencies collects request times and reports their percentiles.
type latencies []time.Duration

func (l *latencies) time(fn func()) {
	start := time.Now()
	fn()
	*l = append(*l, time.Since(start))
}

func (l latencies) report(b *testing.B) {
	if len(l) == 0 {
		return
	}
	s := slices.Clone(l)
	slices.Sort(s)
	at := func(p float64) float64 { return float64(s[min(len(s)-1, int(p*float64(len(s))))].Microseconds()) }
	b.ReportMetric(at(0.50), "p50-µs")
	b.ReportMetric(at(0.95), "p95-µs")
	b.ReportMetric(at(0.99), "p99-µs")
}
