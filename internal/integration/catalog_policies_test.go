package cel_test

import (
	"testing"

	"github.com/egeominotti/ometsuke/internal/adapter/catalog"
	"github.com/egeominotti/ometsuke/internal/adapter/policyschema"
)

func TestCuratedPoliciesPassTetragonSchema(t *testing.T) {
	store, err := catalog.Load()
	if err != nil {
		t.Fatalf("catalog.Load: %v", err)
	}
	schema := policyschema.New()
	pols := store.Policies()
	if len(pols) != 108 {
		t.Fatalf("curated policies = %d, want 108", len(pols))
	}
	for _, p := range pols {
		spec, problems := schema.Parse(p.YAML)
		if len(problems) != 0 {
			t.Errorf("policy %s (%s) failed Tetragon v1.8.0 schema validation: %+v", p.ID, p.Name, problems)
		}
		if spec.Name != p.Name {
			t.Errorf("policy %s parsed name %q, want %q", p.ID, spec.Name, p.Name)
		}
		if p.Mode != "monitor" {
			t.Errorf("policy %s mode = %q, want monitor", p.ID, p.Mode)
		}
	}
}
