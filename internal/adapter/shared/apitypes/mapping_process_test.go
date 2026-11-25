package apitypes_test

import (
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/shared/apitypes"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

func TestFromProcessLifeFields(t *testing.T) {
	p := ledger.Process{
		ExecID: "old", Cwd: "/srv", AUID: new(uint32(4294967295)),
		Exited: at, ReplacedBy: "new",
	}
	got := fields(t, apitypes.FromProcess(p))
	for name, want := range map[string]string{
		"cwd": `"/srv"`, "auid": "4294967295", "replaced_by": `"new"`, "exit_status": "null",
	} {
		if got[name] != want {
			t.Errorf("%s = %s, want %s", name, got[name], want)
		}
	}
	p = ledger.Process{ExecID: "x", Exited: at, ExitStatus: new(uint32(127))}
	got = fields(t, apitypes.FromProcess(p))
	for name, want := range map[string]string{
		"cwd": `""`, "auid": "null", "replaced_by": "null", "exit_status": "127",
	} {
		if got[name] != want {
			t.Errorf("%s = %s, want %s", name, got[name], want)
		}
	}
}

func TestFromEntryExitStatus(t *testing.T) {
	exit := porttest.MakeEntry(t, porttest.Spec{Kind: ledger.KindExit, Exec: "x", At: at})
	exit.ExitStatus = new(uint32(0))
	if got := fields(t, apitypes.FromEntry(exit)); got["exit_status"] != "0" {
		t.Errorf("exit entry: exit_status = %s, want 0", got["exit_status"])
	}
	exec := porttest.MakeEntry(t, porttest.Spec{Kind: ledger.KindExec, Exec: "x", At: at.Add(-time.Second)})
	if got := fields(t, apitypes.FromEntry(exec)); got["exit_status"] != "null" {
		t.Errorf("exec entry: exit_status = %s, want null", got["exit_status"])
	}
}
