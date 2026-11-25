package porttest_test

import (
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

func TestSourceFakeMeetsContract(t *testing.T) {
	at := time.Date(2026, 11, 25, 10, 0, 0, 0, time.UTC)
	var es []ledger.Entry
	for i, exec := range []ledger.ExecID{"a", "b", "c"} {
		es = append(es, porttest.MakeEntry(t, porttest.Spec{Kind: ledger.KindExec, Exec: exec, At: at.Add(time.Duration(i) * time.Second)}))
	}
	porttest.RunEventSourceContract(t, porttest.Source(es...), es)
}
