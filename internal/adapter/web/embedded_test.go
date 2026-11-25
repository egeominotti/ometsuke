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
	for _, name := range []string{"theme-boot.js", "licenses/jost-OFL.txt", "licenses/ibm-plex-sans-OFL.txt", "licenses/ibm-plex-mono-OFL.txt", "licenses/noto-sans-jp-OFL.txt"} {
		if _, err := fs.Stat(sub, name); err != nil {
			t.Errorf("the build lacks %s", name)
		}
	}
}

func TestEmbeddedBuildHasNoFixtures(t *testing.T) {
	banned := []string{"Case 0142", "shadow-write-guard", "lab-vm-01", "__board"}
	err := fs.WalkDir(dist, "dist", func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := fs.ReadFile(dist, name)
		if err != nil {
			return err
		}
		for _, word := range banned {
			if strings.Contains(string(data), word) {
				t.Errorf("%s contains the fixture word %q", name, word)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestHandlerServesTheEmbeddedBuild(t *testing.T) {
	res := serve(t, Handler(), http.MethodGet, "/events")
	if res.StatusCode != http.StatusOK || !strings.Contains(body(t, res), `<div id="root">`) {
		t.Fatalf("GET /events on the embedded build = %d", res.StatusCode)
	}
}
