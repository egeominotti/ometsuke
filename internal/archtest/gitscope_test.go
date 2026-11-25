package archtest

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// TestFileLengthSkipsIgnoredFiles pins that only files git would track are
// measured: an oversized file matched by .gitignore must not be reported,
// while an oversized untracked-but-not-ignored file must be.
func TestFileLengthSkipsIgnoredFiles(t *testing.T) {
	root := t.TempDir()
	if out, err := exec.Command("git", "-C", root, "init", "-q").CombinedOutput(); err != nil {
		t.Skipf("git init unavailable: %v\n%s", err, out)
	}
	long := strings.Repeat("line\n", maxLines+1)
	write := func(rel, content string) {
		t.Helper()
		path := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(".gitignore", "ignored-dir/\n")
	write("ignored-dir/big.md", long)
	write("kept/big.md", long)
	write("kept/small.md", "ok\n")

	files, err := gitFiles(root)
	if err != nil {
		t.Fatal(err)
	}
	if slices.Contains(files, "ignored-dir/big.md") {
		t.Errorf("gitFiles returned an ignored path: %v", files)
	}
	if !slices.Contains(files, "kept/big.md") {
		t.Errorf("gitFiles missed an untracked, non-ignored path: %v", files)
	}

	got := lengthViolations(t, root)
	if len(got) != 1 || !strings.HasPrefix(got[0], "kept/big.md has 301 lines") {
		t.Errorf("lengthViolations = %v, want only kept/big.md", got)
	}
}
