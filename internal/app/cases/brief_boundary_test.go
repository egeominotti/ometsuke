package cases_test

import (
	"context"
	"strings"
	"testing"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/domain/budget"
	"github.com/egeominotti/ometsuke/internal/domain/casework"
	"github.com/egeominotti/ometsuke/internal/domain/decision"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

// An event's display name belongs inside the screened evidence envelope.
// The model still receives the graph's proposal outside that envelope.
func TestCaseBriefKeepsContainerNamesInTheEvidenceDocument(t *testing.T) {
	const name = "synthetic-container-marker"
	var brief port.Brief
	f := newExplanationRig(t, porttest.Explainer{AnswerFunc: func(_ context.Context, b port.Brief, _ string) ([]casework.Claim, budget.Usage, error) {
		brief = b
		return []casework.Claim{{Text: "Recorded evidence", Refs: []int{1}}}, budget.Usage{}, nil
	}}, 1_000_000)
	ctx := t.Context()
	err := f.u.Do(ctx, func(r port.Repos) error {
		c, err := r.Cases().Get(ctx, f.id)
		if err != nil {
			return err
		}
		c.Propose = decision.ProposeIsolate
		c.Container = "container-id"
		c.ContainerName = name
		if err := r.Containers().Put(ctx, ledger.Container{ID: c.Container, Name: name}); err != nil {
			return err
		}
		return r.Cases().Put(ctx, c)
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = f.s.Ask(ctx, f.id, "What was recorded?"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(brief.Document, name) || !strings.Contains(strings.ToLower(brief.Proposal), "isolate") {
		t.Fatal("missing evidence or proposal")
	}
	if strings.Contains(brief.Proposal, name) {
		t.Fatal("the event container name was copied into the model prompt outside its evidence document")
	}
}
