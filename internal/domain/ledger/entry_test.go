package ledger_test

import (
	"errors"
	"regexp"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

func validFields() ledger.EntryFields {
	return ledger.EntryFields{
		At:      time.Date(2026, 11, 25, 12, 0, 0, 0, time.UTC),
		Node:    "node-a",
		Kind:    ledger.KindExec,
		Process: ledger.ProcessRef{ExecID: "exec-1", Binary: "/bin/sh"},
		Hook:    "sys_execve",
		Tags:    []string{"severity:medium"},
		Action:  ledger.ActionSigkill,
	}
}

func TestNewEntryDerivesIDAndSeverity(t *testing.T) {
	f := validFields()
	e, err := ledger.NewEntry(f)
	if err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`^[0-9a-f]{16}$`).MatchString(string(e.ID)) {
		t.Fatalf("ID = %q, want 16 lowercase hex characters", e.ID)
	}
	if want := ledger.Classify(f.Tags, f.Action); e.Severity != want {
		t.Fatalf("Severity = %v, want %v", e.Severity, want)
	}
}

func TestNewEntryIDIsStable(t *testing.T) {
	a, err := ledger.NewEntry(validFields())
	if err != nil {
		t.Fatal(err)
	}
	b, err := ledger.NewEntry(validFields())
	if err != nil {
		t.Fatal(err)
	}
	if a.ID != b.ID {
		t.Fatalf("equal fields gave IDs %q and %q", a.ID, b.ID)
	}

	later := validFields()
	later.At = later.At.Add(time.Nanosecond)
	otherHook := validFields()
	otherHook.Hook = "sys_execveat"
	for name, f := range map[string]ledger.EntryFields{"later At": later, "other Hook": otherHook} {
		e, err := ledger.NewEntry(f)
		if err != nil {
			t.Fatal(err)
		}
		if e.ID == a.ID {
			t.Fatalf("%s: ID %q should differ", name, e.ID)
		}
	}
}

func TestNewEntryRejects(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*ledger.EntryFields)
	}{
		{"zero At", func(f *ledger.EntryFields) { f.At = time.Time{} }},
		{"empty Node", func(f *ledger.EntryFields) { f.Node = "" }},
		{"unknown Kind", func(f *ledger.EntryFields) { f.Kind = ledger.Kind("fork") }},
		{"empty ExecID", func(f *ledger.EntryFields) { f.Process.ExecID = "" }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := validFields()
			tt.mutate(&f)
			if _, err := ledger.NewEntry(f); !errors.Is(err, errs.ErrInvalid) {
				t.Fatalf("NewEntry error = %v, want ErrInvalid", err)
			}
		})
	}
}
