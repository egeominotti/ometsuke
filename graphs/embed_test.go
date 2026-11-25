package graphs_test

import (
	"testing"

	"github.com/egeominotti/ometsuke/graphs"
	"github.com/egeominotti/ometsuke/internal/adapter/cel"
	"github.com/egeominotti/ometsuke/internal/adapter/graphfile"
)

// TestTheBuiltInGraphsLoadWithCEL loads the shipped graphs as the binary
// does: with the real expression engine, not the fake.
func TestTheBuiltInGraphsLoadWithCEL(t *testing.T) {
	engine, err := cel.New()
	if err != nil {
		t.Fatal(err)
	}
	gs, err := graphfile.Load(graphs.FS, "", engine)
	if err != nil {
		t.Fatal(err)
	}
	if len(gs) != 1 || gs[0].Name() != "exec-in-container" || gs[0].Revision() != 1 {
		t.Errorf("Load = %d graphs; want exec-in-container at revision 1", len(gs))
	}
}
