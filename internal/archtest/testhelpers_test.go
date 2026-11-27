package archtest

import (
	"strings"
	"testing"
)

// isTestHelper reports whether an import path names a package of the module
// that exists for tests only, such as porttest or systemonetest, or a
// package inside one, such as tetragontest/faketetragon (the fake agent the
// end-to-end tests start): an element of its path ends in "test" and it is
// not this package.
func isTestHelper(importPath string) bool {
	// The standalone Compose lab is a test harness, built separately from Ometsuke.
	if importPath == modulePath+"/dev/lab" {
		return true
	}
	if !underPath(importPath, modulePath) || importPath == modulePath+"/internal/archtest" {
		return false
	}
	for elem := range strings.SplitSeq(strings.TrimPrefix(importPath, modulePath+"/"), "/") {
		if strings.HasSuffix(elem, "test") {
			return true
		}
	}
	return false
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
		modulePath + "/internal/app/port/porttest":                          true,
		modulePath + "/internal/adapter/shared/systemone/systemonetest":     true,
		modulePath + "/internal/adapter/shared/systemone":                   false,
		modulePath + "/internal/adapter/tetragon/tetragontest/faketetragon": true,
		modulePath + "/internal/archtest":                                   false,
		modulePath + "/dev/lab":                                             true,
		modulePath + "/internal/adapter/httpapi":                            false,
		"net/http/httptest":                                                 false,
	} {
		if got := isTestHelper(p); got != want {
			t.Errorf("isTestHelper(%q) = %v; want %v", p, got, want)
		}
	}
}
