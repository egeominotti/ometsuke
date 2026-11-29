package cel_test

import (
	"testing"

	"github.com/egeominotti/ometsuke/graphs/catalog"
	adaptercel "github.com/egeominotti/ometsuke/internal/adapter/cel"
	"github.com/egeominotti/ometsuke/internal/adapter/graphfile"
)

func TestCuratedDecisionGraphsCompileWithRealCEL(t *testing.T) {
	eng, err := adaptercel.New()
	if err != nil {
		t.Fatal(err)
	}
	gs, err := graphfile.Load(catalog.FS, "", eng)
	if err != nil {
		t.Fatalf("load curated graphs: %v", err)
	}
	if len(gs) != 17 {
		t.Fatalf("expected 17 curated graphs, got %d", len(gs))
	}
}
