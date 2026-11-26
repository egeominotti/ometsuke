package porttest_test

import (
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"testing"
)

func TestAlertSinkContract(t *testing.T) {
	porttest.RunAlertSinkContract(t, &porttest.AlertSink{}, "https://example.test")
}
