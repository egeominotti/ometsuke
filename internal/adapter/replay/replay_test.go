package replay_test

import (
	"bufio"
	"bytes"
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/cilium/tetragon/api/v1/tetragon"
	"google.golang.org/protobuf/encoding/protojson"

	"github.com/egeominotti/ometsuke/internal/adapter/replay"
	"github.com/egeominotti/ometsuke/internal/adapter/shared/tetragonmap"
	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

const fixture = "../../../testdata/recordings/checkout-attack.jsonl"

const throttleLine = `{"process_throttle":{"type":"THROTTLE_START","cgroup":"/sys/fs/cgroup/x"},"node_name":"lab-vm-01","time":"2026-11-25T14:03:00Z"}`

var (
	_ port.EventSource        = (*replay.Replay)(nil)
	_ port.ContainerDirectory = (*replay.Replay)(nil)
)

// fixtureLines returns the non-blank lines of the fixture recording.
func fixtureLines(t *testing.T) []string {
	t.Helper()
	f, err := os.Open(fixture)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var lines []string
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for sc.Scan() {
		if strings.TrimSpace(sc.Text()) != "" {
			lines = append(lines, sc.Text())
		}
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	return lines
}

// writeRecording writes lines to a temporary recording and returns its path.
func writeRecording(t *testing.T, lines ...string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "rec.jsonl")
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// collect drains the replay and fails on any yielded error.
func collect(t *testing.T, r *replay.Replay) []ledger.Entry {
	t.Helper()
	var got []ledger.Entry
	for e, err := range r.Events(context.Background()) {
		if err != nil {
			t.Fatalf("Events: %v", err)
		}
		got = append(got, e)
	}
	return got
}

func TestReplayYieldsRecording(t *testing.T) {
	r, err := replay.Open(fixture, replay.Options{})
	if err != nil {
		t.Fatal(err)
	}
	got := collect(t, r)
	if len(got) != 11 {
		t.Fatalf("entries = %d, want 11", len(got))
	}
	if got[0].Process.PID != 51377 {
		t.Fatalf("first PID = %d, want 51377", got[0].Process.PID)
	}
	if got[len(got)-1].Kind != ledger.KindExit {
		t.Fatalf("last kind = %q, want exit", got[len(got)-1].Kind)
	}
	if r.Skipped() != 0 {
		t.Fatalf("Skipped = %d, want 0", r.Skipped())
	}
}

func TestReplaySkipsBadLines(t *testing.T) {
	lines := fixtureLines(t)
	path := writeRecording(t, lines[0], "{not json", throttleLine, "", lines[1])
	r, err := replay.Open(path, replay.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if got := collect(t, r); len(got) != 2 {
		t.Fatalf("entries = %d, want 2", len(got))
	}
	if r.Skipped() != 2 {
		t.Fatalf("Skipped = %d, want 2", r.Skipped())
	}
}

func TestReplayWarnsAboutTheFirstSkippedLinesThenSums(t *testing.T) {
	lines := []string{fixtureLines(t)[0]}
	for range 15 {
		lines = append(lines, "{not json")
	}
	var logs bytes.Buffer
	r, err := replay.Open(writeRecording(t, lines...), replay.Options{Logger: slog.New(slog.NewTextHandler(&logs, nil))})
	if err != nil {
		t.Fatal(err)
	}
	if got := collect(t, r); len(got) != 1 {
		t.Fatalf("entries = %d, want 1", len(got))
	}
	if r.Skipped() != 15 {
		t.Fatalf("Skipped = %d, want 15", r.Skipped())
	}
	out := logs.String()
	if n := strings.Count(out, `msg="replay: skipping line"`); n != 10 {
		t.Errorf("%d per-line warnings, want 10:\n%s", n, out)
	}
	if !strings.Contains(out, "line=2 ") || !strings.Contains(out, "line=11 ") || strings.Contains(out, "line=12 ") {
		t.Errorf("the warnings do not name lines 2 to 11:\n%s", out)
	}
	if n := strings.Count(out, "lines=5"); n != 1 {
		t.Errorf("want one summary of the 5 further lines:\n%s", out)
	}
}

func TestReplaySkipsAnOverlongLineAndGoesOn(t *testing.T) {
	lines := fixtureLines(t)
	huge := `{"process_exec":{"process":{"binary":"` + strings.Repeat("a", 2<<20) + `"}}}`
	withHuge := append(append(slices.Clone(lines[:5]), huge), lines[5:]...)
	var logs bytes.Buffer
	r, err := replay.Open(writeRecording(t, withHuge...), replay.Options{Logger: slog.New(slog.NewTextHandler(&logs, nil))})
	if err != nil {
		t.Fatal(err)
	}
	if got := collect(t, r); len(got) != len(lines) {
		t.Fatalf("entries = %d, want all %d other lines", len(got), len(lines))
	}
	if r.Skipped() != 1 {
		t.Errorf("Skipped = %d, want 1", r.Skipped())
	}
	if !strings.Contains(logs.String(), "line=6 ") {
		t.Errorf("the overlong line is not logged with its number: %s", logs.String())
	}
}

func TestReplayIgnoresUnknownFields(t *testing.T) {
	line := strings.Replace(fixtureLines(t)[0], `"process":{`, `"process":{"future_field":1,`, 1)
	r, err := replay.Open(writeRecording(t, line), replay.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if got := collect(t, r); len(got) != 1 {
		t.Fatalf("entries = %d, want 1", len(got))
	}
	if r.Skipped() != 0 {
		t.Fatalf("Skipped = %d, want 0", r.Skipped())
	}
}

func TestReplayStopsOnCancel(t *testing.T) {
	r, err := replay.Open(fixture, replay.Options{Speed: 1})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	start := time.Now()
	n := 0
	for _, err := range r.Events(ctx) {
		if err != nil {
			t.Fatalf("Events: %v", err)
		}
		n++
		cancel()
	}
	if n != 1 {
		t.Fatalf("yielded %d entries, want 1", n)
	}
	if d := time.Since(start); d > time.Second {
		t.Fatalf("took %v after cancel, want under 1s", d)
	}
}

func TestReplayMeetsEventSourceContract(t *testing.T) {
	r, err := replay.Open(fixture, replay.Options{})
	if err != nil {
		t.Fatal(err)
	}
	// The expected entries are decoded here, line by line, without the replay.
	var want []ledger.Entry
	for _, line := range fixtureLines(t) {
		ev := &tetragon.GetEventsResponse{}
		if err := protojson.Unmarshal([]byte(line), ev); err != nil {
			t.Fatal(err)
		}
		e, err := tetragonmap.Entry(ev)
		if err != nil {
			t.Fatal(err)
		}
		want = append(want, e)
	}
	porttest.RunEventSourceContract(t, r, want)
}

func TestReplayContainers(t *testing.T) {
	r, err := replay.Open(fixture, replay.Options{})
	if err != nil {
		t.Fatal(err)
	}
	known := ledger.Container{
		ID:    "9c41d07be2a1f3c5d8e0b7a6c4f2e1d",
		Name:  "checkout-api",
		Image: "registry.example/checkout-api:2.4.1",
	}
	porttest.RunContainerDirectoryContract(t, r, known, "deadbeef")
}

func TestOpenMissingFileFails(t *testing.T) {
	if _, err := replay.Open(filepath.Join(t.TempDir(), "nope.jsonl"), replay.Options{}); err == nil {
		t.Fatal("Open of a missing file succeeded")
	}
}

func TestOpenDirectoryFails(t *testing.T) {
	if _, err := replay.Open(t.TempDir(), replay.Options{}); err == nil {
		t.Fatal("Open(directory) succeeded, want an error before anything is created")
	}
}

func TestOpenMalformedContainersFails(t *testing.T) {
	path := writeRecording(t, fixtureLines(t)[0])
	if err := os.WriteFile(path+".containers.json", []byte("{nope"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := replay.Open(path, replay.Options{}); err == nil {
		t.Fatal("Open with malformed containers file succeeded")
	}
}

func TestReplayWithoutContainersFileKnowsNone(t *testing.T) {
	r, err := replay.Open(writeRecording(t, fixtureLines(t)[0]), replay.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.Lookup(context.Background(), "9c41d07be2a1f3c5d8e0b7a6c4f2e1d"); err == nil {
		t.Fatal("Lookup succeeded without a containers file")
	}
}

func TestReplayStopsWhenConsumerBreaks(t *testing.T) {
	r, err := replay.Open(fixture, replay.Options{})
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, err := range r.Events(context.Background()) {
		if err != nil {
			t.Fatal(err)
		}
		n++
		if n == 3 {
			break
		}
	}
	if n != 3 {
		t.Fatalf("n = %d, want 3", n)
	}
}
