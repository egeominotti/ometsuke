package porttest

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/decision"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

// RunExpressionsContract checks that x satisfies the port.ExpressionEngine
// contract on the shipped graph's expressions and the lab recording.
func RunExpressionsContract(t *testing.T, x port.ExpressionEngine) {
	t.Helper()
	compile := func(t *testing.T, expr string) port.Predicate {
		t.Helper()
		p, err := x.Compile(expr)
		if err != nil {
			t.Fatalf("Compile(%q): %v", expr, err)
		}
		return p
	}
	eval := func(t *testing.T, expr string, f decision.Facts) bool {
		t.Helper()
		got, err := compile(t, expr).Eval(t.Context(), f)
		if err != nil {
			t.Fatalf("Eval(%q): %v", expr, err)
		}
		return got
	}
	t.Run("ShippedExpressionsDeclareStoredInputs", func(t *testing.T) {
		for expr, want := range map[string]port.PredicateInputs{
			ExprEnter: {}, ExprWritablePath: {}, ExprCalledOut: {Entries: true}, ExprConfident: {},
		} {
			if got := compile(t, expr).Inputs(); got != want {
				t.Errorf("inputs for %s = %+v; want %+v", expr, got, want)
			}
		}
	})
	t.Run("LabKworkerd", func(t *testing.T) {
		f := LabFacts()
		for expr, want := range map[string]bool{ExprEnter: true, ExprWritablePath: true, ExprCalledOut: true} {
			if got := eval(t, expr, f); got != want {
				t.Errorf("%s on /tmp/.x/kworkerd = %v; want %v", expr, got, want)
			}
		}
		f.Entries = f.Entries[:1] // without its tcp_connect
		if eval(t, ExprCalledOut, f) {
			t.Errorf("%s without the tcp_connect entry = true; want false", ExprCalledOut)
		}
	})
	t.Run("LabID", func(t *testing.T) {
		f := LabFactsOf("/usr/bin/id")
		for _, expr := range []string{ExprWritablePath, ExprCalledOut} {
			if eval(t, expr, f) {
				t.Errorf("%s on /usr/bin/id = true; want false", expr)
			}
		}
	})
	t.Run("RouteConfidence", func(t *testing.T) {
		for c, want := range map[float64]bool{0.94: true, 0.90: true, 0.52: false} {
			f := LabFacts()
			f.RouteConfidence = c
			if got := eval(t, ExprConfident, f); got != want {
				t.Errorf("%s at %v = %v; want %v", ExprConfident, c, got, want)
			}
		}
	})
	t.Run("TooLongIsInvalid", func(t *testing.T) {
		long := ExprConfident + " && " + strings.Repeat("true && ", 250) + "true"
		if _, err := x.Compile(long); !errors.Is(err, errs.ErrInvalid) {
			t.Errorf("Compile of %d characters: %v; want errs.ErrInvalid", len(long), err)
		}
	})
	t.Run("CancelledContextIsAnError", func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		if got, err := compile(t, ExprWritablePath).Eval(ctx, LabFacts()); err == nil {
			t.Errorf("Eval on a cancelled context = %v, nil; want an error", got)
		}
	})
	t.Run("SafeForConcurrentUse", func(t *testing.T) {
		p := compile(t, ExprWritablePath)
		done := make(chan bool)
		for range 8 {
			go func() {
				got, err := p.Eval(context.Background(), LabFacts())
				done <- got && err == nil
			}()
		}
		for range 8 {
			if !<-done {
				t.Error("a concurrent Eval did not answer true")
			}
		}
	})
}
