package archtest

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const maxLines = 300

// Upstream files only qualify for the line-limit exception at the reviewed digest.
var vendoredFiles = map[string]string{
	"internal/adapter/policyschema/schema/tracingpolicy-cilium.io.json": "4ca8b92f844d0a1ac7535d1cd1b49be89356973d13b87592cd3d9080c640ceb1",
}

var (
	skipDirs  = []string{".git", "node_modules", "dist"}
	skipExts  = []string{".svg", ".ttf", ".woff2", ".png", ".jpg"}
	skipNames = []string{"go.sum", "package-lock.json", "pnpm-lock.yaml"}
)

// countLines counts lines the way an editor does: a final line without a
// trailing newline still counts.
func countLines(data []byte) int {
	n := bytes.Count(data, []byte("\n"))
	if len(data) > 0 && data[len(data)-1] != '\n' {
		n++
	}
	return n
}

// isGenerated reports whether the first 5 lines carry the generated-code
// markers.
func isGenerated(data []byte) bool {
	lines := bytes.SplitN(data, []byte("\n"), 6)
	if len(lines) > 5 {
		lines = lines[:5]
	}
	head := string(bytes.Join(lines, []byte("\n")))
	return strings.Contains(head, "Code generated") && strings.Contains(head, "DO NOT EDIT")
}

// gitFiles returns the slash-separated paths git would track under root:
// tracked files plus untracked files that .gitignore does not exclude.
func gitFiles(root string) ([]string, error) {
	cmd := exec.Command("git", "ls-files", "-co", "--exclude-standard", "-z")
	cmd.Dir = root
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git ls-files in %s: %w\n%s", root, err, stderr.String())
	}
	var files []string
	for f := range strings.SplitSeq(string(out), "\x00") {
		if f != "" {
			files = append(files, f)
		}
	}
	return files, nil
}

// lengthViolations returns one message per file over the limit, among the
// files git lists or, where git cannot list them (a tree from git archive,
// say), the files walkFiles finds.
func lengthViolations(t *testing.T, root string) []string {
	t.Helper()
	files, err := gitFiles(root)
	if err != nil {
		t.Logf("measuring by walking the tree: %v", err)
		if files, err = walkFiles(root); err != nil {
			t.Fatalf("walk %s: %v", root, err)
		}
	}
	var bad []string
	for _, rel := range files {
		segments := strings.Split(rel, "/")
		if slices.ContainsFunc(segments, func(s string) bool {
			return slices.Contains(skipDirs, s) || s == "generated"
		}) {
			continue
		}
		if slices.Contains(skipExts, filepath.Ext(rel)) || slices.Contains(skipNames, segments[len(segments)-1]) {
			continue
		}
		path := filepath.Join(root, filepath.FromSlash(rel))
		info, err := os.Lstat(path)
		if err != nil {
			continue // tracked but deleted in the working tree
		}
		if !info.Mode().IsRegular() {
			continue // symlinks and other non-regular files are not counted
		}
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read %s: %v", rel, err)
		}
		if digest, ok := vendoredFiles[rel]; ok {
			if fmt.Sprintf("%x", sha256.Sum256(data)) != digest {
				bad = append(bad, rel+" differs from its pinned upstream SHA-256")
			}
			continue
		}
		if n := countLines(data); n > maxLines && !isGenerated(data) {
			bad = append(bad, fmt.Sprintf("%s has %d lines, limit is %d", rel, n, maxLines))
		}
	}
	return bad
}

func TestFileLength(t *testing.T) {
	for _, msg := range lengthViolations(t, repoRoot(t)) {
		t.Error(msg)
	}
}
