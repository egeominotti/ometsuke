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
	if len(got) != 3 {
		t.Fatalf("got %d processes, want 3", len(got))
	}
	if got[0].ExecID != "A" || !got[0].Exited.IsZero() || got[0].ExitSignal != "" {
		t.Errorf("first = %+v", got[0])
	}
	if got[1].ExecID != "A" || !got[1].Exited.Equal(exitAt) || got[1].ExitSignal != "SIGKILL" {
		t.Errorf("second = %+v", got[1])
	}
	if got[1].Binary != "/bin/A" {
		t.Errorf("exit process lost its reference: %+v", got[1])
	}
	if got[2].ExecID != "B" {
		t.Errorf("third = %+v", got[2])
	}
}

func TestMergeFillsUnknownFields(t *testing.T) {
	got := ledger.Process{ProcessRef: ledger.ProcessRef{ExecID: "x"}}.
		Merge(ledger.Process{ProcessRef: ledger.ProcessRef{ExecID: "x", Binary: "/bin/sh", PID: 7}})
	if got.Binary != "/bin/sh" || got.PID != 7 {
		t.Errorf("got %+v", got)
	}
	kept := ledger.Process{ProcessRef: ledger.ProcessRef{Binary: "/a"}}.
		Merge(ledger.Process{ProcessRef: ledger.ProcessRef{Binary: "/b"}})
	if kept.Binary != "/a" {
		t.Errorf("Binary = %q, want /a", kept.Binary)
	}
}

func TestMergeExitBeforeExec(t *testing.T) {
	exited := time.Date(2026, 11, 25, 12, 1, 0, 0, time.UTC)
	started := exited.Add(-time.Minute)
	got := ledger.Process{ProcessRef: ledger.ProcessRef{ExecID: "x"}, Exited: exited, ExitSignal: "SIGKILL"}.
		Merge(ledger.Process{ProcessRef: ledger.ProcessRef{ExecID: "x", Binary: "/bin/sh", Started: started}})
	if got.Binary != "/bin/sh" || !got.Started.Equal(started) || !got.Exited.Equal(exited) || got.ExitSignal != "SIGKILL" {
		t.Errorf("got %+v", got)
	}
}

func TestMergeTakesExitFromNewer(t *testing.T) {
	exited := time.Date(2026, 11, 25, 12, 1, 0, 0, time.UTC)
	got := ledger.Process{ProcessRef: ledger.ProcessRef{ExecID: "x"}}.
		Merge(ledger.Process{Exited: exited, ExitSignal: "SIGTERM"})
	if !got.Exited.Equal(exited) || got.ExitSignal != "SIGTERM" {
		t.Errorf("got %+v", got)
	}
}
