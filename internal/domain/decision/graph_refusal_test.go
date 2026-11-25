package decision_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/decision"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

// chain is n steps that start at in-image: n-1 reads in a line, each closing
// on no, then an action.
func chain(n int) []decision.Step {
	name := func(i int) string {
		if i == 0 {
			return "in-image"
		}
		return fmt.Sprintf("s%d", i)
	}
	steps := make([]decision.Step, 0, n)
	for i := range n - 1 {
		steps = append(steps, decision.Step{
			Name: name(i), Kind: decision.KindRead, Expr: "true",
			Exits: map[decision.Answer]string{decision.Yes: name(i + 1), decision.No: decision.Close},
		})
	}
	return append(steps, decision.Step{Name: name(n - 1), Kind: decision.KindAction, Propose: decision.ProposeReview})
}

func TestNewGraphRefuses(t *testing.T) {
	const judged, read, check, action = 1, 0, 3, 4
	tests := []struct {
		name   string
		change func(*decision.Fields)
		names  string // the step or graph the message must name
	}{
		{"a graph name with capitals", func(f *decision.Fields) { f.Name = "Exec" }, "Exec"},
		{"an empty graph name", func(f *decision.Fields) { f.Name = "" }, `graph ""`},
		{"a step name with an underscore", func(f *decision.Fields) {
			f.Steps[read].Name, f.Start = "in_image", "in_image"
		}, "in_image"},
		{"a step name of 64 characters", func(f *decision.Fields) {
			f.Steps[read].Name = strings.Repeat("a", 64)
			f.Start = f.Steps[read].Name
		}, strings.Repeat("a", 64)},
		{"a step name that starts with a dash", func(f *decision.Fields) { f.Steps[read].Name = "-x" }, "-x"},
		{"revision 0", func(f *decision.Fields) { f.Revision = 0 }, "exec-in-container"},
		{"no steps", func(f *decision.Fields) { f.Steps = nil }, "exec-in-container"},
		{"33 steps", func(f *decision.Fields) { f.Steps = chain(33) }, "exec-in-container"},
		{"two steps of one name", func(f *decision.Fields) { f.Steps[check].Name = "called-out" }, "called-out"},
		{"a step named close", func(f *decision.Fields) { f.Steps[action].Name = "close" }, "close"},
		{"an unknown kind", func(f *decision.Fields) { f.Steps[read].Kind = "investigated" }, "in-image"},
		{"a start that is no step", func(f *decision.Fields) { f.Start = "parent-shell" }, "parent-shell"},
		{"a read without expr", func(f *decision.Fields) { f.Steps[read].Expr = "" }, "in-image"},
		{"a check without expr", func(f *decision.Fields) { f.Steps[check].Expr = "" }, "confident"},
		{"a read without a no exit", func(f *decision.Fields) { delete(f.Steps[read].Exits, decision.No) }, "in-image"},
		{"a check without a yes exit", func(f *decision.Fields) { delete(f.Steps[check].Exits, decision.Yes) }, "confident"},
		{"a read with an uncertain exit", func(f *decision.Fields) {
			f.Steps[read].Exits[decision.Uncertain] = decision.Close
		}, "in-image"},
		{"a judged step without a proposition", func(f *decision.Fields) { f.Steps[judged].Proposition = " " }, "downloaded"},
		{"crossed thresholds", func(f *decision.Fields) {
			f.Steps[judged].Thresholds = decision.Thresholds{No: 0.9, Yes: 0.1}
		}, "downloaded"},
		{"missing thresholds", func(f *decision.Fields) { f.Steps[judged].Thresholds = decision.Thresholds{} }, "downloaded"},
		{"an unknown scope", func(f *decision.Fields) { f.Steps[judged].Evidence.Scope = "host" }, "downloaded"},
		{"a window under 1 s", func(f *decision.Fields) {
			f.Steps[judged].Evidence.Window = 999 * time.Millisecond
		}, "downloaded"},
		{"a window over 1 h", func(f *decision.Fields) {
			f.Steps[judged].Evidence.Window = time.Hour + time.Second
		}, "downloaded"},
		{"no entries", func(f *decision.Fields) { f.Steps[judged].Evidence.MaxEntries = 0 }, "downloaded"},
		{"41 entries", func(f *decision.Fields) { f.Steps[judged].Evidence.MaxEntries = 41 }, "downloaded"},
		{"a judged step without an uncertain exit", func(f *decision.Fields) {
			delete(f.Steps[judged].Exits, decision.Uncertain)
		}, "downloaded"},
		{"a judged step with another exit", func(f *decision.Fields) {
			f.Steps[judged].Exits["maybe"] = decision.Close
		}, "downloaded"},
		{"an action with an exit", func(f *decision.Fields) {
			f.Steps[action].Exits = map[decision.Answer]string{decision.Yes: decision.Close}
		}, "propose-isolate"},
		{"an action without a proposal", func(f *decision.Fields) { f.Steps[action].Propose = "" }, "propose-isolate"},
		{"an unknown proposal", func(f *decision.Fields) { f.Steps[action].Propose = "delete-container" }, "propose-isolate"},
		{"an exit to no step", func(f *decision.Fields) { f.Steps[read].Exits[decision.Yes] = "parent-shell" }, "in-image"},
		{"an empty exit", func(f *decision.Fields) { f.Steps[check].Exits[decision.No] = "" }, "confident"},
		{"a cycle", func(f *decision.Fields) { f.Steps[check].Exits[decision.No] = "in-image" }, "in-image"},
		{"a step that cannot be reached", func(f *decision.Fields) {
			f.Steps = append(f.Steps, decision.Step{Name: "propose-kill", Kind: decision.KindAction, Propose: decision.ProposeKill})
		}, "propose-kill"},
		{"no action can be reached", func(f *decision.Fields) {
			f.Steps[check].Exits[decision.Yes] = decision.Close
			f.Steps = f.Steps[:action]
		}, "in-image"},
		{"a negative settle", func(f *decision.Fields) { f.Settle = -time.Second }, "exec-in-container"},
		{"a settle over 60 s", func(f *decision.Fields) { f.Settle = time.Minute + time.Millisecond }, "exec-in-container"},
		{"words for an answer the step has no exit for", func(f *decision.Fields) {
			f.Steps[read].Says = map[decision.Answer]string{decision.Uncertain: "may be"}
		}, "in-image"},
		{"words over 40 characters", func(f *decision.Fields) {
			f.Steps[judged].Says[decision.Yes] = strings.Repeat("w", 41)
		}, "downloaded"},
		{"words for an action", func(f *decision.Fields) {
			f.Steps[action].Says = map[decision.Answer]string{decision.Yes: "isolated"}
		}, "propose-isolate"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := docGraph()
			tt.change(&f)
			_, err := decision.NewGraph(f)
			if !errors.Is(err, errs.ErrInvalid) {
				t.Fatalf("NewGraph = %v, want ErrInvalid", err)
			}
			t.Log(err)
			want := tt.names
			if !strings.Contains(want, `"`) {
				want = `"` + want + `"`
			}
			if !strings.Contains(err.Error(), want) {
				t.Errorf("NewGraph = %q, want it to name %s", err, want)
			}
		})
	}
}

func TestNewGraphAcceptsWordsOf40Characters(t *testing.T) {
	f := docGraph()
	f.Steps[1].Says[decision.Uncertain] = strings.Repeat("語", 40)
	if _, err := decision.NewGraph(f); err != nil {
		t.Errorf("40 characters of words: %v", err)
	}
}
