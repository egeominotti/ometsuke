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
	if len(pols) != 108 {
		t.Fatalf("policies = %d, want 108", len(pols))
	}
	hardening := 0
	for _, p := range pols {
		if p.ID == "" || p.Name == "" || p.Title == "" || p.Category == "" || p.Summary == "" || p.YAML == "" {
			t.Errorf("incomplete policy template: %+v", p)
		}
		if p.Mode != "monitor" {
			t.Errorf("policy %s mode = %q, want monitor", p.Name, p.Mode)
		}
		if p.Category == "kernel-hardening" {
			hardening++
		}
	}
	if hardening < 24 {
		t.Fatalf("kernel-hardening policies = %d, want >= 24", hardening)
	}
	packs := store.Packs()
	if len(packs) != 6 {
		t.Fatalf("packs = %d, want 6", len(packs))
	}
	graphs := store.Graphs()
	if len(graphs) != 16 {
		t.Fatalf("graphs = %d, want 16", len(graphs))
	}
	for _, g := range graphs {
		if g.ID == "" || g.Name == "" || g.Title == "" || g.Summary == "" || g.Revision < 1 || g.YAML == "" || len(g.RequiredPolicies) == 0 || len(g.MitreTechniques) == 0 {
			t.Errorf("incomplete graph template: %+v", g)
		}
	}
}
