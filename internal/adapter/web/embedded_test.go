package web

import (
	"io/fs"
	"net/http"
	"regexp"
	"strings"
	"testing"
)

// The tests of this file read the build embedded in the package, the one
// the binary serves.

func TestEmbeddedBuild(t *testing.T) {
	sub, err := fs.Sub(dist, "dist")
	if err != nil {
		t.Fatal(err)
	}
	page, err := fs.ReadFile(sub, "index.html")
	if err != nil {
		t.Fatal(err)
	}
	html := string(page)
	if !strings.Contains(html, `<div id="root"></div>`) {
		t.Errorf(`index.html lacks <div id="root"></div>:%s`, html)
	}
	if !strings.Contains(html, `<script src="/theme-boot.js"></script>`) {
		t.Errorf("index.html does not load /theme-boot.js:\n%s", html)
	}
	// Without an icon, Chromium asks for /favicon.ico, whose 404 is a console error.
	if !regexp.MustCompile(`<link rel="icon" type="image/svg\+xml" href="/assets/ometsuke-icon-[^"]+\.svg" />`).MatchString(html) {
		t.Errorf("index.html names no icon under /assets/:\n%s", html)
	}
	for _, inline := range []string{"<style", "style=", "<script>", "<script type=\"module\">", "javascript:"} {
		if strings.Contains(html, inline) {
			t.Errorf("index.html holds inline code %q, which the policy refuses", inline)
		}
	}
	refs := regexp.MustCompile(`(?:src|href)="(/[^"]+)"`).FindAllStringSubmatch(html, -1)
	var scripts, styles int
	for _, m := range refs {
		name := strings.TrimPrefix(m[1], "/")
		if _, err := fs.Stat(sub, name); err != nil {
			t.Errorf("index.html names %s, which is not in the build", m[1])
		}
		switch {
		case strings.HasPrefix(name, "assets/") && strings.HasSuffix(name, ".js"):
			scripts++
		case strings.HasPrefix(name, "assets/") && strings.HasSuffix(name, ".css"):
			styles++
		}
	}
	if scripts != 1 || styles != 1 {
		t.Errorf("index.html names %d scripts and %d stylesheets under /assets/, want 1 and 1", scripts, styles)
	}
	// All of assets/ is served as immutable, which is only safe for a name
	// that changes with the content: every file there carries Vite's hash.
	hashed := regexp.MustCompile(`-[A-Za-z0-9_-]{8}\.[a-z0-9]+$`)
	assets, err := fs.ReadDir(sub, "assets")
	if err != nil || len(assets) == 0 {
		t.Fatalf("the build has no assets: %v", err)
	}
	err = fs.WalkDir(sub, "assets", func(name string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && !hashed.MatchString(name) {
			t.Errorf("%s is served as immutable but its name carries no content hash", name)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"theme-boot.js", "licenses/jost-OFL.txt", "licenses/ibm-plex-sans-OFL.txt", "licenses/ibm-plex-mono-OFL.txt", "licenses/noto-sans-jp-OFL.txt"} {
		if _, err := fs.Stat(sub, name); err != nil {
			t.Errorf("the build lacks %s", name)
		}
	}
}

// refuse fails for every embedded file that contains one of words.
func refuse(t *testing.T, why string, words ...string) {
	t.Helper()
	err := fs.WalkDir(dist, "dist", func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := fs.ReadFile(dist, name)
		if err != nil {
			return err
		}
		for _, word := range words {
			if strings.Contains(string(data), word) {
				t.Errorf("%s contains %q: %s", name, word, why)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestEmbeddedBuildHasNoFixtures(t *testing.T) {
	refuse(t, "a fixture word", "Case 0142", "shadow-write-guard", "lab-vm-01", "__board")
}

// The policy's img-src and font-src are 'self' only, so an inlined data:
// image or font would be refused in the browser.
func TestEmbeddedBuildInlinesNoData(t *testing.T) {
	refuse(t, "the content security policy refuses data: URLs", "url(data:", "url(\"data:", "url('data:", `"data:image`, "`data:image")
}

func TestHandlerServesTheEmbeddedBuild(t *testing.T) {
	res := serve(t, Handler(""), http.MethodGet, "/events")
	if res.StatusCode != http.StatusOK || !strings.Contains(body(t, res), `<div id="root">`) {
		t.Fatalf("GET /events on the embedded build = %d", res.StatusCode)
	}
}
