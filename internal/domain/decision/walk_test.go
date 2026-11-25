package decision_test

import (
	"context"
	"errors"
	"math"
	"testing"

	"github.com/egeominotti/ometsuke/internal/domain/decision"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

// script is an oracle that answers from tables by step name and records
// the facts each step was asked with.
type script struct {
	reads  map[string]bool
	judges map[string]decision.Judgment
	fail   map[string]error
	seen   map[string]decision.Facts
}

func (s *script) Read(_ context.Context, st decision.Step, f decision.Facts) (bool, error) {
	s.seen[st.Name] = f
	if err := s.fail[st.Name]; err != nil {
		return false, err
	}
	return s.reads[st.Name], nil
}

func (s *script) Judge(_ context.Context, st decision.Step, f decision.Facts) (decision.Judgment, error) {
	s.seen[st.Name] = f
	if err := s.fail[st.Name]; err != nil {
		return decision.Judgment{}, err
	}
	return s.judges[st.Name], nil
}

var pin = decision.JudgePin{Name: "jev", Version: "jev-1.13.0"}

// mockupCase answers as the mockup's case: not in the image, downloaded at
// 0.94, called out, confident.
func mockupCase() *script {
	return &script{
		reads:  map[string]bool{"in-image": false, "called-out": true, "confident": true},
		judges: map[string]decision.Judgment{"downloaded": {Judged: true, Probability: 0.94, Pin: pin}},
		fail:   map[string]error{},
		seen:   map[string]decision.Facts{},
	}
}

func walk(t *testing.T, o decision.Oracle) (decision.Route, decision.Outcome, error) {
	t.Helper()
	g, err := decision.NewGraph(docGraph())
	if err != nil {
		t.Fatal(err)
	}
	return decision.Walk(t.Context(), g, decision.Facts{RouteConfidence: 0.5}, o)
}

func TestWalkTheMockupsCase(t *testing.T) {
	o := mockupCase()
	r, out, err := walk(t, o)
	if err != nil {
		t.Fatalf("Walk: %v", err)
	}
	if out != (decision.Outcome{Propose: decision.ProposeIsolate, Step: "propose-isolate"}) {
		t.Errorf("Outcome = %+v", out)
	}
	want := []struct {
		step   string
		answer decision.Answer
	}{{"in-image", decision.No}, {"downloaded", decision.Yes}, {"called-out", decision.Yes}, {"confident", decision.Yes}}
	if len(r.Hops) != len(want) {
		t.Fatalf("%d hops, want %d: %+v", len(r.Hops), len(want), r.Hops)
	}
	for i, w := range want {
		if h := r.Hops[i]; h.Step != w.step || h.Answer != w.answer || h.Ask == "" {
			t.Errorf("hop %d = %+v, want %s %s", i, h, w.step, w.answer)
		}
	}
	if j := r.Hops[1].Judgment; j == nil || j.Probability != 0.94 || j.Pin != pin || r.Hops[1].Kind != decision.KindJudged {
		t.Errorf("judged hop = %+v", r.Hops[1])
	}
	if r.Hops[0].Judgment != nil {
		t.Errorf("read hop carries a judgment: %+v", r.Hops[0].Judgment)
	}
	if c := r.Confidence(); math.Abs(c-0.94) > 1e-9 || r.Uncertain() {
		t.Errorf("Confidence() = %v, Uncertain() = %v", c, r.Uncertain())
	}
	if got := o.seen["confident"].RouteConfidence; math.Abs(got-0.94) > 1e-9 {
		t.Errorf("the check saw RouteConfidence %v, want 0.94", got)
	}
	if got := o.seen["in-image"].RouteConfidence; got != 1 {
		t.Errorf("the first read saw RouteConfidence %v, want 1", got)
	}
}

func TestWalkNotJudgedGoesDownUncertain(t *testing.T) {
	o := mockupCase()
	o.judges["downloaded"] = decision.Judgment{Why: "no-judge"}
	r, out, err := walk(t, o)
	if err != nil {
		t.Fatalf("Walk: %v", err)
	}
	if !out.Closed || out.Propose != "" {
		t.Errorf("Outcome = %+v, want closed by the uncertain exit", out)
	}
	if len(r.Hops) != 2 {
		t.Fatalf("hops = %+v", r.Hops)
	}
	h := r.Hops[1]
	if h.Answer != decision.Uncertain || h.Judgment == nil || h.Judgment.Judged || h.Judgment.Why != "no-judge" {
		t.Errorf("hop = %+v, judgment %+v", h, h.Judgment)
	}
	if !r.Uncertain() || r.Confidence() != 0 {
		t.Errorf("Uncertain() = %v, Confidence() = %v", r.Uncertain(), r.Confidence())
	}
}

func TestWalkCloses(t *testing.T) {
	o := mockupCase()
	o.reads["in-image"] = true
	r, out, err := walk(t, o)
	if err != nil {
		t.Fatalf("Walk: %v", err)
	}
	if out != (decision.Outcome{Closed: true}) || len(r.Hops) != 1 || r.Hops[0].Answer != decision.Yes {
		t.Errorf("Outcome = %+v, hops %+v", out, r.Hops)
	}
	if _, asked := o.seen["downloaded"]; asked {
		t.Error("the judge was asked after the route closed")
	}
}

func TestWalkJudgedNoAndUncertain(t *testing.T) {
	for p, want := range map[float64]decision.Answer{0.1: decision.No, 0.5: decision.Uncertain} {
		o := mockupCase()
		o.judges["downloaded"] = decision.Judgment{Judged: true, Probability: p, Pin: pin}
		r, out, err := walk(t, o)
		if err != nil || !out.Closed || len(r.Hops) != 2 || r.Hops[1].Answer != want {
			t.Errorf("p %v: %+v, %+v, %v, want %s then close", p, r.Hops, out, err, want)
		}
	}
}

func TestWalkReturnsTheOraclesError(t *testing.T) {
	boom := errors.New("expression failed")
	o := mockupCase()
	o.fail["called-out"] = boom
	r, out, err := walk(t, o)
	if !errors.Is(err, boom) {
		t.Fatalf("Walk = %v, want the oracle's error", err)
	}
	if out != (decision.Outcome{}) {
		t.Errorf("Outcome = %+v, want none", out)
	}
	if len(r.Hops) != 2 || r.Hops[0].Step != "in-image" || r.Hops[1].Step != "downloaded" {
		t.Errorf("hops = %+v, want the two before the error", r.Hops)
	}
}

func TestWalkRefusesAProbabilityOutOfRange(t *testing.T) {
	for _, p := range []float64{-0.01, 1.01, math.NaN(), math.Inf(1)} {
		o := mockupCase()
		o.judges["downloaded"] = decision.Judgment{Judged: true, Probability: p, Pin: pin}
		r, _, err := walk(t, o)
		if !errors.Is(err, errs.ErrInvalid) || len(r.Hops) != 1 {
			t.Errorf("p %v: %v with %d hops, want ErrInvalid after one", p, err, len(r.Hops))
		}
	}
}

func TestWalkStopsWhenTheContextEnds(t *testing.T) {
	g, err := decision.NewGraph(docGraph())
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	r, _, err := decision.Walk(ctx, g, decision.Facts{}, mockupCase())
	if !errors.Is(err, context.Canceled) || len(r.Hops) != 0 {
		t.Errorf("Walk = %v with %d hops, want context.Canceled and none", err, len(r.Hops))
	}
}

func TestWalkOfTheZeroGraph(t *testing.T) {
	_, _, err := decision.Walk(t.Context(), decision.Graph{}, decision.Facts{}, mockupCase())
	if !errors.Is(err, errs.ErrInvalid) {
		t.Errorf("Walk of the zero graph = %v, want ErrInvalid", err)
	}
}
