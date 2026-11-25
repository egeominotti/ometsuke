package porttest

import (
	"context"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/health"
)

// RunHostProbeContract checks that p satisfies port.HostProbe: it answers
// at once and the same each time, also on an ended context; a known host
// names its release and machine, and an unknown one says nothing else.
func RunHostProbeContract(t *testing.T, p port.HostProbe) {
	t.Helper()
	t.Run("KnownNamesTheKernelUnknownNothing", func(t *testing.T) {
		h := p.Host(context.Background())
		if h.Known && (h.Release == "" || h.Arch == "") {
			t.Errorf("a known host without its release or machine: %+v", h)
		}
		if !h.Known && (h.Release != "" || h.Arch != "" || h.BTF != health.BTFUnread) {
			t.Errorf("an unknown host that says something: %+v", h)
		}
	})
	t.Run("TheSameEachTime", func(t *testing.T) {
		if a, b := p.Host(context.Background()), p.Host(context.Background()); a != b {
			t.Errorf("Host = %+v, then %+v", a, b)
		}
	})
	t.Run("AnswersOnAnEndedContextAtOnce", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		start := time.Now()
		if got, want := p.Host(ctx), p.Host(context.Background()); got != want {
			t.Errorf("Host on an ended context = %+v, want %+v", got, want)
		}
		if d := time.Since(start); d > time.Second {
			t.Errorf("Host took %v", d)
		}
	})
}
