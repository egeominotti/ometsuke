// Package policytest prepares the two monitor-mode fixtures for integration
// tests that exercise both the policy schema and the Tetragon adapter.
package policytest

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/egeominotti/ometsuke/internal/adapter/policyschema"
	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
)

// Schema supplies the pinned validator to process-based and in-process fakes.
func Schema() port.PolicySchema { return policyschema.New() }

// Fixtures validates and prepares both texts before a gateway receives either.
func Fixtures(t *testing.T, dir string) (port.PolicySchema, porttest.LabPolicies) {
	t.Helper()
	schema := Schema()
	read := func(name string) string {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(dir, name+".yaml"))
		if err != nil {
			t.Fatal(err)
		}
		text, err := schema.InWatch(string(data))
		if err != nil {
			t.Fatalf("prepare %s: %v", name, err)
		}
		spec, problems := schema.Parse(text)
		if len(problems) != 0 || spec.Name != name {
			t.Fatalf("prepared fixture %q names %q: %+v", name, spec.Name, problems)
		}
		return text
	}
	return schema, porttest.LabPolicies{Watch: read(porttest.LabWatch), Enforce: read(porttest.LabEnforce)}
}
