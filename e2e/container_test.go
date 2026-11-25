package e2e

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"
)

// status GETs path and returns the status and the decoded body.
func (p *proc) status(path string) (int, map[string]any) {
	p.t.Helper()
	resp, err := client.Get(p.base + path)
	if err != nil {
		p.t.Fatalf("GET %s: %v", path, err)
	}
	defer resp.Body.Close()
	var body map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&body)
	return resp.StatusCode, body
}

// TestBinaryNamesContainersByPrefix asks for the fixture's container, which
// Tetragon reported by its first 31 characters, by its short and its full
// Docker ID.
func TestBinaryNamesContainersByPrefix(t *testing.T) {
	p := start(t, "")
	p.entries(11, 5*time.Second)
	full := containerID + "0123456789abcdef0123456789abcdef0"
	for _, id := range []string{containerID[:12], full, strings.ToUpper(containerID)} {
		var tree wireTree
		p.getJSON("/api/v1/containers/"+id+"/tree", &tree)
		if len(tree.Roots) != 1 || tree.Roots[0].Process.Binary != "/usr/bin/node" {
			t.Errorf("tree of %s = %+v, want the root /usr/bin/node", id, tree.Roots)
		}
		var page wirePage
		p.getJSON("/api/v1/entries?container="+id, &page)
		if len(page.Entries) == 0 {
			t.Errorf("entries of %s = none, want the container's", id)
		}
	}

	code, body := p.status("/api/v1/containers/0123456789ab/tree")
	if code != http.StatusNotFound || body["status"] != float64(404) {
		t.Errorf("unknown container tree = %d %v, want a 404 problem", code, body)
	}
	if code, body = p.status("/api/v1/containers/not-hex/tree"); code != http.StatusBadRequest {
		t.Errorf("malformed container tree = %d %v, want 400", code, body)
	}
	var page wirePage
	p.getJSON("/api/v1/entries?container=0123456789ab", &page)
	if len(page.Entries) != 0 || page.Next != nil {
		t.Errorf("entries of an unknown container = %d, next %v; want an empty last page", len(page.Entries), page.Next)
	}
}
