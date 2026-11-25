package healths

import (
	"fmt"
	"strings"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/words"
	"github.com/egeominotti/ometsuke/internal/domain/health"
)

// The words of contract section 5, "Top bar" and "Health". The notice is
// also the console fixture's (web/src/fixtures/health.ts), which
// words_test.go checks against these.
const (
	noticeTitle    = "Anyone who can open this socket can change kernel policy"
	noticeText     = "Tetragon does not ask who is calling. Ometsuke listens on 127.0.0.1 only for the same reason."
	keptBy         = "Ometsuke, loaded again in watch mode after a restart"
	metricsOffNote = " Loss inside Tetragon is not measured: its metrics server is off." +
		" Set metrics-server in Tetragon and start Ometsuke with -tetragon-metrics."
)

// metricsState is what is known of Tetragon's metrics for one report.
type metricsState int

const (
	metricsOff  metricsState = iota // no metrics address was given
	metricsDown                     // the scrape failed
	metricsRead                     // the scrape answered
)

// summaryInput is what the summary of the Health screen says.
type summaryInput struct {
	state      health.ConnState
	socket     string
	lost       uint64    // since Ometsuke connected
	lastLost   time.Time // the newest loss
	lastEntry  time.Time // the newest entry; zero for an empty ledger
	metrics    metricsState
	metricsURL string
}

// summary is the Health screen's first sentence. Not connected and
// replaying have no report, so no summary.
func summary(in summaryInput) words.Sentence {
	if in.state != health.ConnConnected {
		lead := "Tetragon is not answering at " + in.socket + ". Ometsuke is trying again"
		if in.lastEntry.IsZero() {
			return words.Sentence{words.Text(lead + ".")}
		}
		return words.Sentence{words.Text(lead + "; "), words.At(in.lastEntry, "what you see ends at {at}", ""), words.Text(".")}
	}
	var s words.Sentence
	switch {
	case in.lost == 1:
		s = words.Sentence{words.Text("Tetragon is connected. "), words.At(in.lastLost, "1 event was lost at {at}", words.Warning),
			words.Text(". What you see for that time is incomplete.")}
	case in.lost > 0:
		s = words.Sentence{words.Text("Tetragon is connected. "),
			words.At(in.lastLost, words.Count(in.lost)+" events were lost, the last at {at}", words.Warning),
			words.Text(". What you see for that time is incomplete.")}
	default:
		s = words.Sentence{words.Text("Tetragon is connected and keeping up. No event was lost since it connected.")}
	}
	switch in.metrics {
	case metricsOff:
		s = append(s, words.Text(metricsOffNote))
	case metricsDown:
		s = append(s, words.Text(" Tetragon's metrics did not answer at "+in.metricsURL+"."))
	}
	return s
}

// lossOf is what a stage lost since Ometsuke connected, and when it last
// lost any.
type lossOf struct {
	lost uint64
	at   time.Time
}

// stageWords are a stage's name, what happens there, and how its load reads.
var stageWords = map[health.Stage]struct{ name, what, load string }{
	health.StageRingBuffer:  {"Kernel ring buffer", "Programs in the kernel write here. When it is full the event is dropped.", "%s received"},
	health.StageAgentQueue:  {"Agent queue", "Tetragon reads the buffer into its own queue.", "%s received"},
	health.StageProcessData: {"Missing process data", "An event waits briefly for the details of its process, then goes out without them.", "%s sent incomplete"},
	health.StageStream:      {"Stream to Ometsuke", "Each listener has a queue. A slow listener loses events without slowing the kernel.", "%s events received"},
	health.StageLedger:      {"Ometsuke ledger", "Written to the local database.", "%s in 15 minutes"},
}

// stageRow is the row of stage, whose load is n, which lost l.
func stageRow(stage health.Stage, n uint64, l lossOf) StageRow {
	w := stageWords[stage]
	tone := words.Success
	if l.lost > 0 {
		tone = words.Warning
	}
	return StageRow{Stage: w.name, What: w.what, Load: fmt.Sprintf(w.load, words.Count(n)), Lost: l.lost, LostAt: l.at, Tone: tone}
}

// tetragonReading is the top bar's Tetragon reading in state; version is
// the agent's while connected.
func tetragonReading(state health.ConnState, version string) *Reading {
	switch state {
	case health.ConnConnected:
		text := "connected"
		if v := strings.TrimPrefix(version, "v"); v != "" {
			text = v + " " + text
		}
		return &Reading{Text: text, Tone: words.Success}
	case health.ConnConnecting, health.ConnReconnecting:
		return &Reading{Text: "reconnecting", Tone: words.Warning}
	case health.ConnReplay:
		return &Reading{Text: "replaying a recording", Tone: words.Info}
	}
	return &Reading{Text: "not connected", Tone: words.Danger}
}

// lostReading is the top bar's count of the events lost since Ometsuke
// connected; absent without a connection to count from (none, replay, or
// before the first connection).
func lostReading(state health.ConnState, connectedOnce bool, lost uint64) *Reading {
	if state == health.ConnNone || state == health.ConnReplay || !connectedOnce {
		return nil
	}
	if lost == 0 {
		return &Reading{Text: "0", Tone: words.Success}
	}
	return &Reading{Text: words.Count(lost), Tone: words.Warning}
}

// overviewClause is Health's clause of the overview's sentence; empty
// without an agent.
func overviewClause(state health.ConnState, lost uint64) words.Sentence {
	switch {
	case state == health.ConnNone || state == health.ConnReplay:
		return words.Sentence{}
	case lost == 0:
		return words.Sentence{words.Toned(words.Success, "None were lost.")}
	}
	return words.Sentence{words.Toned(words.Warning, words.Count(lost)+" were lost.")}
}

// kernelLine names the kernel: its release, its architecture in the names
// Go and Debian use, and whether it has BTF.
func kernelLine(h health.Host) string {
	if !h.Known {
		return "The kernel was not read on this system"
	}
	arch := h.Arch
	switch arch {
	case "x86_64":
		arch = "amd64"
	case "aarch64":
		arch = "arm64"
	}
	btf := "BTF was not read"
	switch h.BTF {
	case health.BTFPresent:
		btf = "BTF present"
	case health.BTFMissing:
		btf = "BTF missing"
	}
	return fmt.Sprintf("Linux %s, %s, %s", h.Release, arch, btf)
}

// cacheValue is the process cache row: "4,212 of 65,536, no evictions".
func cacheValue(c health.Cache) string {
	evicted := "no evictions"
	switch {
	case c.Evictions == 1:
		evicted = "1 eviction"
	case c.Evictions > 1:
		evicted = words.Count(c.Evictions) + " evictions"
	}
	return words.Count(c.Size) + " of " + words.Count(c.Capacity) + ", " + evicted
}

// filterValue is the event filter row: the expression, or "none".
func filterValue(filter string) string {
	if filter == "" {
		return "none"
	}
	return filter
}

// versionText is the agent's version row: "Tetragon 1.8.0".
func versionText(version string) string {
	if v := strings.TrimPrefix(version, "v"); v != "" {
		return "Tetragon " + v
	}
	return "Tetragon"
}
