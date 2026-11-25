package porttest_test

import (
	"testing"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

func TestFakeLossMeterPassesTheContract(t *testing.T) {
	porttest.RunLossMeterContract(t, func(_ *testing.T, s porttest.MeterState) port.LossMeter {
		m := porttest.NewLossMeter()
		m.Set(s.Loss)
		if s.Down {
			m.Fail(errs.Unavailable("Tetragon's metrics did not answer", "down"))
		}
		return m
	})
}
