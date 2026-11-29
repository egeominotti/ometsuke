// Package web serves the console: the static build of web/, which Vite
// writes to dist and the repository commits, so that building the binary
// never needs Node. The security headers every response carries are set by
// httpapi, which wraps this handler.
package web

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"fmt"
	"io/fs"
	"net/http"
	"net/url"
	"path"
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
	// each use: the unhashed files keep their names across builds.
	revalidate = "no-cache"
	// noStore keeps index.html, the console's every route, out of every
	// cache: it names the current hashed assets, and a page of the operator's
	// console has no business on disk.
	noStore = "no-store"
)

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

// file is one file of the build, read once (and pre-compressed once at startup when compressible).
type file struct {
	name     string
	data     []byte
	etag     string
	gzipData []byte
	gzipETag string
	ctype    string
	cache    string
}

const minGzipBytes = 1024

func compressibleExt(ext string) bool {
	switch ext {
	case ".js", ".css", ".svg", ".html", ".json", ".txt":
		return true
	default:
		return false
	}
}

func acceptsGzip(header string) bool {
	for part := range strings.SplitSeq(header, ",") {
		enc, params, _ := strings.Cut(part, ";")
		if strings.EqualFold(strings.TrimSpace(enc), "gzip") {
			return !strings.Contains(strings.ReplaceAll(params, " ", ""), "q=0")
		}
	}
	return false
}

// Handler serves the embedded build of the console.
func Handler() http.Handler {
	sub, err := fs.Sub(dist, "dist")
	if err != nil {
		panic(fmt.Sprintf("web: the embedded build: %v", err))
	}
	return handler(sub)
}

// handler serves the build in fsys, which it reads in full at once. It
// answers GET and HEAD only. A path that names a file serves it. A missing
// file is 404 when its last segment has a dot and it lies at the top level
// (/favicon.ico) or in one of the build's directories (/assets/x.js); any
// other path is a route of the console and gets index.html, so that a
// reload of /events, or of /policies/a.b, works. A path that is not clean is
// redirected to its clean form, so that no spelling of a path reaches a
// file, or the index, by another name. It panics when fsys cannot be read
// or has no index.html: the build is embedded, so either is a defect of the
// binary.
func handler(fsys fs.FS) http.Handler {
	files, err := load(fsys)
	if err != nil {
		panic(fmt.Sprintf("web: read the build: %v", err))
	}
	index, ok := files[indexName]
	if !ok {
		panic("web: the build has no " + indexName)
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
// Pre-compressed gzip bytes are served with zero per-request CPU when the client accepts gzip.
// http.ServeContent also answers HEAD and ranges.
func send(w http.ResponseWriter, r *http.Request, f *file) {
	h := w.Header()
	h.Set("Content-Type", f.ctype)
	h.Set("Cache-Control", f.cache)
	if len(f.gzipData) > 0 {
		h.Add("Vary", "Accept-Encoding")
		if r.Header.Get("Range") == "" && acceptsGzip(r.Header.Get("Accept-Encoding")) {
			h.Set("Content-Encoding", "gzip")
			h.Set("ETag", f.gzipETag)
			http.ServeContent(w, r, f.name, time.Time{}, bytes.NewReader(f.gzipData))
			return
		}
	}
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
		sum := sha256.Sum256(data)
		ext := path.Ext(name)
		ctype, ok := contentTypes[ext]
		if !ok {
			ctype = "application/octet-stream"
		}
		cache := revalidate
		switch {
		case name == indexName:
			cache = noStore
		case strings.HasPrefix(name, assetsDir):
			cache = immutable
		}
		tagHex := hex.EncodeToString(sum[:16])
		entry := &file{
			name:  name,
			data:  data,
			etag:  `"` + tagHex + `"`,
			ctype: ctype,
			cache: cache,
		}
		if len(data) >= minGzipBytes && compressibleExt(ext) {
			var gzBuf bytes.Buffer
			if zw, zerr := gzip.NewWriterLevel(&gzBuf, gzip.BestCompression); zerr == nil {
				_, werr := zw.Write(data)
				cerr := zw.Close()
				if werr == nil && cerr == nil && gzBuf.Len() < len(data) {
					entry.gzipData = gzBuf.Bytes()
					entry.gzipETag = `"` + tagHex + `-gz"`
				}
			}
		}
		files[name] = entry
		return nil
	})
	return files, err
}
