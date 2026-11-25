package archtest

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const maxLines = 300

var (
	skipDirs  = []string{".git", "node_modules", "dist"}
	skipExts  = []string{".svg", ".ttf", ".woff2", ".png", ".jpg"}
	skipNames = []string{"go.sum", "package-lock.json"}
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

func TestFileLength(t *testing.T) {
	root := repoRoot(t)
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if slices.Contains(skipDirs, d.Name()) {
				return filepath.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() {
			return nil // symlinks and other non-regular files are not counted
		}
		if slices.Contains(skipExts, filepath.Ext(path)) || slices.Contains(skipNames, d.Name()) {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		if slices.Contains(strings.Split(filepath.ToSlash(rel), "/"), "generated") {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if n := countLines(data); n > maxLines && !isGenerated(data) {
			t.Errorf("%s has %d lines, limit is %d", filepath.ToSlash(rel), n, maxLines)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk %s: %v", root, err)
	}
}
