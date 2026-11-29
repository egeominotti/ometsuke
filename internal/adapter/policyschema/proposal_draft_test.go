package policyschema_test

import (
	"testing"

	"github.com/egeominotti/ometsuke/internal/adapter/policyschema"
	"github.com/egeominotti/ometsuke/internal/domain/proposal"
)

func TestWatchPolicyYAMLPassesTetragonSchema(t *testing.T) {
	schema := policyschema.New()
	for _, tc := range []struct {
		name, activity, target string
	}{
		{"ometsuke-case-0001-watch", "connections", "/tmp/implant"},
		{"ometsuke-case-0002-watch", "files", "/etc/shadow"},
	} {
		text, err := proposal.WatchPolicyYAML(tc.name, tc.activity, tc.target)
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		spec, problems := schema.Parse(text)
		if len(problems) != 0 {
			t.Fatalf("%s failed Tetragon schema validation: %+v\n%s", tc.name, problems, text)
		}
		if spec.Name != tc.name {
			t.Fatalf("parsed name %q, want %q", spec.Name, tc.name)
		}
	}
}
