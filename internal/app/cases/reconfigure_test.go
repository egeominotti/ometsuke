package cases_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/cases"
	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/domain/budget"
	"github.com/egeominotti/ometsuke/internal/domain/casework"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

func TestEnablingAModelRecoversDraftsAndKeepsInflightModelAndPrice(t *testing.T) {
	f := newExplanationRig(t, nil, 1_000_000)
	ctx := t.Context()
	d := cases.NewDesk(f.s, nil, false)
	f.run(t)
	// A draft left by a previous process waits for a model to be configured.
	if err := f.u.Do(ctx, func(r port.Repos) error {
		return r.Explanations().PutCase(ctx, f.id, "writing", casework.Explanation{})
	}); err != nil {
		t.Fatal(err)
	}
	started, release := make(chan struct{}), make(chan struct{})
	f.s.SetExplainer(porttest.Explainer{ModelName: "claude-opus-5-5", DraftFunc: func(ctx context.Context, b port.Brief) (port.Draft, budget.Usage, error) {
		close(started)
		select {
		case <-release:
		case <-ctx.Done():
			return port.Draft{}, budget.Usage{}, ctx.Err()
		}
		draft, _, err := porttest.Explainer{}.Explain(ctx, b)
		return draft, budget.Usage{InputTokens: 9}, err
	}})
	d.SetConfigured(true)
	select {
	case <-started:
	case <-time.After(3 * time.Second):
		t.Fatal("enabling a model did not resume the unfinished draft")
	}
	f.s.SetExplainer(porttest.Explainer{ModelName: "claude-sonnet-5-5"})
	close(release)
	state, done := f.s.Explanation(ctx, f.id)
	if state != "ready" || done.Model != "claude-opus-5-5" {
		t.Fatalf("draft %q, model %q", state, done.Model)
	}
	if status, _, _ := d.Status(ctx); status == "not configured" {
		t.Fatalf("desk still hides the active budget")
	}
	if err := f.u.Read(ctx, func(r port.Repos) error {
		spent, err := r.Budget().Day(ctx, "2026-11-25")
		if spent != 36 {
			t.Fatalf("draft cost %d, want 36", spent)
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
	f.s.SetExplainer(nil)
	d.SetConfigured(false)
	if status, _, _ := d.Status(ctx); status != "not configured" {
		t.Errorf("desk status %q after disabling", status)
	}
	if _, err := f.s.Ask(ctx, f.id, "What happened?"); !errors.Is(err, errs.ErrNotConfigured) {
		t.Fatalf("disabled model accepted a question: %v", err)
	}
}
