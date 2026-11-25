package healths

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/words"
	"github.com/egeominotti/ometsuke/internal/domain/health"
)

var lostAt = time.Date(2026, 11, 25, 13, 41, 0, 0, time.UTC)

func sameSentence(t *testing.T, name string, got, want words.Sentence) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("%s = %+v, want %+v", name, got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("%s part %d = %+v, want %+v", name, i, got[i], want[i])
		}
	}
}

func TestSummaryWordForWord(t *testing.T) {
	const off = " Loss inside Tetragon is not measured: its metrics server is off. Set metrics-server in Tetragon and start Ometsuke with -tetragon-metrics."
	for _, tc := range []struct {
		name string
		in   summaryInput
		want words.Sentence
	}{
		{"keeping up", summaryInput{state: health.ConnConnected, metrics: metricsRead},
			words.Sentence{words.Text("Tetragon is connected and keeping up. No event was lost since it connected.")}},
		{"lost", summaryInput{state: health.ConnConnected, metrics: metricsRead, lost: 3, lastLost: lostAt},
			words.Sentence{
				words.Text("Tetragon is connected. "),
				{Kind: words.KindAt, Text: "3 events were lost, the last at {at}", Tone: words.Warning, At: lostAt},
				words.Text(". What you see for that time is incomplete."),
			}},
		{"lost one", summaryInput{state: health.ConnConnected, metrics: metricsRead, lost: 1, lastLost: lostAt},
			words.Sentence{
				words.Text("Tetragon is connected. "),
				{Kind: words.KindAt, Text: "1 event was lost at {at}", Tone: words.Warning, At: lostAt},
				words.Text(". What you see for that time is incomplete."),
			}},
		{"lost many", summaryInput{state: health.ConnConnected, metrics: metricsRead, lost: 6180, lastLost: lostAt},
			words.Sentence{
				words.Text("Tetragon is connected. "),
				{Kind: words.KindAt, Text: "6,180 events were lost, the last at {at}", Tone: words.Warning, At: lostAt},
				words.Text(". What you see for that time is incomplete."),
			}},
		{"metrics off", summaryInput{state: health.ConnConnected, metrics: metricsOff},
			words.Sentence{words.Text("Tetragon is connected and keeping up. No event was lost since it connected."), words.Text(off)}},
		{"metrics down", summaryInput{state: health.ConnConnected, metrics: metricsDown, metricsURL: "http://127.0.0.1:2112/metrics"},
			words.Sentence{
				words.Text("Tetragon is connected and keeping up. No event was lost since it connected."),
				words.Text(" Tetragon's metrics did not answer at http://127.0.0.1:2112/metrics."),
			}},
		{"reconnecting", summaryInput{state: health.ConnReconnecting, socket: "unix:///var/run/tetragon/tetragon.sock", lastEntry: lostAt},
			words.Sentence{
				words.Text("Tetragon is not answering at unix:///var/run/tetragon/tetragon.sock. Ometsuke is trying again; "),
				{Kind: words.KindAt, Text: "what you see ends at {at}", At: lostAt},
				words.Text("."),
			}},
		{"reconnecting, empty ledger", summaryInput{state: health.ConnReconnecting, socket: "unix:///s"},
			words.Sentence{words.Text("Tetragon is not answering at unix:///s. Ometsuke is trying again.")}},
	} {
		sameSentence(t, tc.name, summary(tc.in), tc.want)
	}
}

func TestStageWords(t *testing.T) {
	ring := stageRow(health.StageRingBuffer, 6180, lossOf{lost: 3, at: lostAt})
	if ring != (StageRow{Stage: "Kernel ring buffer", What: "Programs in the kernel write here. When it is full the event is dropped.",
		Load: "6,180 received", Lost: 3, LostAt: lostAt, Tone: words.Warning}) {
		t.Errorf("ring buffer = %+v", ring)
	}
	for _, tc := range []struct {
		stage            health.Stage
		n                uint64
		name, what, load string
	}{
		{health.StageAgentQueue, 6177, "Agent queue", "Tetragon reads the buffer into its own queue.", "6,177 received"},
		{health.StageProcessData, 12, "Missing process data", "An event waits briefly for the details of its process, then goes out without them.", "12 sent incomplete"},
		{health.StageStream, 1000, "Stream to Ometsuke", "Each listener has a queue. A slow listener loses events without slowing the kernel.", "1,000 events received"},
		{health.StageLedger, 6180, "Ometsuke ledger", "Written to the local database.", "6,180 in 15 minutes"},
	} {
		got := stageRow(tc.stage, tc.n, lossOf{})
		want := StageRow{Stage: tc.name, What: tc.what, Load: tc.load, Tone: words.Success}
		if got != want {
			t.Errorf("%s = %+v, want %+v", tc.stage, got, want)
		}
	}
}

