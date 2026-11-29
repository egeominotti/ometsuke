package web

import (
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"testing/fstest"
)

const index = `<!doctype html><html><head><script src="/theme-boot.js"></script></head><body><div id="root"></div></body></html>`

// build is a small console build in the layout Vite writes.
var build = fstest.MapFS{
	"index.html":                  {Data: []byte(index)},
	"theme-boot.js":               {Data: []byte("/* boot */")},
	"assets/index-AbC123.js":      {Data: []byte("console.log(1)")},
	"assets/index-AbC123.css":     {Data: []byte("body{}")},
	"assets/font-AbC123.woff2":    {Data: []byte("wOF2")},
	"assets/mark-AbC123.svg":      {Data: []byte("<svg/>")},
	"assets/data-AbC123.unknown":  {Data: []byte("?")},
	"licenses/jost-OFL.txt":       {Data: []byte("SIL Open Font License")},
	"licenses/nested/deep/a.txt":  {Data: []byte("deep")},
	"assets/sub/chunk-AbC123.js":  {Data: []byte("export{}")},
	"assets/emptydir.with.dot/.k": {Data: []byte("")},
}

func serve(t *testing.T, h http.Handler, method, target string, header ...string) *http.Response {
	t.Helper()
	req := httptest.NewRequest(method, target, nil)
	for i := 0; i+1 < len(header); i += 2 {
		req.Header.Set(header[i], header[i+1])
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec.Result()
}

func body(t *testing.T, res *http.Response) string {
	t.Helper()
	b, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// wantIndex checks that res is the index document, sent so that it is
// never stored by a cache.
func wantIndex(t *testing.T, res *http.Response, target string) {
	t.Helper()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("GET %s = %d, want 200", target, res.StatusCode)
	}
	if got := body(t, res); got != index {
		t.Errorf("GET %s body = %q, want the index", target, got)
	}
	if got := res.Header.Get("Content-Type"); got != "text/html; charset=utf-8" {
		t.Errorf("GET %s Content-Type = %q", target, got)
	}
	if got := res.Header.Get("Cache-Control"); got != "no-store" {
		t.Errorf("GET %s Cache-Control = %q, want no-store", target, got)
	}
}

func TestServesIndexAtRoot(t *testing.T) {
	wantIndex(t, serve(t, handler(build), http.MethodGet, "/"), "/")
	wantIndex(t, serve(t, handler(build), http.MethodGet, "/index.html"), "/index.html")
}

func TestRoutesFallBackToIndex(t *testing.T) {
	for _, target := range []string{"/events", "/tree/abc", "/decisions/0142", "/assets/", "/licenses/", "/events?entry=42", "/a/b/c/d"} {
		wantIndex(t, serve(t, handler(build), http.MethodGet, target), target)
	}
}

// A Kubernetes object name may hold dots, so a route's last segment may too.
func TestRoutesWithADottedNameFallBackToIndex(t *testing.T) {
	for _, target := range []string{"/policies/block.tmp-exec", "/policies/v1.2", "/policies/a.b/enforce"} {
		wantIndex(t, serve(t, handler(build), http.MethodGet, target), target)
	}
}

func TestMissingFileIs404(t *testing.T) {
	for _, target := range []string{"/assets/nope.js", "/favicon.ico", "/licenses/nope.txt", "/robots.txt", "/assets/emptydir.with.dot"} {
		res := serve(t, handler(build), http.MethodGet, target)
		if res.StatusCode != http.StatusNotFound {
			t.Errorf("GET %s = %d, want 404", target, res.StatusCode)
		}
		if b := body(t, res); strings.Contains(b, "root") {
			t.Errorf("GET %s answered the index: %q", target, b)
		}
		if got := res.Header.Get("Cache-Control"); got != "" {
			t.Errorf("GET %s Cache-Control = %q, want none on a 404", target, got)
		}
	}
}

func TestUncleanPathsRedirectToTheCleanOne(t *testing.T) {
	for target, want := range map[string]string{
		"/assets/../api/v1/nope": "/api/v1/nope",
		"//api/v1/nope":          "/api/v1/nope",
		"/./events":              "/events",
		"/events//":              "/events/",
		"/a/../b?x=1":            "/b?x=1",
		"//evil.example":         "/evil.example",
		"//evil.example/x?y=1":   "/evil.example/x?y=1",
		`/./\evil.example/x`:     "/%5Cevil.example/x",
	} {
		res := serve(t, handler(build), http.MethodGet, target)
		if res.StatusCode != http.StatusMovedPermanently {
			t.Errorf("GET %s = %d, want 301", target, res.StatusCode)
			continue
		}
		if got := res.Header.Get("Location"); got != want {
			t.Errorf("GET %s Location = %q, want %q", target, got, want)
		}
	}
}

// A request target that is not an absolute path, such as the opaque form
// http:\evil.example/x (which a redirect would echo as /\evil.example/x,
// read by browsers as //evil.example/x) or the asterisk form, is refused.
func TestTargetsThatAreNotAPathAreRefused(t *testing.T) {
	for _, target := range []string{`http:\evil.example/x`, "http:evil.example", "*"} {
		res := serve(t, handler(build), http.MethodGet, target)
		if res.StatusCode != http.StatusBadRequest {
			t.Errorf("GET %s = %d, want 400", target, res.StatusCode)
		}
		if loc := res.Header.Get("Location"); loc != "" {
			t.Errorf("GET %s redirected to %q", target, loc)
		}
	}
}

func TestAssetsAreImmutable(t *testing.T) {
	res := serve(t, handler(build), http.MethodGet, "/assets/index-AbC123.js")
	if res.StatusCode != http.StatusOK || body(t, res) != "console.log(1)" {
		t.Fatalf("GET asset = %d", res.StatusCode)
	}
	if got := res.Header.Get("Cache-Control"); got != "public, max-age=31536000, immutable" {
		t.Errorf("asset Cache-Control = %q", got)
	}
	nested := serve(t, handler(build), http.MethodGet, "/assets/sub/chunk-AbC123.js")
	if got := nested.Header.Get("Cache-Control"); got != "public, max-age=31536000, immutable" {
		t.Errorf("nested asset Cache-Control = %q", got)
	}
}

func TestIndexIsNotCached(t *testing.T) {
	for target, want := range map[string]string{
		"/":                      "no-store",
		"/index.html":            "no-store",
		"/events":                "no-store",
		"/theme-boot.js":         "no-cache",
		"/licenses/jost-OFL.txt": "no-cache",
	} {
		res := serve(t, handler(build), http.MethodGet, target)
		if got := res.Header.Get("Cache-Control"); got != want {
			t.Errorf("GET %s Cache-Control = %q, want %s", target, got, want)
		}
	}
}

func TestServesUnhashedFilesFromTheBuild(t *testing.T) {
	for target, want := range map[string]string{
		"/theme-boot.js":              "/* boot */",
		"/licenses/jost-OFL.txt":      "SIL Open Font License",
		"/licenses/nested/deep/a.txt": "deep",
	} {
		res := serve(t, handler(build), http.MethodGet, target)
		if res.StatusCode != http.StatusOK {
			t.Fatalf("GET %s = %d, want 200", target, res.StatusCode)
		}
		if got := body(t, res); got != want {
			t.Errorf("GET %s = %q, want %q", target, got, want)
		}
	}
}

func TestContentTypes(t *testing.T) {
	for target, want := range map[string]string{
		"/":                           "text/html; charset=utf-8",
		"/theme-boot.js":              "text/javascript; charset=utf-8",
		"/assets/index-AbC123.js":     "text/javascript; charset=utf-8",
		"/assets/index-AbC123.css":    "text/css; charset=utf-8",
		"/assets/font-AbC123.woff2":   "font/woff2",
		"/assets/mark-AbC123.svg":     "image/svg+xml",
		"/licenses/jost-OFL.txt":      "text/plain; charset=utf-8",
		"/assets/data-AbC123.unknown": "application/octet-stream",
	} {
		res := serve(t, handler(build), http.MethodGet, target)
		if got := res.Header.Get("Content-Type"); got != want {
			t.Errorf("GET %s Content-Type = %q, want %q", target, got, want)
		}
	}
}

func TestRevalidatesWithETag(t *testing.T) {
	h := handler(build)
	first := serve(t, h, http.MethodGet, "/")
	tag := first.Header.Get("ETag")
	if !regexp.MustCompile(`^"[0-9a-f]{32}"$`).MatchString(tag) {
		t.Fatalf("ETag = %q, want a quoted content hash", tag)
	}
	if again := serve(t, h, http.MethodGet, "/events").Header.Get("ETag"); again != tag {
		t.Errorf("the fallback's ETag %q differs from the index's %q", again, tag)
	}
	res := serve(t, h, http.MethodGet, "/", "If-None-Match", tag)
	if res.StatusCode != http.StatusNotModified {
		t.Errorf("GET / with its ETag = %d, want 304", res.StatusCode)
	}
	other := serve(t, h, http.MethodGet, "/theme-boot.js").Header.Get("ETag")
	if other == tag {
		t.Error("two different files share an ETag")
	}
}

func TestHeadSendsNoBody(t *testing.T) {
	res := serve(t, handler(build), http.MethodHead, "/assets/index-AbC123.js")
	if res.StatusCode != http.StatusOK {
		t.Fatalf("HEAD asset = %d", res.StatusCode)
	}
	if b := body(t, res); b != "" {
		t.Errorf("HEAD sent a body: %q", b)
	}
	if got := res.Header.Get("Content-Length"); got != "14" {
		t.Errorf("HEAD Content-Length = %q, want 14", got)
	}
}

func TestOnlyGetAndHead(t *testing.T) {
	for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodPatch, http.MethodOptions} {
		res := serve(t, handler(build), method, "/")
		if res.StatusCode != http.StatusMethodNotAllowed {
			t.Errorf("%s / = %d, want 405", method, res.StatusCode)
		}
		if got := res.Header.Get("Allow"); got != "GET, HEAD" {
			t.Errorf("%s / Allow = %q, want %q", method, got, "GET, HEAD")
		}
	}
}

