// Package web serves the console: the static build of web/, which Vite
// writes to dist and the repository commits, so that building the binary
// never needs Node. The security headers every response carries are set by
// httpapi, which wraps this handler.
package web

import (
	"bytes"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"fmt"
	"io/fs"
	"net/http"
	"net/url"
	"path"
	"regexp"
	"strings"
	"time"
)

//go:embed all:dist
var dist embed.FS

const (
	indexName = "index.html"
	// assetsDir holds the files Vite names by their content hash, which can
	// therefore be cached for good.
	assetsDir = "assets/"
	immutable = "public, max-age=31536000, immutable"
	// revalidate lets a browser keep a copy but ask, with its ETag, before
	// each use: index.html names the current hashed assets, and the other
	// unhashed files keep their names across builds.
	revalidate = "no-cache"
	// tokenSlot is the tag of index.html that carries the run's mutation
	// token, which the console reads and sends back on every request that
	// changes something. A meta tag is data, so the content security policy,
	// which refuses inline script, allows it.
	tokenSlot = `<meta name="ometsuke-token" content="" />`
)

// tokenSpelling is what a token may be made of: it is written into an HTML
// attribute, so nothing that HTML or a URL treats specially.
var tokenSpelling = regexp.MustCompile(`^[A-Za-z0-9_-]{16,128}$`)

// contentTypes maps the extensions of a build to their media types. It is
// fixed here rather than read from the operating system's tables, which
// differ between machines and lack some of these. Any other file is sent as
// application/octet-stream.
var contentTypes = map[string]string{
	".html":  "text/html; charset=utf-8",
	".js":    "text/javascript; charset=utf-8",
	".css":   "text/css; charset=utf-8",
	".svg":   "image/svg+xml",
	".woff2": "font/woff2",
	".txt":   "text/plain; charset=utf-8",
	".json":  "application/json",
	".png":   "image/png",
	".ico":   "image/x-icon",
	".map":   "application/json",
}

// file is one file of the build, read once.
type file struct {
	name  string
	data  []byte
	etag  string
	ctype string
	cache string
}

// Handler serves the embedded build of the console, its index.html carrying
// token, this run's mutation token; an empty token leaves the slot empty,
// and the console can then change nothing. It panics on a token that is not
// 16 to 128 letters, digits, '-' or '_'.
func Handler(token string) http.Handler {
	sub, err := fs.Sub(dist, "dist")
	if err != nil {
		panic(fmt.Sprintf("web: the embedded build: %v", err))
	}
	return handler(sub, token)
}

// handler serves the build in fsys, which it reads in full at once. It
// answers GET and HEAD only. A path that names a file serves it. A missing
// file is 404 when its last segment has a dot and it lies at the top level
// (/favicon.ico) or in one of the build's directories (/assets/x.js); any
// other path is a route of the console and gets index.html, so that a
// reload of /events, or of /policies/a.b, works. A path that is not clean is
// redirected to its clean form, so that no spelling of a path reaches a
// file, or the index, by another name. It panics when fsys cannot be read
// or has no index.html, or when a token is given and the index has not
// exactly one slot for it: the build is embedded, so each is a defect of
// the binary.
func handler(fsys fs.FS, token string) http.Handler {
	files, err := load(fsys)
	if err != nil {
		panic(fmt.Sprintf("web: read the build: %v", err))
	}
	index, ok := files[indexName]
	if !ok {
		panic("web: the build has no " + indexName)
	}
	if token != "" {
		index = carrying(index, token)
		files[indexName] = index
	}
	dirs := topDirs(files)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
			return
		}
		p := r.URL.Path
		// Only an absolute path is a target: an opaque one (http:\host/x)
		// or the asterisk form would otherwise be echoed into the redirect.
		if r.URL.Opaque != "" || !strings.HasPrefix(p, "/") {
			http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
			return
		}
		if clean := cleanPath(p); clean != p {
			// Built from the clean path and the query alone, as ServeMux
			// does, so nothing else of the request reaches the Location.
			to := (&url.URL{Path: clean, RawQuery: r.URL.RawQuery}).RequestURI()
			http.Redirect(w, r, to, http.StatusMovedPermanently)
			return
		}
		name := strings.TrimPrefix(p, "/")
		f, ok := files[name]
		if !ok {
			if isMissingFile(name, dirs) {
				http.NotFound(w, r)
				return
			}
			f = index
		}
		send(w, r, f)
	})
}

// carrying returns the index f with token in its slot, and the ETag of
// what it now holds.
func carrying(f *file, token string) *file {
	if !tokenSpelling.MatchString(token) {
		panic("web: the mutation token is not 16 to 128 letters, digits, '-' or '_'")
	}
	if n := bytes.Count(f.data, []byte(tokenSlot)); n != 1 {
		panic(fmt.Sprintf("web: %s holds %d slots for the mutation token, want 1", indexName, n))
	}
	filled := strings.Replace(tokenSlot, `content=""`, `content="`+token+`"`, 1)
	c := *f
	c.data = bytes.Replace(f.data, []byte(tokenSlot), []byte(filled), 1)
	c.etag = etagOf(c.data)
	return &c
}

// isMissingFile reports whether name, a path absent from the build, asks
// for a file rather than a route: its last segment has a dot, and it lies
// at the top level or under one of dirs, the build's top-level directories.
func isMissingFile(name string, dirs map[string]bool) bool {
	slash := strings.LastIndexByte(name, '/')
	if !strings.Contains(name[slash+1:], ".") {
		return false
	}
	top, _, nested := strings.Cut(name, "/")
	return !nested || dirs[top]
}

// topDirs is the set of the first path segments of the files that lie in a
// directory.
func topDirs(files map[string]*file) map[string]bool {
	dirs := make(map[string]bool)
	for name := range files {
		if top, _, nested := strings.Cut(name, "/"); nested {
			dirs[top] = true
		}
	}
	return dirs
}

// cleanPath is p, an absolute path, with dot segments and repeated slashes
// removed, keeping a trailing slash, as http.ServeMux cleans the paths it
// routes. The result starts with exactly one slash.
func cleanPath(p string) string {
	clean := path.Clean(p)
	if strings.HasSuffix(p, "/") && clean != "/" {
		clean += "/"
	}
	return clean
}

// send writes f, or 304 when the request already holds its ETag.
// http.ServeContent also answers HEAD and ranges.
func send(w http.ResponseWriter, r *http.Request, f *file) {
	h := w.Header()
	h.Set("Content-Type", f.ctype)
	h.Set("Cache-Control", f.cache)
	h.Set("ETag", f.etag)
	http.ServeContent(w, r, f.name, time.Time{}, bytes.NewReader(f.data))
}

// load reads every regular file of fsys, keyed by its slash-separated path.
func load(fsys fs.FS) (map[string]*file, error) {
	files := make(map[string]*file)
	err := fs.WalkDir(fsys, ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil || !d.Type().IsRegular() {
			return err
		}
		data, err := fs.ReadFile(fsys, name)
		if err != nil {
			return err
		}
		ctype, ok := contentTypes[path.Ext(name)]
		if !ok {
			ctype = "application/octet-stream"
		}
		cache := revalidate
		if strings.HasPrefix(name, assetsDir) {
			cache = immutable
		}
		files[name] = &file{
			name:  name,
			data:  data,
			etag:  etagOf(data),
			ctype: ctype,
			cache: cache,
		}
		return nil
	})
	return files, err
}

// etagOf is the ETag of data: a quoted hash of its content.
func etagOf(data []byte) string {
	sum := sha256.Sum256(data)
	return `"` + hex.EncodeToString(sum[:16]) + `"`
}
