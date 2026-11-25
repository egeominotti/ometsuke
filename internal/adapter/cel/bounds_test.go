package cel

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/domain/decision"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

func TestTheLengthBoundary(t *testing.T) {
	// `"…" != ""` is 8 characters around the text.
	at := `"` + strings.Repeat("é", MaxLength-8) + `" != ""`
	if n := len([]rune(at)); n != MaxLength {
		t.Fatalf("the expression is %d characters", n)
	}
	if _, err := engine(t).Compile(at); err != nil {
		t.Errorf("Compile of %d characters: %v; want it compiled", MaxLength, err)
	}
	over := `"x` + at[1:]
	if _, err := engine(t).Compile(over); !errors.Is(err, errs.ErrInvalid) || !strings.Contains(err.Error(), "1025") {
		t.Errorf("Compile of %d characters: %v; want errs.ErrInvalid saying 1025", MaxLength+1, err)
	}
}

func TestFactsAreBounded(t *testing.T) {
	big := strings.Repeat("a", MaxFactBytes+1)
	many := func(n int) []ledger.Entry {
		es := make([]ledger.Entry, n)
		for i := range es {
			es[i] = porttest.LabConnect()
		}
		return es
	}
	for what, tc := range map[string]struct {
		change func(*decision.Facts)
		words  string
	}{
		"a long binary":     {func(f *decision.Facts) { f.Entry.Process.Binary = "/tmp/" + big }, "process.binary"},
		"a long argument":   {func(f *decision.Facts) { f.Entry.Args = []string{"x", big} }, "event.args"},
		"many arguments":    {func(f *decision.Facts) { f.Entry.Args = make([]string, MaxListItems+1) }, "event.args"},
		"a long image name": {func(f *decision.Facts) { f.Container.Image = big }, "container.image"},
		"a long entry":      {func(f *decision.Facts) { f.Entries[1].Process.Args = big }, "entries[1].process_args"},
		"too many entries":  {func(f *decision.Facts) { f.Entries = many(MaxEntries + 1) }, "entries"},
		"too much together": {func(f *decision.Facts) {
			f.Entries = many(20)
			for i := range f.Entries {
				f.Entries[i].Process.Args = big[:MaxFactBytes]
			}
		}, "together"},
	} {
		f := porttest.LabFacts()
		tc.change(&f)
		got, err := compile(t, porttest.ExprWritablePath).Eval(t.Context(), f)
		if !errors.Is(err, errs.ErrInvalid) || !strings.Contains(err.Error(), tc.words) {
			t.Errorf("%s: Eval = %v, %v; want errs.ErrInvalid naming %s", what, got, err, tc.words)
		}
	}
	f := porttest.LabFacts()
	f.Entry.Process.Binary = "/tmp/" + big[:MaxFactBytes-len("/tmp/")]
	f.Entry.Args = make([]string, MaxListItems)
	f.Entries = many(MaxEntries)
	if got, err := compile(t, porttest.ExprWritablePath).Eval(t.Context(), f); err != nil || !got {
		t.Errorf("facts at the bounds: Eval = %v, %v; want true", got, err)
	}
}

func TestActivationOfTheLabFacts(t *testing.T) {
	a, err := activation(porttest.LabFacts())
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]any{"kind": "exec", "hook": "", "args": []string{}, "policy": "", "tags": []string{}, "action": "", "severity": "low"}
	if got := a[varEvent]; !reflect.DeepEqual(got, want) {
		t.Errorf("event = %#v; want %#v", got, want)
	}
}
