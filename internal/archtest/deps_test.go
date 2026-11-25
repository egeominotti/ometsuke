// Package archtest holds the architecture tests every package must pass.
package archtest

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const modulePath = "github.com/egeominotti/ometsuke"

// listedPackage is the subset of `go list -json` output the rules need.
type listedPackage struct {
	ImportPath   string
	Imports      []string
	TestImports  []string
	XTestImports []string
}

// repoRoot returns the nearest parent directory (or the working directory
// itself) that holds go.mod.
func repoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatalf("get working directory: %v", err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("no go.mod found in any parent directory")
		}
		dir = parent
	}
}

func listPackages(t *testing.T, root string) []listedPackage {
	t.Helper()
	cmd := exec.Command("go", "list", "-e", "-json", "./...")
	cmd.Dir = root
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("go list -e -json ./...: %v\n%s", err, stderr.String())
	}
	var pkgs []listedPackage
	dec := json.NewDecoder(bytes.NewReader(out))
	for {
		var p listedPackage
		if err := dec.Decode(&p); errors.Is(err, io.EOF) {
			break
		} else if err != nil {
			t.Fatalf("decode go list output: %v", err)
		}
		pkgs = append(pkgs, p)
	}
	return pkgs
}

// isStdlib reports whether an import path belongs to the standard library:
// its first path element has no dot.
func isStdlib(path string) bool {
	first, _, _ := strings.Cut(path, "/")
	return !strings.Contains(first, ".")
}

// underPath reports whether path equals prefix or lies below it.
func underPath(path, prefix string) bool {
	return path == prefix || strings.HasPrefix(path, prefix+"/")
}

// adapterGroup returns the first path element below internal/adapter, which
// names the adapter a package belongs to.
func adapterGroup(importPath string) string {
	rest := strings.TrimPrefix(importPath, modulePath+"/internal/adapter/")
	group, _, _ := strings.Cut(rest, "/")
	return group
}

// violation returns a description of why pkg may not import imp, or "".
func violation(pkg, imp string) string {
	var (
		domain      = modulePath + "/internal/domain"
		app         = modulePath + "/internal/app"
		adapter     = modulePath + "/internal/adapter"
		bootstrap   = modulePath + "/internal/bootstrap"
		inModule    = underPath(imp, modulePath)
		thirdParty  = !isStdlib(imp) && !inModule
		inAdapters  = underPath(pkg, adapter)
		inBootstrap = underPath(pkg, bootstrap)
	)
	switch {
	case underPath(pkg, domain):
		if !isStdlib(imp) && !underPath(imp, domain) {
			return "internal/domain may import only the standard library and internal/domain"
		}
	case underPath(pkg, app):
		if !isStdlib(imp) && !underPath(imp, domain) && !underPath(imp, app) {
			return "internal/app may import only the standard library, internal/domain and internal/app"
		}
	case inAdapters:
		shared := adapter + "/shared"
		if underPath(imp, adapter) && !underPath(imp, shared) &&
			adapterGroup(imp) != adapterGroup(pkg) {
			return "an adapter may not import another adapter"
		}
	}
	if thirdParty && !inAdapters && !inBootstrap {
		return "only internal/adapter and internal/bootstrap may import a third-party module"
	}
	return ""
}

func TestDependencyRule(t *testing.T) {
	root := repoRoot(t)
	for _, pkg := range listPackages(t, root) {
		var imports []string
		imports = append(imports, pkg.Imports...)
		imports = append(imports, pkg.TestImports...)
		imports = append(imports, pkg.XTestImports...)
		for _, imp := range imports {
			if reason := violation(pkg.ImportPath, imp); reason != "" {
				t.Errorf("package %s imports %s: %s", pkg.ImportPath, imp, reason)
			}
		}
	}
}
