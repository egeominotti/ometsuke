package httpapi

import (
	"bufio"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/cilium/tetragon/api/v1/tetragon"
	"google.golang.org/protobuf/encoding/protojson"

	"github.com/egeominotti/ometsuke/internal/adapter/shared/tetragonmap"
	"github.com/egeominotti/ometsuke/internal/app/apptest"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

// labEntries maps every line of the real lab recording.
func labEntries(tb testing.TB) []ledger.Entry {
	tb.Helper()
	f, err := os.Open("../../../testdata/recordings/lab-docker-exec.jsonl")
	if err != nil {
		tb.Fatal(err)
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(nil, 1<<20)
	var out []ledger.Entry
	for sc.Scan() {
		ev := &tetragon.GetEventsResponse{}
		if err := protojson.Unmarshal(sc.Bytes(), ev); err != nil {
			tb.Fatal(err)
		}
		e, err := tetragonmap.Entry(ev)
		if err != nil {
			tb.Fatal(err)
		}
		out = append(out, e)
	}
	if err := sc.Err(); err != nil {
		tb.Fatal(err)
	}
	return out
}

// sink is a ResponseWriter that only counts what it is sent.
type sink struct {
	header http.Header
	n      int
}

func (s *sink) Header() http.Header         { return s.header }
func (s *sink) WriteHeader(int)             {}
func (s *sink) Write(b []byte) (int, error) { s.n += len(b); return len(b), nil }
func (s *sink) Flush()                      {}

// BenchmarkStream serves the lab recording's 53 entries through the stream
// handler per iteration: subscription, SSE framing, JSON and the flush after
// each entry, to a writer that discards them. ns/entry is the cost of one
// live event to one viewer.
func BenchmarkStream(b *testing.B) {
	entries := labEntries(b)
	s := &server{log: slog.New(slog.DiscardHandler)}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/stream", nil)
	w := &sink{header: http.Header{}}
	b.ReportAllocs()
	n := 0
	for b.Loop() {
		sub := apptest.NewSubscription()
		for _, e := range entries {
			sub.Send(e)
		}
		sub.Close()
		s.feed = &apptest.Feed{Sub: sub}
		s.stream(w, req)
		n += len(entries)
	}
	b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(n), "ns/entry")
	b.ReportMetric(float64(w.n)/float64(n), "bytes/entry")
}
