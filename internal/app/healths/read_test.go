package healths_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/healths"
	"github.com/egeominotti/ometsuke/internal/app/words"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/health"
)

func TestWithoutAnAgentTheReportIsNotConfigured(t *testing.T) {
	for st, title := range map[health.ConnState]string{
		health.ConnNone:   "Not connected to Tetragon",
		health.ConnReplay: "This instance replays a recording",
	} {
		r := newRig(t, rigOptions{})
		r.agents.set(health.Connection{State: st}, nil)
		_, err := r.svc.Report(context.Background())
		got, _, ok := errs.Words(err)
		if !errors.Is(err, errs.ErrNotConfigured) || !ok || got != title {
			t.Errorf("Report in %s = %v (%q), want NotConfigured %q", st, err, got, title)
		}
		if c := r.svc.Overview(context.Background()); len(c) != 0 {
			t.Errorf("Overview in %s = %+v, want an empty clause", st, c)
		}
		in := r.svc.Status(context.Background())
		if in.Lost != nil {
			t.Errorf("Status in %s has lost %+v", st, in.Lost)
		}
	}
}

func TestReplayingTheTopBarSaysSo(t *testing.T) {
	r := newRig(t, rigOptions{})
	r.agents.set(health.Connection{State: health.ConnReplay}, nil)
	in := r.svc.Status(context.Background())
	if in.Tetragon == nil || *in.Tetragon != (healths.Reading{Text: "replaying a recording", Tone: words.Info}) {
		t.Errorf("Tetragon = %+v", in.Tetragon)
	}
	if in.Enforcing != nil || in.Budget != nil || in.Waiting != nil {
		t.Errorf("Status = %+v, want no enforcing, budget or waiting before their tasks", in)
	}
}

func stageNames(rep healths.Report) []string {
	var out []string
	for _, s := range rep.Stages {
		out = append(out, s.Stage)
	}
	return out
}

func TestAConnectedReportListsEveryStage(t *testing.T) {
	r := newRig(t, rigOptions{})
	ctx := context.Background()
	r.meter.Set(health.Loss{
		Readings: []health.Reading{{Stage: health.StageRingBuffer, Passed: 6180}, {Stage: health.StageAgentQueue, Passed: 6177}, {Stage: health.StageProcessData, Passed: 12}},
		Cache:    health.Cache{Size: 4212, Capacity: 65536},
	})
	r.fake.SetStream(health.Stream{Received: 1000})
	r.entry(t, t0.Add(time.Minute))
	rep, err := r.svc.Report(ctx)
	if err != nil {
		t.Fatalf("Report: %v", err)
	}
	want := []string{"Kernel ring buffer", "Agent queue", "Missing process data", "Stream to Ometsuke", "Ometsuke ledger"}
	if got := stageNames(rep); strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("stages = %v, want %v", got, want)
	}
	for i, load := range []string{"6,180 received", "6,177 received", "12 sent incomplete", "1,000 events received", "1 in 15 minutes"} {
		if rep.Stages[i].Load != load || rep.Stages[i].Tone != words.Success || rep.Stages[i].Lost != 0 || !rep.Stages[i].LostAt.IsZero() {
			t.Errorf("stage %d = %+v, want load %q and nothing lost", i, rep.Stages[i], load)
		}
	}
	if got := rep.Summary.Plain(); got != "Tetragon is connected and keeping up. No event was lost since it connected." {
		t.Errorf("summary = %q", got)
	}
	if rep.KernelLine != "Linux 6.12.118+deb13-amd64, amd64, BTF present" {
		t.Errorf("kernel line = %q", rep.KernelLine)
	}
	if len(rep.Probes) != 3 || rep.Probes[0].Name != "Kill a process" || rep.Probes[1].State != "missing" || rep.Probes[2].Name != "buildid" {
		t.Errorf("probes = %+v", rep.Probes)
	}
	a := rep.Agent
	if a.Version != "Tetragon 1.8.0" || a.Socket != socket || !a.ConnectedSince.Equal(t0) {
		t.Errorf("agent = %+v", a)
	}
	rows := []healths.AgentRow{
		{Label: "Process cache", Value: "4,212 of 65,536, no evictions", Mono: true},
		{Label: "Event filter", Value: "none", Mono: true},
		{Label: "Policies kept by", Value: "Ometsuke, loaded again in watch mode after a restart"},
	}
	if len(a.Rows) != len(rows) {
		t.Fatalf("rows = %+v", a.Rows)
	}
	for i := range rows {
		if a.Rows[i] != rows[i] {
			t.Errorf("row %d = %+v, want %+v", i, a.Rows[i], rows[i])
		}
	}
	if a.NoticeTitle == "" || a.NoticeText == "" {
		t.Errorf("notice = %q, %q", a.NoticeTitle, a.NoticeText)
	}
}

