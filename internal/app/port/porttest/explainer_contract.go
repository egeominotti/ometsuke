package porttest

import (
	"context"
	"errors"
	"testing"

	"github.com/egeominotti/ometsuke/internal/app/port"
)

// RunExplainerContract uses a synthetic, numbered document. The factory configures
// a local service or the fake to give a valid draft, decline, or truncate its answer.
func RunExplainerContract(t *testing.T, open func(*testing.T, string) port.Explainer) {
	t.Helper()
	b := port.Brief{Proposal: "Review the entry.", Route: []string{"Recorded"}, Document: "<ledger_entries>1. synthetic event</ledger_entries>", Evidence: 1}
	for _, mode := range []string{"ready", "refusal", "max_tokens", "malformed"} {
		t.Run(mode, func(t *testing.T) {
			e := open(t, mode)
			d, u, err := e.Explain(t.Context(), b)
			if mode == "ready" {
				if err != nil || d.Title == "" || len(d.Claims) != 1 || d.Claims[0].Refs[0] != 1 || u.OutputTokens == 0 {
					t.Fatalf("ready: %+v %+v %v", d, u, err)
				}
				claims, _, err := e.Answer(t.Context(), b, "What was recorded?")
				if err != nil || len(claims) != 1 {
					t.Fatalf("answer: %+v %v", claims, err)
				}
			} else if err == nil || (mode == "refusal" && !errors.Is(err, port.ErrDeclined)) {
				t.Fatalf("%s: %v", mode, err)
			}
		})
	}
	t.Run("cancelled", func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		_, _, err := open(t, "ready").Explain(ctx, b)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("got %v", err)
		}
	})
}
