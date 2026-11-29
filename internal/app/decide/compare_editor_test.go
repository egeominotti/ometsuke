package decide

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/app/spend"
	"github.com/egeominotti/ometsuke/internal/domain/audit"
	"github.com/egeominotti/ometsuke/internal/domain/budget"
	"github.com/egeominotti/ometsuke/internal/domain/decision"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

type memCodec struct {
	parsed map[string]decision.Graph
}

func (m memCodec) Parse(_ string, data []byte) (decision.Graph, error) {
	if g, ok := m.parsed[string(data)]; ok {
		return g, nil
	}
	return decision.Graph{}, errs.Invalid("bad yaml", "unrecognized test yaml")
}
func (memCodec) Format(g decision.Graph) (string, error) {
	return "graph: " + g.Name() + "\n", nil
}

type memWriter struct {
	files map[string]string
}

func (w *memWriter) Write(name, yamlText string) error {
	if w.files == nil {
		w.files = map[string]string{}
	}
	w.files[name] = yamlText
	return nil
}

func TestCompareThresholdsFindsOutcomeDiffs(t *testing.T) {
	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
	store := porttest.NewStore()
	e1 := porttest.MakeEntry(t, porttest.Spec{Kind: ledger.KindExec, Exec: "e1", Container: "c1", Binary: "/tmp/a", At: now})
	e2 := porttest.MakeEntry(t, porttest.Spec{Kind: ledger.KindExec, Exec: "e2", Container: "c1", Binary: "/tmp/b", At: now.Add(time.Second)})
	pin := decision.JudgePin{Name: "jev", Version: "jev-2026-01"}
	g, err := decision.NewGraph(decision.Fields{
		Name:     "tune-test",
		Revision: 1,
		Judge:    pin,
		Enter:    "true",
		Start:    "judge",
		Steps: []decision.Step{
			{
				Name: "judge", Kind: decision.KindJudged, Ask: "Malicious?", Proposition: "Malicious.",
				Evidence:   decision.Evidence{Scope: decision.ScopeContainer, Window: time.Minute, MaxEntries: 10},
				Thresholds: decision.Thresholds{No: 0.2, Yes: 0.85},
				Exits:      map[decision.Answer]string{decision.Yes: "isolate", decision.No: decision.Close, decision.Uncertain: "review"},
			},
			{Name: "isolate", Kind: decision.KindAction, Propose: decision.ProposeIsolate},
			{Name: "review", Kind: decision.KindAction, Propose: decision.ProposeReview},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Do(t.Context(), func(r port.Repos) error {
		if err := porttest.AddEntries(t.Context(), r.Entries(), e1, e2); err != nil {
			return err
		}
		// e1 has p=0.75 (review at yes=0.85, isolate at yes=0.70); e2 has p=0.10 (closed on both).
		if err := r.Evaluations().Record(t.Context(), port.Evaluation{Entry: e1.ID, Graph: "tune-test", Revision: 1, Outcome: decision.ProposeReview, At: now}, []port.JudgmentRow{
			{Entry: e1.ID, Graph: "tune-test", Revision: 1, Step: "judge", Pin: pin, Judged: true, Probability: 0.75, Answer: decision.Uncertain, At: now},
		}); err != nil {
			return err
		}
		return r.Evaluations().Record(t.Context(), port.Evaluation{Entry: e2.ID, Graph: "tune-test", Revision: 1, Outcome: "closed", At: now}, []port.JudgmentRow{
			{Entry: e2.ID, Graph: "tune-test", Revision: 1, Step: "judge", Pin: pin, Judged: true, Probability: 0.10, Answer: decision.No, At: now},
		})
	}); err != nil {
		t.Fatal(err)
	}

	exprs := &porttest.Expressions{Table: map[string]porttest.Expression{
		"true": {Answer: func(decision.Facts) bool { return true }},
	}}
	meter := spend.NewMeter(store, budget.Micros(10_000_000), func() time.Time { return now })
	svc, err := New([]decision.Graph{g}, exprs, nil, &porttest.Screener{}, meter, spend.DefaultPrices(), store, func() time.Time { return now }, Options{}, nil)
	if err != nil {
		t.Fatal(err)
	}

	yesRight := 0.70
	res, err := svc.Compare(t.Context(), CompareRequest{
		LeftGraph:  "tune-test",
		RightGraph: "tune-test",
		RightYesAt: &yesRight,
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.Sampled != 2 || res.Left.Review != 1 || res.Right.Isolate != 1 || res.ChangedCount != 1 || len(res.Diffs) != 1 {
		t.Fatalf("unexpected compare result: %+v", res)
	}
	if res.Diffs[0].LeftOutcome != decision.ProposeReview || res.Diffs[0].RightOutcome != decision.ProposeIsolate {
		t.Fatalf("unexpected diff row: %+v", res.Diffs[0])
	}
}

func TestValidateAndSaveGraphRequiresSealAndHotReloads(t *testing.T) {
	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
	store := porttest.NewStore()
	g1, err := decision.NewGraph(decision.Fields{
		Name: "editable", Revision: 1, Enter: "true", Start: "act",
		Steps: []decision.Step{{Name: "act", Kind: decision.KindAction, Propose: decision.ProposeReview}},
	})
	if err != nil {
		t.Fatal(err)
	}
	g2, err := decision.NewGraph(decision.Fields{
		Name: "editable", Revision: 2, Enter: "true", Start: "act",
		Steps: []decision.Step{{Name: "act", Kind: decision.KindAction, Propose: decision.ProposeIsolate}},
	})
	if err != nil {
		t.Fatal(err)
	}
	rawV2 := "yaml-v2"
	codec := memCodec{parsed: map[string]decision.Graph{rawV2: g2}}
	writer := &memWriter{}
	exprs := &porttest.Expressions{Table: map[string]porttest.Expression{
		"true": {Answer: func(decision.Facts) bool { return true }},
	}}
	var reloaded int
	meter := spend.NewMeter(store, budget.Micros(10_000_000), func() time.Time { return now })
	svc, err := New([]decision.Graph{g1}, exprs, nil, &porttest.Screener{}, meter, spend.DefaultPrices(), store, func() time.Time { return now }, Options{
		Codec: codec, Writer: writer, Operator: "ada",
		OnGraphSaved: func(g decision.Graph) { reloaded = g.Revision() },
	}, nil)
	if err != nil {
		t.Fatal(err)
	}

	if v := svc.ValidateYAML(t.Context(), "broken"); v.Valid || len(v.Problems) == 0 {
		t.Fatalf("expected invalid YAML result, got %+v", v)
	}
	if v := svc.ValidateYAML(t.Context(), rawV2); !v.Valid || v.Revision != 2 || v.Topology == nil {
		t.Fatalf("expected valid YAML result, got %+v", v)
	}

	// Empty reason must fail seal check.
	if _, err := svc.SaveGraph(t.Context(), "editable", rawV2, "   "); !errors.Is(err, errs.ErrSealRequired) {
		t.Fatalf("missing reason = %v, want ErrSealRequired", err)
	}

	saved, err := svc.SaveGraph(t.Context(), "editable", rawV2, "Tighten container isolation route")
	if err != nil {
		t.Fatalf("SaveGraph: %v", err)
	}
	if saved.Revision != 2 || reloaded != 2 || !strings.Contains(writer.files["editable"], "editable") {
		t.Fatalf("unexpected save result: %+v, reloaded=%d, files=%+v", saved, reloaded, writer.files)
	}
	var records []audit.Record
	if err := store.Read(t.Context(), func(r port.Repos) (err error) {
		records, err = r.Audit().Newest(t.Context(), 5)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if len(records) != 1 || records[0].Action != audit.ActGraphEdit || records[0].Detail != "2" || records[0].Actor != audit.Operator("ada") {
		t.Fatalf("unexpected audit record: %+v", records)
	}
}
