package archtest

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// writeTree writes each file of files under root, creating directories.
func writeTree(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for rel, content := range files {
		path := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// TestFileLengthWithoutGit measures a tree that is not a git checkout, as a
// git archive gives: the walk must honour the .gitignore files and the
// skipped directories, and still report what is too long.
func TestFileLengthWithoutGit(t *testing.T) {
	root := t.TempDir()
	// Keep git from finding a repository above the temporary directory.
	t.Setenv("GIT_CEILING_DIRECTORIES", filepath.Dir(root))
	long := strings.Repeat("line\n", maxLines+1)
	writeTree(t, root, map[string]string{
		".gitignore":           "# lab data\nignored-dir/\n*.log\n/anchored.md\n",
		"ignored-dir/big.md":   long,
		"debug.log":            long,
		"deep/trace.log":       long,
		"anchored.md":          long,
		"deep/anchored.md":     long,
		"deep/.gitignore":      "local.md\n",
		"deep/local.md":        long,
		"node_modules/big.md":  long,
		"web/generated/big.ts": long,
		"kept/big.md":          long,
		"kept/small.md":        "ok\n",
		".hidden/.gitignore":   "local.md\n",
		".hidden/local.md":     long,
		".hidden/big.md":       long,
	})
	got := lengthViolations(t, root)
	slices.Sort(got)
	want := []string{".hidden/big.md has 301 lines, limit is 300", "deep/anchored.md has 301 lines, limit is 300", "kept/big.md has 301 lines, limit is 300"}
	if !slices.Equal(got, want) {
		t.Errorf("lengthViolations = %q, want %q", got, want)
	}
}

// TestWalkAgreesWithGit checks the walk against git on this repository: the
// files it lists are the ones git lists from the repository's own ignore
// files, outside the skipped directories. The user's global excludes file
// (core.excludesFile, often listing .DS_Store) is left out on both sides.
func TestWalkAgreesWithGit(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
	root := repoRoot(t)
	cmd := exec.Command("git", "-c", "core.excludesFile=", "ls-files", "-co", "--exclude-standard", "-z")
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		t.Skipf("not a git checkout: %v", err)
	}
	fromGit := slices.DeleteFunc(strings.Split(string(out), "\x00"), func(rel string) bool {
		return rel == "" || slices.ContainsFunc(strings.Split(rel, "/"), func(s string) bool { return slices.Contains(skipDirs, s) })
	})
	fromWalk, err := walkFiles(root)
	if err != nil {
		t.Fatal(err)
	}
	existing := slices.DeleteFunc(fromGit, func(rel string) bool {
		_, err := os.Lstat(filepath.Join(root, filepath.FromSlash(rel)))
		return err != nil // tracked but deleted in the working tree
	})
	slices.Sort(existing)
	slices.Sort(fromWalk)
	if !slices.Equal(existing, fromWalk) {
		for _, f := range fromWalk {
			if !slices.Contains(existing, f) {
				t.Errorf("the walk lists %s, git does not", f)
			}
		}
		for _, f := range existing {
			if !slices.Contains(fromWalk, f) {
				t.Errorf("git lists %s, the walk does not", f)
			}
		}
	}
}
