package policyschema

import (
	"io/fs"
	"strings"
	"testing"

	"github.com/egeominotti/ometsuke/policies"
)

func TestCuratedPoliciesMatchTetragonSchema(t *testing.T) {
	v := New()
	entries, err := fs.ReadDir(policies.FS, ".")
	if err != nil {
		t.Fatal(err)
	}
	checked := 0
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".yaml") {
			continue
		}
		raw, err := policies.FS.ReadFile(e.Name())
		if err != nil {
			t.Fatalf("read %s: %v", e.Name(), err)
		}
		if !strings.Contains(string(raw), "policy-mode") || !strings.Contains(string(raw), "monitor") {
			t.Errorf("%s must default to policy-mode: monitor", e.Name())
		}
		spec, problems := v.Parse(string(raw))
		if len(problems) > 0 {
			t.Errorf("%s failed schema validation: %+v", e.Name(), problems)
			continue
		}
		if spec.Name == "" {
			t.Errorf("%s parsed with empty metadata.name", e.Name())
		}
		checked++
	}
	if checked < 5 {
		t.Fatalf("expected at least 5 curated policies, checked %d", checked)
	}
}
