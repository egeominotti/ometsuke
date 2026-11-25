package porttest

import (
	"errors"
	"testing"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/health"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

// RunAgentContract checks that the agents dial opens satisfy port.Agent.
// Each one is a new connection whose every stream yields want and then ends,
// like a recording; want holds at least two entries and nothing that is not
// an entry, so one pass receives len(want) events. dial closes the agent when
// the test ends.
func RunAgentContract(t *testing.T, dial func(t *testing.T) port.Agent, want []ledger.Entry) {
	t.Helper()
	t.Run("EventSource", func(t *testing.T) {
		RunEventSourceContract(t, dial(t), want)
	})
	t.Run("CountsWhatItReceived", func(t *testing.T) {
		a := dial(t)
		if got := a.Stream(); got != (health.Stream{}) {
			t.Errorf("a new connection's Stream() = %+v, want zero", got)
		}
		if n := drain(t, a); n != len(want) {
			t.Fatalf("one pass yielded %d entries, want %d", n, len(want))
		}
		if got, w := a.Stream(), (health.Stream{Received: uint64(len(want))}); got != w {
			t.Errorf("Stream() = %+v, want %+v", got, w)
		}
	})
	t.Run("Info", func(t *testing.T) {
		info, err := dial(t).Info(t.Context())
		if err != nil {
			t.Fatalf("Info: %v", err)
		}
		if info.Version == "" {
			t.Error("Info().Version is empty")
		}
		for i, p := range info.Probes {
			if p.Name == "" {
				t.Errorf("probe %d has no name", i)
			}
		}
	})
	t.Run("AClosedAgentIsUnavailable", func(t *testing.T) {
		a := dial(t)
		if err := a.Close(); err != nil {
			t.Fatalf("Close: %v", err)
		}
		if err := a.Close(); err != nil {
			t.Errorf("a second Close: %v, want nil", err)
		}
		if _, err := a.Info(t.Context()); !errors.Is(err, errs.ErrUnavailable) {
			t.Errorf("Info after Close = %v, want ErrUnavailable", err)
		}
		if got := streamErrors(t, a, nil); len(got) != 1 || !isUnavailable(got[0]) {
			t.Errorf("Events after Close yielded errors %v, want one ErrUnavailable", got)
		}
	})
}

// RunAgentBreakContract checks what a broken stream does. open returns a new
// connection whose streams yield some entries and then stay open, and brk,
// which breaks every open stream as a restarting agent would. open closes the
// agent when the test ends.
func RunAgentBreakContract(t *testing.T, open func(t *testing.T) (a port.Agent, brk func())) {
	t.Helper()
	t.Run("ABrokenStreamYieldsOneErrorAndEnds", func(t *testing.T) {
		a, brk := open(t)
		if got := streamErrors(t, a, brk); len(got) != 1 || !isUnavailable(got[0]) {
			t.Errorf("a broken stream yielded errors %v, want exactly one ErrUnavailable", got)
		}
	})
	t.Run("TheConnectionServesANewStreamAfterABreak", func(t *testing.T) {
		a, brk := open(t)
		streamErrors(t, a, brk)
		n := 0
		finishes(t, func() {
			for _, err := range a.Events(t.Context()) {
				if err != nil {
					t.Errorf("the next stream yielded %v", err)
				}
				n++
				break
			}
		})
		if n != 1 {
			t.Errorf("the next stream yielded %d entries before the consumer stopped, want 1", n)
		}
	})
}

// drain reads one whole pass of a's events and returns how many entries it
// yielded; an error fails the test.
func drain(t *testing.T, a port.Agent) int {
	t.Helper()
	n := 0
	finishes(t, func() {
		for _, err := range a.Events(t.Context()) {
			if err != nil {
				t.Errorf("Events yielded %v", err)
				return
			}
			n++
		}
	})
	return n
}

// streamErrors reads one stream of a to its end and returns the errors it
// yielded. When brk is not nil, it is called once the first entry arrived;
// the stream must then end within 5 s.
func streamErrors(t *testing.T, a port.Agent, brk func()) []error {
	t.Helper()
	var failures []error
	broke := false
	finishes(t, func() {
		for _, err := range a.Events(t.Context()) {
			if err != nil {
				failures = append(failures, err)
				continue
			}
			if brk != nil && !broke {
				broke = true
				go brk()
			}
		}
	})
	if brk != nil && !broke {
		t.Error("the stream ended before its first entry")
	}
	return failures
}

func isUnavailable(err error) bool { return errors.Is(err, errs.ErrUnavailable) }
