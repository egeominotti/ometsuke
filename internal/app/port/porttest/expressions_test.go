package porttest_test

import (
	"testing"

	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
)

func TestExpressionsFakeMeetsContract(t *testing.T) {
	porttest.RunExpressionsContract(t, porttest.NewExpressions())
}
