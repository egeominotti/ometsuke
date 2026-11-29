package cel_test

import (
	"testing"

	"github.com/egeominotti/ometsuke/internal/adapter/cel"
	"github.com/egeominotti/ometsuke/internal/domain/decision"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

func TestImageMembershipExpressions(t *testing.T) {
	eng, err := cel.New()
	if err != nil {
		t.Fatal(err)
	}
	pred, err := eng.Compile(`image.changes_known && (process.binary in image.added_files)`)
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	if !pred.Inputs().Container {
		t.Fatal("expected image reference to require Container inputs")
	}
	addedFacts := decision.Facts{
		Entry:             ledger.Entry{EntryFields: ledger.EntryFields{Process: ledger.ProcessRef{Binary: "/usr/local/bin/dropper"}}},
		Container:         ledger.Container{ID: "c1", Image: "debian:13"},
		ImageChangesKnown: true,
		ImageAddedFiles:   []string{"/usr/local/bin/dropper"},
	}
	if got, err := pred.Eval(t.Context(), addedFacts); err != nil || !got {
		t.Fatalf("added binary Eval = %v, %v; want true", got, err)
	}
	baseFacts := addedFacts
	baseFacts.Entry.Process.Binary = "/bin/sh"
	if got, err := pred.Eval(t.Context(), baseFacts); err != nil || got {
		t.Fatalf("base image binary Eval = %v, %v; want false", got, err)
	}
}