func TestBuildWithoutIndexPanics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("handler accepted a build without index.html")
		}
	}()
	handler(fstest.MapFS{"assets/a.js": {Data: []byte("x")}})
}

func TestServesPrecompressedGzipWhenAccepted(t *testing.T) {
	bigJS := strings.Repeat("export const ometsuke = 'ring0-console';\n", 100)
	fsys := fstest.MapFS{
		"index.html":          {Data: []byte(index)},
		"assets/app-12345.js": {Data: []byte(bigJS)},
	}
	h := handler(fsys)

	res := serve(t, h, http.MethodGet, "/assets/app-12345.js", "Accept-Encoding", "gzip, br")
	if res.StatusCode != http.StatusOK || res.Header.Get("Content-Encoding") != "gzip" {
		t.Fatalf("status=%d encoding=%q, want 200 gzip", res.StatusCode, res.Header.Get("Content-Encoding"))
	}
	if !strings.Contains(res.Header.Get("Vary"), "Accept-Encoding") {
		t.Errorf("Vary=%q, want Accept-Encoding", res.Header.Get("Vary"))
	}
	gz, err := gzip.NewReader(res.Body)
	if err != nil {
		t.Fatalf("gzip.NewReader: %v", err)
	}
	plain, err := io.ReadAll(gz)
	_ = gz.Close()
	if err != nil || string(plain) != bigJS {
		t.Fatalf("gunzipped mismatch: err=%v len=%d", err, len(plain))
	}
	notMod := serve(t, h, http.MethodGet, "/assets/app-12345.js", "Accept-Encoding", "gzip", "If-None-Match", res.Header.Get("ETag"))
	if notMod.StatusCode != http.StatusNotModified {
		t.Fatalf("gzip 304 check got %d, want 304", notMod.StatusCode)
	}
}
