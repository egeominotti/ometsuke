package replay

import (
	"bytes"
	"context"
	"os"
	"testing"

	"github.com/cilium/tetragon/api/v1/tetragon"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	"github.com/egeominotti/ometsuke/internal/adapter/replay/replaytest"
	"github.com/egeominotti/ometsuke/internal/adapter/shared/tetragonmap"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

// The benchmarks of this file measure decoding: reading a recording, parsing
// each line with protojson and mapping it to a ledger entry. Run them with
// go test -run '^$' -bench . ./internal/adapter/replay/. Set
// OMETSUKE_BENCH_RECORDING to a recording, such as a full real export, to
// add it as one more case.

// syntheticLines is the size of the large synthetic recording.
const syntheticLines = 300_000

func TestSyntheticRecordingReplays(t *testing.T) {
	path := replaytest.WriteSynthetic(t, t.TempDir(), 530)
	r, err := Open(path, Options{})
	if err != nil {
		t.Fatal(err)
	}
	seen := map[ledger.EntryID]bool{}
	execs := map[ledger.ExecID]bool{}
	var prev ledger.Entry
	for e, err := range r.Events(context.Background()) {
		if err != nil {
			t.Fatal(err)
		}
		if seen[e.ID] {
			t.Fatalf("entry %s appears twice", e.ID)
		}
		if e.At.Before(prev.At) {
			t.Fatalf("entry at %v comes after one at %v", e.At, prev.At)
		}
		seen[e.ID], execs[e.Process.ExecID], prev = true, true, e
	}
	if len(seen) != 530 || r.Skipped() != 0 {
		t.Fatalf("%d entries, %d skipped; want 530 and 0", len(seen), r.Skipped())
	}
	if len(execs) < 10*20 {
		t.Fatalf("%d distinct exec IDs over 10 rounds; the rounds do not vary them", len(execs))
	}
}

// BenchmarkParse decodes one line at a time, the lab recording's lines in
// turn: the protojson and mapping cost of one event.
func BenchmarkParse(b *testing.B) {
	src, err := os.ReadFile(replaytest.RepoFile(b, replaytest.LabRecording))
	if err != nil {
		b.Fatal(err)
	}
	lines := bytes.Split(bytes.TrimSpace(src), []byte("\n"))
	b.SetBytes(int64(len(src) / len(lines)))
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		if _, err := parse(lines[i%len(lines)]); err != nil {
			b.Fatal(err)
		}
		i++
	}
}

// BenchmarkParseReused is BenchmarkParse with one message reset and reused
// for every line, the tuning protojson allows: it saves one allocation of
// 141, and no time, so parse keeps a new message per line.
func BenchmarkParseReused(b *testing.B) {
	src, err := os.ReadFile(replaytest.RepoFile(b, replaytest.LabRecording))
	if err != nil {
		b.Fatal(err)
	}
	lines := bytes.Split(bytes.TrimSpace(src), []byte("\n"))
	opts := protojson.UnmarshalOptions{DiscardUnknown: true}
	ev := &tetragon.GetEventsResponse{}
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		proto.Reset(ev)
		if err := opts.Unmarshal(lines[i%len(lines)], ev); err != nil {
			b.Fatal(err)
		}
		if _, err := tetragonmap.Entry(ev); err != nil {
			b.Fatal(err)
		}
		i++
	}
}

// BenchmarkDecode replays whole recordings as fast as possible and reports
// events per second.
func BenchmarkDecode(b *testing.B) {
	cases := []struct{ name, path string }{
		{"lab", replaytest.RepoFile(b, replaytest.LabRecording)},
		{"synthetic-300k", ""},
	}
	if p := os.Getenv("OMETSUKE_BENCH_RECORDING"); p != "" {
		cases = append(cases, struct{ name, path string }{"recording", p})
	}
	for _, c := range cases {
		b.Run(c.name, func(b *testing.B) {
			path := c.path
			if path == "" {
				path = replaytest.WriteSynthetic(b, b.TempDir(), syntheticLines)
			}
			benchDecode(b, path)
		})
	}
}

func benchDecode(b *testing.B, path string) {
	info, err := os.Stat(path)
	if err != nil {
		b.Fatal(err)
	}
	r, err := Open(path, Options{})
	if err != nil {
		b.Fatal(err)
	}
	b.SetBytes(info.Size())
	b.ReportAllocs()
	events := 0
	for b.Loop() {
		for _, err := range r.Events(context.Background()) {
			if err != nil {
				b.Fatal(err)
			}
			events++
		}
	}
	b.ReportMetric(float64(events)/b.Elapsed().Seconds(), "events/s")
	b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(events), "ns/event")
}
