package graphfile_test

import (
	"testing"

	"github.com/egeominotti/ometsuke/internal/adapter/graphfile"
	"github.com/egeominotti/ometsuke/internal/domain/decision"
)

func TestParseInvestigatedStepYAML(t *testing.T) {
	const raw = `graph: investigated-sample
revision: 1
about: Investigate suspicious shells before operator review.
enter:
  when: 'entry.kind == "exec"'
  settle: 2s
start: inspect
steps:
  inspect:
    kind: investigated
    ask: Does the command lineage indicate malicious intent?
    proposition: The process tree matches an interactive reverse shell.
    evidence:
      scope: process-tree
      window: 1m
      max_entries: 25
    yes: isolate
    no: close
    uncertain: review
  isolate:
    kind: action
    ask: Isolate container
    propose: isolate-container
  review:
    kind: action
    ask: Operator review
    propose: review
`
	g, err := graphfile.Parse("investigated-sample.yaml", []byte(raw))
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}
	step, ok := g.Step("inspect")
	if !ok || step.Kind != decision.KindInvestigated || step.Evidence.MaxEntries != 25 {
		t.Fatalf("unexpected step %+v (ok=%v)", step, ok)
	}
}
