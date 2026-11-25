package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writeSources writes each file of files into a new directory.
func writeSources(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

const index = `openapi: 3.0.3
info:
  title: T
  version: 1.2.3
`

func TestBundleMergesTheAreasInNameOrder(t *testing.T) {
	dir := writeSources(t, map[string]string{
		"index.yaml": index,
		"b.yaml": `paths:
  /b: {get: {operationId: b, responses: {'204': {description: none}}}}
components:
  schemas:
    B: {type: string}
`,
		"a.yaml": `paths:
  /a:
    get:
      operationId: a
      responses:
        '200': {description: one, content: {application/json: {schema: {$ref: '#/components/schemas/B'}}}}
components:
  schemas:
    A: {type: integer}
  responses:
    R: {description: r}
`,
		"README.md": "# The sources of the contract\n",
	})
	got, err := bundle(dir)
	if err != nil {
		t.Fatal(err)
	}
	text := string(got)
	if !strings.HasPrefix(text, "# Code generated") || !strings.Contains(strings.SplitN(text, "\n", 3)[0], "DO NOT EDIT") {
		t.Errorf("the bundle does not open with the generated-code marker:\n%s", text)
	}
	order := []string{"openapi: 3.0.3", "info:", "  version: 1.2.3", "paths:", "  /a:", "  /b:", "components:", "  schemas:", "    A:", "    B:", "  responses:", "    R:"}
	at := 0
	for _, want := range order {
		i := strings.Index(text[at:], want)
		if i < 0 {
			t.Fatalf("%q missing or out of order in:\n%s", want, text)
		}
		at += i + len(want)
	}
	again, err := bundle(dir)
	if err != nil || !bytes.Equal(got, again) {
		t.Errorf("bundling twice differs: %v", err)
	}
}

func TestBundleRefuses(t *testing.T) {
	for name, files := range map[string]map[string]string{
		"no index":         {"a.yaml": "paths: {}\n"},
		"a path twice":     {"index.yaml": index, "a.yaml": "paths:\n  /x: {}\n", "b.yaml": "paths:\n  /x: {}\n"},
		"a schema twice":   {"index.yaml": index, "a.yaml": "components: {schemas: {X: {type: string}}}\n", "b.yaml": "components: {schemas: {X: {type: string}}}\n"},
		"another key":      {"index.yaml": index, "a.yaml": "info: {title: other}\n"},
		"a dangling $ref":  {"index.yaml": index, "a.yaml": "components: {schemas: {X: {$ref: '#/components/schemas/Y'}}}\n"},
		"an external $ref": {"index.yaml": index, "a.yaml": "components: {schemas: {X: {$ref: 'other.yaml#/X'}}}\n"},
		"not a mapping":    {"index.yaml": index, "a.yaml": "- a\n"},
		"not YAML":         {"index.yaml": index, "a.yaml": "paths: {\n"},
		"a .yml file":      {"index.yaml": index, "a.yml": "paths: {}\n"},
		"another file":     {"index.yaml": index, "notes.txt": "not an area"},
		"a backup":         {"index.yaml": index, "a.yaml~": "paths: {}\n"},
	} {
		t.Run(name, func(t *testing.T) {
			if out, err := bundle(writeSources(t, files)); err == nil {
				t.Errorf("bundle accepted it:\n%s", out)
			}
		})
	}
}

// TestTheBundleIsCurrent is the drift check: api/openapi.yaml is what the
// sources in api/openapi/ bundle to.
func TestTheBundleIsCurrent(t *testing.T) {
	root := filepath.Join("..", "..", "..", "..", "..", "api")
	want, err := bundle(filepath.Join(root, "openapi"))
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(root, "openapi.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Error("api/openapi.yaml differs from its sources in api/openapi/: run go generate ./...")
	}
}
