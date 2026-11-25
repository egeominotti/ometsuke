package ledger_test

import (
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

func procEntry(t *testing.T, kind ledger.Kind, exec ledger.ExecID, at time.Time, signal string) ledger.Entry {
	t.Helper()
	f := validFields()
	f.At = at
	f.Kind = kind
	f.Process = ledger.ProcessRef{ExecID: exec, Binary: "/bin/" + string(exec)}
	f.ExitSignal = signal
	e, err := ledger.NewEntry(f)
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func TestProcessUpdates(t *testing.T) {
	t0 := time.Date(2026, 11, 25, 12, 0, 0, 0, time.UTC)
	exitAt := t0.Add(time.Minute)
	es := []ledger.Entry{
		procEntry(t, ledger.KindExec, "A", t0, ""),
		procEntry(t, ledger.KindKprobe, "A", t0.Add(time.Second), ""),
		procEntry(t, ledger.KindExit, "A", exitAt, "SIGKILL"),
		procEntry(t, ledger.KindExec, "B", t0.Add(2*time.Second), ""),
	}
	got := ledger.ProcessUpdates(es)
	if len(got) != 4 {
		t.Fatalf("got %d processes, want 4", len(got))
	}
	if got[0].ExecID != "A" || !got[0].ExecSeen || !got[0].Exited.IsZero() || got[0].ExitSignal != "" {
		t.Errorf("exec = %+v", got[0])
	}
	if got[1].ExecID != "A" || got[1].ExecSeen || !got[1].Exited.IsZero() {
		t.Errorf("kprobe = %+v, want an inferred, running record", got[1])
	}
	if got[2].ExecID != "A" || !got[2].Exited.Equal(exitAt) || got[2].ExitSignal != "SIGKILL" {
		t.Errorf("exit = %+v", got[2])
	}
	if got[2].Binary != "/bin/A" {
		t.Errorf("exit process lost its reference: %+v", got[2])
	}
	if got[3].ExecID != "B" {
		t.Errorf("last = %+v", got[3])
	}
}

func TestMergeFillsUnknownFields(t *testing.T) {
	got := ledger.Process{ExecID: "x"}.
		Merge(ledger.Process{ExecID: "x", Binary: "/bin/sh", PID: 7})
	if got.Binary != "/bin/sh" || got.PID != 7 {
		t.Errorf("got %+v", got)
	}
	kept := ledger.Process{Binary: "/a"}.
		Merge(ledger.Process{Binary: "/b"})
	if kept.Binary != "/a" {
		t.Errorf("Binary = %q, want /a", kept.Binary)
	}
}

func TestMergeExitBeforeExec(t *testing.T) {
	exited := time.Date(2026, 11, 25, 12, 1, 0, 0, time.UTC)
	started := exited.Add(-time.Minute)
	got := ledger.Process{ExecID: "x", Exited: exited, ExitSignal: "SIGKILL"}.
		Merge(ledger.Process{ExecID: "x", Binary: "/bin/sh", Started: started})
	if got.Binary != "/bin/sh" || !got.Started.Equal(started) || !got.Exited.Equal(exited) || got.ExitSignal != "SIGKILL" {
		t.Errorf("got %+v", got)
	}
}

func TestMergeTakesExitFromNewer(t *testing.T) {
	exited := time.Date(2026, 11, 25, 12, 1, 0, 0, time.UTC)
	got := ledger.Process{ExecID: "x"}.
		Merge(ledger.Process{Exited: exited, ExitSignal: "SIGTERM"})
	if !got.Exited.Equal(exited) || got.ExitSignal != "SIGTERM" {
		t.Errorf("got %+v", got)
	}
}