func TestALossShowsOnItsStageTheSummaryAndTheTopBar(t *testing.T) {
	r := newRig(t, rigOptions{})
	ctx := context.Background()
	r.ring(100, 7)
	r.svc.Sample(ctx)
	r.ring(150, 10)
	at := r.clock.add(15 * time.Second)
	r.svc.Sample(ctx)
	rep, err := r.svc.Report(ctx)
	if err != nil {
		t.Fatal(err)
	}
	ring := rep.Stages[0]
	if ring.Lost != 3 || !ring.LostAt.Equal(at) || ring.Tone != words.Warning {
		t.Errorf("ring buffer = %+v, want 3 lost at %v", ring, at)
	}
	if rep.Summary[1] != words.At(at, "3 events were lost, the last at {at}", words.Warning) {
		t.Errorf("summary = %+v", rep.Summary)
	}
	in := r.svc.Status(ctx)
	if in.Lost == nil || *in.Lost != (healths.Reading{Text: "3", Tone: words.Warning}) {
		t.Errorf("top bar lost = %+v", in.Lost)
	}
	if in.Tetragon == nil || *in.Tetragon != (healths.Reading{Text: "1.8.0 connected", Tone: words.Success}) {
		t.Errorf("top bar tetragon = %+v", in.Tetragon)
	}
	if c := r.svc.Overview(ctx); len(c) != 1 || c[0] != words.Toned(words.Warning, "3 were lost.") {
		t.Errorf("overview = %+v", c)
	}
}

func TestTheCurrentConnectionsLossesSurviveRawRetention(t *testing.T) {
	r := newRig(t, rigOptions{})
	ctx := context.Background()
	r.add(t,
		health.LossEvent{At: t0.Add(-time.Second), Stage: health.StageLedger, Lost: 100},
		health.LossEvent{At: t0, Stage: health.StageLedger, Lost: 2},
	)
	r.clock.add(healths.Retention + time.Second)
	r.svc.Sample(ctx)
	if raw := r.losses(t); len(raw) != 0 {
		t.Fatalf("raw losses = %+v, want the two expired rows pruned", raw)
	}
	rep, err := r.svc.Report(ctx)
	if err != nil {
		t.Fatal(err)
	}
	ledger := rep.Stages[len(rep.Stages)-1]
	if ledger.Lost != 2 || !ledger.LostAt.Equal(t0) || ledger.Tone != words.Warning {
		t.Errorf("ledger = %+v, want the current connection's two expired losses", ledger)
	}
	if len(rep.Summary) < 2 || rep.Summary[1] != words.At(t0, "2 events were lost, the last at {at}", words.Warning) {
		t.Errorf("summary = %+v, want the last loss since this connection opened", rep.Summary)
	}
	if got := r.svc.Status(ctx).Lost; got == nil || *got != (healths.Reading{Text: "2", Tone: words.Warning}) {
		t.Errorf("top bar lost = %+v, want 2", got)
	}
	if c := r.svc.Overview(ctx); len(c) != 1 || c[0] != words.Toned(words.Warning, "2 were lost.") {
		t.Errorf("overview = %+v, want 2 losses", c)
	}
	r.add(t, health.LossEvent{At: r.clock.Now(), Stage: health.StageLedger, Lost: 3})
	if got := r.svc.Status(ctx).Lost; got == nil || *got != (healths.Reading{Text: "5", Tone: words.Warning}) {
		t.Errorf("top bar lost = %+v, want 5 including the new loss", got)
	}
	since := r.clock.add(time.Second)
	r.agents.set(health.Connection{State: health.ConnConnected, Socket: socket, Since: since}, r.fake.Connect())
	if got := r.svc.Status(ctx).Lost; got == nil || *got != (healths.Reading{Text: "0", Tone: words.Success}) {
		t.Errorf("new connection's top bar lost = %+v, want 0", got)
	}
}

func TestLossCountsSaturateAcrossStages(t *testing.T) {
	r := newRig(t, rigOptions{})
	ctx := context.Background()
	r.add(t,
		health.LossEvent{At: t0, Stage: health.StageLedger, Lost: 9_007_199_254_740_991},
		health.LossEvent{At: t0, Stage: health.StageRingBuffer, Lost: 5},
	)
	if got := r.svc.Status(ctx).Lost; got == nil || got.Text != "9,007,199,254,740,991" {
		t.Errorf("top bar lost = %+v, want the largest safe count", got)
	}
}