func TestTopBarReadingsInEachState(t *testing.T) {
	for _, tc := range []struct {
		state   health.ConnState
		version string
		want    *Reading
	}{
		{health.ConnConnected, "v1.8.0", &Reading{Text: "1.8.0 connected", Tone: words.Success}},
		{health.ConnConnected, "", &Reading{Text: "connected", Tone: words.Success}},
		{health.ConnConnecting, "", &Reading{Text: "reconnecting", Tone: words.Warning}},
		{health.ConnReconnecting, "v1.8.0", &Reading{Text: "reconnecting", Tone: words.Warning}},
		{health.ConnReplay, "", &Reading{Text: "replaying a recording", Tone: words.Info}},
		{health.ConnNone, "", &Reading{Text: "not connected", Tone: words.Danger}},
	} {
		if got := tetragonReading(tc.state, tc.version); *got != *tc.want {
			t.Errorf("tetragon in %s = %+v, want %+v", tc.state, got, tc.want)
		}
	}
	if got := lostReading(health.ConnConnected, true, 0); got == nil || *got != (Reading{Text: "0", Tone: words.Success}) {
		t.Errorf("lost 0 = %+v", got)
	}
	if got := lostReading(health.ConnReconnecting, true, 6180); got == nil || *got != (Reading{Text: "6,180", Tone: words.Warning}) {
		t.Errorf("lost 6180 = %+v", got)
	}
	for _, st := range []health.ConnState{health.ConnReplay, health.ConnNone} {
		if got := lostReading(st, true, 3); got != nil {
			t.Errorf("lost in %s = %+v, want absent", st, got)
		}
	}
	if got := lostReading(health.ConnConnecting, false, 0); got != nil {
		t.Errorf("lost before any connection = %+v, want absent", got)
	}
}

func TestOverviewClause(t *testing.T) {
	sameSentence(t, "none lost", overviewClause(health.ConnConnected, 0), words.Sentence{words.Toned(words.Success, "None were lost.")})
	sameSentence(t, "lost", overviewClause(health.ConnReconnecting, 1234), words.Sentence{words.Toned(words.Warning, "1,234 were lost.")})
	for _, st := range []health.ConnState{health.ConnNone, health.ConnReplay} {
		if got := overviewClause(st, 3); len(got) != 0 {
			t.Errorf("clause in %s = %+v, want empty", st, got)
		}
	}
}

func TestKernelLine(t *testing.T) {
	for h, want := range map[health.Host]string{
		{Release: "6.12.118+deb13-amd64", Arch: "x86_64", BTF: health.BTFPresent, Known: true}: "Linux 6.12.118+deb13-amd64, amd64, BTF present",
		{Release: "6.8.0", Arch: "aarch64", BTF: health.BTFMissing, Known: true}:               "Linux 6.8.0, arm64, BTF missing",
		{Release: "6.8.0", Arch: "riscv64", BTF: health.BTFUnread, Known: true}:                "Linux 6.8.0, riscv64, BTF was not read",
		{}: "The kernel was not read on this system",
	} {
		if got := kernelLine(h); got != want {
			t.Errorf("kernelLine(%+v) = %q, want %q", h, got, want)
		}
	}
}

func TestAgentRowWords(t *testing.T) {
	for c, want := range map[health.Cache]string{
		{Size: 4212, Capacity: 65536}:               "4,212 of 65,536, no evictions",
		{Size: 4212, Capacity: 65536, Evictions: 1}: "4,212 of 65,536, 1 eviction",
		{Size: 1, Capacity: 2, Evictions: 1500}:     "1 of 2, 1,500 evictions",
	} {
		if got := cacheValue(c); got != want {
			t.Errorf("cacheValue(%+v) = %q, want %q", c, got, want)
		}
	}
	if got := filterValue(""); got != "none" {
		t.Errorf("filterValue of none = %q", got)
	}
	if got := versionText("v1.8.0"); got != "Tetragon 1.8.0" {
		t.Errorf("versionText = %q", got)
	}
}

// TestTheNoticeIsTheFixtures checks that the console's fixture holds the
// notice word for word: words.go is the source, the fixture a test copy.
func TestTheNoticeIsTheFixtures(t *testing.T) {
	fixture, err := os.ReadFile(filepath.Join("..", "..", "..", "web", "src", "fixtures", "health.ts"))
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{noticeTitle, noticeText} {
		if !strings.Contains(string(fixture), "'"+s+"'") {
			t.Errorf("web/src/fixtures/health.ts does not hold %q", s)
		}
	}
}
