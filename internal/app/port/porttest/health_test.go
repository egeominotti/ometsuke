package porttest_test

import (
	"testing"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/health"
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

func TestFakeHostProbePassesTheContract(t *testing.T) {
	porttest.RunHostProbeContract(t, porttest.HostProbe{Is: health.Host{Release: "6.12.118", Arch: "x86_64", BTF: health.BTFPresent, Known: true}})
	porttest.RunHostProbeContract(t, porttest.HostProbe{})
}
