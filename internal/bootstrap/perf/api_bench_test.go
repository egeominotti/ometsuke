package perf_test

import (
	"context"
	"encoding/json"
	"net/http"
	"path/filepath"
	"sync"
	"testing"
)

// labContainer is the short ID of the lab recording's container, which every
// round of the synthetic recordings runs in again.
const labContainer = "79468db89ca1"

// BenchmarkAPI times the read operations of the API, handler, use case,
// SQLite and JSON together, on the large ledger: 300,000 entries over
// 12 hours, and more than 2,000 processes in the lab container.
func BenchmarkAPI(b *testing.B) {
	h := api(openStore(b, largeLedger(b)))
	entry := newestKprobe(b, h)
	for _, c := range []struct{ name, target string }{
		{"listEntries", "/api/v1/entries"},
		{"listEntries-500", "/api/v1/entries?limit=500"},
		{"listEntries-high", "/api/v1/entries?min_severity=high"},
		{"listEntries-kprobe", "/api/v1/entries?kind=kprobe"},
		{"listEntries-container", "/api/v1/entries?container=" + labContainer},
		{"getEntry", "/api/v1/entries/" + entry},
		{"getContainerTree", "/api/v1/containers/" + labContainer + "/tree"},
		{"getDensity-15m", "/api/v1/density"},
		{"getDensity-24h", "/api/v1/density?window_seconds=86400&buckets=120"},
		{"listContainers", "/api/v1/containers"},
	} {
		b.Run(c.name, func(b *testing.B) {
			b.ReportAllocs()
			var lat latencies
			for b.Loop() {
				lat.time(func() { get(b, h, c.target) })
			}
			lat.report(b)
		})
	}
}

// BenchmarkAPIUnderIngest times listEntries and getEntry while the large
// synthetic recording is being ingested into the same ledger: what a viewer
// waits for during a burst of events.
func BenchmarkAPIUnderIngest(b *testing.B) {
	rec := synthetic(b, largeLines)
	db := filepath.Join(b.TempDir(), "busy.db")
	// Seed the ledger, so reads have something to find from the start.
	ingestFile(b, context.Background(), synthetic(b, 50_000), db)
	store := openStore(b, db)
	h := api(store)
	entry := newestKprobe(b, h)

	// One store for both, as in the binary.
	ctx, cancel := context.WithCancel(context.Background())
	var wg sync.WaitGroup
	wg.Go(func() { ingestInto(b, ctx, rec, store) })
	defer func() {
		cancel()
		wg.Wait()
	}()

	b.ReportAllocs()
	var lat latencies
	i := 0
	for b.Loop() {
		target := "/api/v1/entries"
		if i%2 == 1 {
			target = "/api/v1/entries/" + entry
		}
		lat.time(func() { get(b, h, target) })
		i++
	}
	lat.report(b)
}

// newestKprobe returns the ID of the newest kprobe entry: in the synthetic
// ledgers, the last round's connect from a binary under /tmp in the
// container, whose lineage runs through the container's shells.
func newestKprobe(tb testing.TB, h http.Handler) string {
	tb.Helper()
	var page struct {
		Entries []struct {
			ID string `json:"id"`
		} `json:"entries"`
	}
	w := get(tb, h, "/api/v1/entries?kind=kprobe&limit=1")
	if err := json.Unmarshal(w.Body.Bytes(), &page); err != nil || len(page.Entries) != 1 {
		tb.Fatalf("newest kprobe: %v, %s", err, w.Body.String())
	}
	return page.Entries[0].ID
}

// BenchmarkAPIParallel serves listEntries and getEntry from GOMAXPROCS
// goroutines at once on the large ledger: what several viewers cost
// together. ns/op is the time per request across all of them.
func BenchmarkAPIParallel(b *testing.B) {
	h := api(openStore(b, largeLedger(b)))
	entry := newestKprobe(b, h)
	b.ReportAllocs()
	b.RunParallel(func(pb *testing.PB) {
		for i := 0; pb.Next(); i++ {
			target := "/api/v1/entries"
			if i%2 == 1 {
				target = "/api/v1/entries/" + entry
			}
			get(b, h, target)
		}
	})
}
