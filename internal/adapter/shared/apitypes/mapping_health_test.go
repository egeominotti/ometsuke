package apitypes_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/shared/apitypes"
	"github.com/egeominotti/ometsuke/internal/app/healths"
	"github.com/egeominotti/ometsuke/internal/app/words"
)

func TestAReportMapsFieldByField(t *testing.T) {
	at := time.Date(2026, 11, 25, 13, 41, 0, 0, time.UTC)
	since := time.Date(2026, 11, 25, 6, 12, 40, 0, time.FixedZone("x", 3600))
	got, err := json.Marshal(apitypes.FromReport(healths.Report{
		Summary: words.Sentence{words.Text("Tetragon is connected and keeping up.")},
		Stages: []healths.StageRow{
			{Stage: "Kernel ring buffer", What: "w", Load: "6,180 received", Lost: 3, LostAt: at, Tone: words.Warning},
			{Stage: "Ometsuke ledger", What: "x", Load: "1 in 15 minutes", Tone: words.Success},
		},
		KernelLine: "Linux 6.8.0, arm64, BTF present",
		Probes:     []healths.ProbeRow{{Name: "Kill a process", Note: "signal helper", State: "available", Tone: words.Success}},
		Agent: healths.AgentRows{
			Version: "Tetragon 1.8.0", Socket: "unix:///s", ConnectedSince: since,
			Rows:        []healths.AgentRow{{Label: "Event filter", Value: "none", Mono: true}},
			NoticeTitle: "t", NoticeText: "n",
		},
	}))
	if err != nil {
		t.Fatal(err)
	}
	want := `{"agent":{"connected_since":"2026-11-25T05:12:40Z","notice":{"text":"n","title":"t"},"rows":[{"label":"Event filter","mono":true,"value":"none"}],"socket":"unix:///s","version":"Tetragon 1.8.0"},` +
		`"kernel":{"line":"Linux 6.8.0, arm64, BTF present","probes":[{"name":"Kill a process","note":"signal helper","state":"available","tone":"success"}]},` +
		`"stages":[{"load":"6,180 received","lost":{"at":"2026-11-25T13:41:00Z","count":3},"stage":"Kernel ring buffer","tone":"warning","what":"w"},` +
		`{"load":"1 in 15 minutes","lost":{"at":null,"count":0},"stage":"Ometsuke ledger","tone":"success","what":"x"}],` +
		`"summary":[{"kind":"text","text":"Tetragon is connected and keeping up."}]}`
	if string(got) != want {
		t.Errorf("report =\n%s\nwant\n%s", got, want)
	}
}

func TestAnEmptyReportHasArraysNotNulls(t *testing.T) {
	got, _ := json.Marshal(apitypes.FromReport(healths.Report{}))
	want := `{"agent":{"notice":{"text":"","title":""},"rows":[],"socket":"","version":""},"kernel":{"line":"","probes":[]},"stages":[],"summary":[]}`
	if string(got) != want {
		t.Errorf("report = %s, want %s", got, want)
	}
}

func TestInstrumentsMapOnlyWhatIsKnown(t *testing.T) {
	got, _ := json.Marshal(apitypes.FromInstruments(healths.Instruments{}))
	if string(got) != `{}` {
		t.Errorf("no instruments = %s", got)
	}
	e, b, w := "1 of 5 policies", "12% of today's cap", 2
	got, _ = json.Marshal(apitypes.FromInstruments(healths.Instruments{
		Tetragon:  &healths.Reading{Text: "1.8.0 connected", Tone: words.Success},
		Lost:      &healths.Reading{Text: "3", Tone: words.Warning},
		Enforcing: &e, Budget: &b, Waiting: &w,
	}))
	want := `{"budget":"12% of today's cap","enforcing":"1 of 5 policies","lost":{"text":"3","tone":"warning"},"tetragon":{"text":"1.8.0 connected","tone":"success"},"waiting":2}`
	if string(got) != want {
		t.Errorf("instruments = %s, want %s", got, want)
	}
}

func TestAClauseIsAnOverview(t *testing.T) {
	got, _ := json.Marshal(apitypes.FromClause(nil))
	if string(got) != `{"clause":[]}` {
		t.Errorf("empty clause = %s", got)
	}
}

func TestConnectedSinceIsLeftOutUntilTheFirstConnection(t *testing.T) {
	got, _ := json.Marshal(apitypes.FromReport(healths.Report{}).Agent)
	if string(got) != `{"notice":{"text":"","title":""},"rows":[],"socket":"","version":""}` {
		t.Errorf("agent = %s", got)
	}
}
