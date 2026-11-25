package graphfile_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/egeominotti/ometsuke/internal/adapter/graphfile"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

// base is a valid graph whose lines the cases below change.
const base = `graph: words
revision: 1
judge: {name: jev, version: jev-1.14.0}
enter: {when: 'true', settle: 3s}
start: dropped
steps:
  dropped:
    kind: judged
    ask: Was it dropped?
    proposition: It was dropped.
    evidence: {scope: process-tree, window: 60s, max_entries: 40}
    no_at: 0.15
    yes_at: 0.85
    yes: to-a-person
    no: close
    uncertain: to-a-person
    says: {yes: dropped}
  to-a-person: {kind: action, ask: Bring it to a person, propose: review}
`

func TestRefusalsAreWords(t *testing.T) {
	for what, tc := range map[string]struct {
		old, new string
		words    []string
	}{
		"top level": {"start: dropped", "start: dropped\nneeds_seal: true",
			[]string{"line 6", `unknown key "needs_seal"`, "at the top level"}},
		"judge": {"version: jev-1.14.0}", "version: jev-1.14.0, alias: x}",
			[]string{"line 3", `unknown key "alias"`, "in judge"}},
		"enter": {"settle: 3s}", "settle: 3s, after: 1s}",
			[]string{"line 4", `unknown key "after"`, "in enter"}},
		"step": {"    no_at: 0.15", "    rule: x\n    no_at: 0.15",
			[]string{"line 12", `unknown key "rule"`, `in step "dropped"`}},
		"evidence": {"max_entries: 40}", "max_entries: 40, limit: 3}",
			[]string{"line 11", `unknown key "limit"`, `in evidence of step "dropped"`}},
		"says": {"says: {yes: dropped}", "says: {yes: dropped, maybe: hm}",
			[]string{"line 17", `unknown key "maybe"`, `in says of step "dropped"`}},
		"a wrong type": {"revision: 1", "revision: one",
			[]string{"line 2", "not a whole number"}},
		"a wrong duration": {"settle: 3s}", "settle: soon}",
			[]string{"line 4", "not a duration"}},
		"not yaml": {"graph: words", "graph: [words",
			[]string{"line "}},
	} {
		data := strings.Replace(base, tc.old, tc.new, 1)
		if data == base {
			t.Fatalf("%s: the case changes nothing", what)
		}
		_, err := graphfile.Parse("words.yaml", []byte(data))
		if !errors.Is(err, errs.ErrInvalid) {
			t.Errorf("%s: %v; want errs.ErrInvalid", what, err)
			continue
		}
		msg := err.Error()
		for _, w := range append(tc.words, "words.yaml") {
			if !strings.Contains(msg, w) {
				t.Errorf("%s: %q does not say %q", what, msg, w)
			}
		}
		for _, noise := range []string{"graphfile.", "construct errors", ": yaml:", "time.Duration"} {
			if strings.Contains(msg, noise) {
				t.Errorf("%s: %q holds %q", what, msg, noise)
			}
		}
	}
	if _, err := graphfile.Parse("empty.yaml", nil); err == nil || strings.Contains(err.Error(), "line 0") ||
		strings.Contains(err.Error(), ": yaml:") || !strings.Contains(err.Error(), "no documents") {
		t.Errorf("an empty file: %v; want it said without a line or the package's prefix", err)
	}
	if _, err := graphfile.Parse("words.yaml", []byte(base)); err != nil {
		t.Errorf("the base graph: %v", err)
	}
}
