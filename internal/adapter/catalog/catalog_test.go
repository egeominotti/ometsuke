package catalog_test

import (
	"testing"

	"github.com/egeominotti/ometsuke/internal/adapter/catalog"
)

func TestLoadCuratedCatalog(t *testing.T) {
	store, err := catalog.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	pols := store.Policies()
	if len(pols) != 5 {
		t.Fatalf("policies = %d, want 5", len(pols))
	}
	for _, p := range pols {
		if p.ID == "" || p.Name == "" || p.Title == "" || p.Summary == "" || p.YAML == "" {
			t.Errorf("incomplete policy template: %+v", p)
		}
		if p.Mode != "monitor" {
			t.Errorf("policy %s mode = %q, want monitor", p.Name, p.Mode)
		}
	}
	graphs := store.Graphs()
	if len(graphs) != 4 {
		t.Fatalf("graphs = %d, want 4", len(graphs))
	}
	for _, g := range graphs {
		if g.ID == "" || g.Name == "" || g.Title == "" || g.Summary == "" || g.Revision < 1 || g.YAML == "" {
			t.Errorf("incomplete graph template: %+v", g)
		}
	}
}
