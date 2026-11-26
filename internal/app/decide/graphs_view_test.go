package decide_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

func TestGraphsDrawLongestPathAndActualExits(t *testing.T) {
	h := setup(t, nil, 0, "to-person")
	v, err := h.s.View(t.Context(), "screen")
	if err != nil {
		t.Fatal(err)
	}
	if len(v.Graphs) != 1 || !v.Graphs[0].Selected || v.Graphs[0].To != "/graphs?graph=screen" || !strings.Contains(v.Graphs[0].Note, "not judging: set TYPESAFE_API_KEY") {
		t.Fatalf("tabs %+v", v.Graphs)
	}
	if len(v.Steps) != 5 {
		t.Fatalf("steps %+v", v.Steps)
	}
	// The fixture lists its review action before isolate, so the equal-length
	// branches at the final predicate draw the no exit.
	for i, want := range []string{"yes", "yes", "yes", "no"} {
		s := v.Steps[i]
		if s.Onward != want {
			t.Errorf("step %d onward %q", i, s.Onward)
		}
	}
	if len(v.Steps[0].Exits) != 1 || v.Steps[0].Exits[0].Then != "record and close" || v.Steps[1].Rule != "no at 0.15, yes at 0.85" || !v.Steps[1].Selected || !v.Steps[4].Action || v.Steps[4].Exits[0].Then != "record the decision" {
		t.Fatalf("steps %+v", v.Steps)
	}
	if v.Question.Judge != "jev 1" || v.Question.Low != "0.15" || v.Answers.BarLabel != "0 no, 0 uncertain, 0 yes" {
		t.Fatalf("question %+v, answers %+v", v.Question, v.Answers)
	}
	if _, err = h.s.View(t.Context(), "missing"); !errors.Is(err, errs.ErrNotFound) {
		t.Fatalf("missing graph: %v", err)
	}
}