func TestWithoutAMetricsAddressOnlyTheLedgerIsListed(t *testing.T) {
	r := newRig(t, rigOptions{noMeter: true})
	rep, err := r.svc.Report(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if got := stageNames(rep); len(got) != 1 || got[0] != "Ometsuke ledger" {
		t.Errorf("stages = %v, want the ledger only", got)
	}
	if !strings.Contains(rep.Summary.Plain(), "Set metrics-server in Tetragon and start Ometsuke with -tetragon-metrics.") {
		t.Errorf("summary = %q", rep.Summary.Plain())
	}
	for _, row := range rep.Agent.Rows {
		if row.Label == "Process cache" {
			t.Errorf("a process cache row without metrics: %+v", row)
		}
	}
}

func TestAMeterThatDoesNotAnswerLeavesItsStagesOut(t *testing.T) {
	r := newRig(t, rigOptions{})
	r.meter.Fail(errs.Unavailable("Tetragon's metrics did not answer", "down"))
	rep, err := r.svc.Report(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if got := stageNames(rep); len(got) != 1 || got[0] != "Ometsuke ledger" {
		t.Errorf("stages = %v, want the ledger only", got)
	}
	if !strings.HasSuffix(rep.Summary.Plain(), " Tetragon's metrics did not answer at http://127.0.0.1:2112/metrics.") {
		t.Errorf("summary = %q", rep.Summary.Plain())
	}
}

func TestReconnectingIsAReportOfWhatWasSeen(t *testing.T) {
	r := newRig(t, rigOptions{})
	ctx := context.Background()
	last := t0.Add(2 * time.Minute)
	r.entry(t, last)
	if _, err := r.svc.Report(ctx); err != nil { // read while connected: the version and probes are kept
		t.Fatal(err)
	}
	r.agents.set(health.Connection{State: health.ConnReconnecting, Socket: socket, Since: t0.Add(3 * time.Minute), Problem: "the event stream broke"}, nil)
	rep, err := r.svc.Report(ctx)
	if err != nil {
		t.Fatalf("Report while reconnecting = %v, want a report", err)
	}
	want := words.Sentence{
		words.Text("Tetragon is not answering at " + socket + ". Ometsuke is trying again; "),
		words.At(last, "what you see ends at {at}", ""),
		words.Text("."),
	}
	if len(rep.Summary) != len(want) || rep.Summary[0] != want[0] || rep.Summary[1] != want[1] || rep.Summary[2] != want[2] {
		t.Errorf("summary = %+v, want %+v", rep.Summary, want)
	}
	if got := stageNames(rep); len(got) != 1 || got[0] != "Ometsuke ledger" {
		t.Errorf("stages = %v, want the ledger only", got)
	}
	if rep.Agent.Version != "Tetragon 1.8.0" || !rep.Agent.ConnectedSince.Equal(t0) || len(rep.Probes) != 3 {
		t.Errorf("agent = %+v, probes %+v; want what the agent said while connected", rep.Agent, rep.Probes)
	}
	in := r.svc.Status(ctx)
	if in.Tetragon == nil || in.Tetragon.Text != "reconnecting" || in.Lost == nil || in.Lost.Text != "0" {
		t.Errorf("status = %+v / %+v", in.Tetragon, in.Lost)
	}
}

func TestStatusAsksTheAgentForItsVersionOncePerConnection(t *testing.T) {
	r := newRig(t, rigOptions{})
	ctx := context.Background()
	r.svc.Status(ctx)
	r.fake.SetInfo(health.AgentInfo{Version: "v9.9.9"}, nil)
	if in := r.svc.Status(ctx); in.Tetragon.Text != "1.8.0 connected" {
		t.Errorf("tetragon = %+v, want the version read when it connected", in.Tetragon)
	}
}

func TestEnforcingAndTheDeskComeFromTheirSources(t *testing.T) {
	r := newRig(t, rigOptions{})
	r.svc = healths.New(r.agents, r.store, nil, healths.Options{
		Clock:     r.clock.Now,
		Enforcing: func(context.Context) (string, bool) { return "1 of 5 policies", true },
		Desk:      func(context.Context) (string, int, bool) { return "12% of today's cap", 2, true },
	})
	in := r.svc.Status(context.Background())
	if in.Enforcing == nil || *in.Enforcing != "1 of 5 policies" || in.Budget == nil || *in.Budget != "12% of today's cap" || in.Waiting == nil || *in.Waiting != 2 {
		t.Errorf("status = %+v", in)
	}
}

func TestBeforeTheFirstConnectionThereIsNoConnectedSince(t *testing.T) {
	r := newRig(t, rigOptions{})
	r.agents.set(health.Connection{State: health.ConnConnecting, Socket: socket, Since: t0}, nil)
	rep, err := r.svc.Report(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if !rep.Agent.ConnectedSince.IsZero() {
		t.Errorf("ConnectedSince = %v before any connection, want none", rep.Agent.ConnectedSince)
	}
}
