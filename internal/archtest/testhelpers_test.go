package archtest

import (
	"path"
	"strings"
	"testing"
)

// isTestHelper reports whether an import path names a package of the module
// that exists for tests only, such as porttest or systemonetest: its last
// element ends in "test" and it is not this package.
func isTestHelper(importPath string) bool {
	return underPath(importPath, modulePath) && importPath != modulePath+"/internal/archtest" &&
		strings.HasSuffix(path.Base(importPath), "test")
}

// TestHelpersOnlyInTests checks that a test helper is imported only by
// tests or by another test helper, so none reaches the binary.
func TestHelpersOnlyInTests(t *testing.T) {
	for _, pkg := range listPackages(t, repoRoot(t)) {
		if isTestHelper(pkg.ImportPath) {
			continue
		}
		for _, imp := range pkg.Imports {
			if isTestHelper(imp) {
				t.Errorf("package %s imports the test helper %s outside its tests", pkg.ImportPath, imp)
			}
		}
	}
}

func TestIsTestHelper(t *testing.T) {
	for p, want := range map[string]bool{
		modulePath + "/internal/app/port/porttest":                      true,
		modulePath + "/internal/adapter/shared/systemone/systemonetest": true,
		modulePath + "/internal/adapter/shared/systemone":               false,
		modulePath + "/internal/archtest":                               false,
		modulePath + "/internal/adapter/httpapi":                        false,
		"net/http/httptest":                                             false,
	} {
		if got := isTestHelper(p); got != want {
			t.Errorf("isTestHelper(%q) = %v; want %v", p, got, want)
		}
	}
}
