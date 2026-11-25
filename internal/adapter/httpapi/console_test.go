package httpapi_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/egeominotti/ometsuke/internal/adapter/httpapi"
	"github.com/egeominotti/ometsuke/internal/app/apptest"
)

// console stands in for the web handler and counts its calls.
type console struct{ calls atomic.Int32 }

func (c *console) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	c.calls.Add(1)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = io.WriteString(w, `<div id="root"></div>`)
}

func withConsole(c http.Handler) http.Handler {
	return httpapi.New(httpapi.Deps{Viewer: &apptest.Viewer{}, Feed: &apptest.Feed{Sub: apptest.NewSubscription()}, Console: c, Token: testToken})
}

// do sends one request to h, with Host 127.0.0.1:7070 unless host is set.
func do(t *testing.T, h http.Handler, method, target, host string) (*http.Response, []byte) {
	t.Helper()
	req := httptest.NewRequest(method, target, nil)
	req.Host = "127.0.0.1:7070"
	if host != "" {
		req.Host = host
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec.Result(), rec.Body.Bytes()
}

func TestConsoleIsBehindTheHostCheck(t *testing.T) {
	c := &console{}
	for _, target := range []string{"/", "/events", "/assets/index.js", "/theme-boot.js"} {
		resp, body := do(t, withConsole(c), http.MethodGet, target, "evil.example")
		problem(t, resp, body, http.StatusForbidden, "Forbidden host")
	}
	if n := c.calls.Load(); n != 0 {
		t.Errorf("the console was called %d times for a foreign host", n)
	}
}

func TestAPIPathsNeverReachTheConsole(t *testing.T) {
	c := &console{}
	for _, tc := range []struct {
		method, target string
		status         int
		contentType    string
	}{
		{http.MethodGet, "/api/v1/nope", http.StatusNotFound, "text/plain; charset=utf-8"},
		{http.MethodGet, "/api/v1/nope.js", http.StatusNotFound, "text/plain; charset=utf-8"},
		{http.MethodGet, "/api/", http.StatusNotFound, "text/plain; charset=utf-8"},
		{http.MethodGet, "/api", http.StatusNotFound, "text/plain; charset=utf-8"},
		// Refused by the guard before the router: it names no origin.
		{http.MethodPost, "/api/v1/entries", http.StatusForbidden, "application/problem+json"},
	} {
		resp, body := do(t, withConsole(c), tc.method, tc.target, "")
		if resp.StatusCode != tc.status {
			t.Errorf("%s %s = %d, want %d; body %s", tc.method, tc.target, resp.StatusCode, tc.status, body)
		}
		if got := resp.Header.Get("Content-Type"); got != tc.contentType {
			t.Errorf("%s %s Content-Type = %q, want %q", tc.method, tc.target, got, tc.contentType)
		}
		if strings.Contains(string(body), "root") {
			t.Errorf("%s %s answered the console: %s", tc.method, tc.target, body)
		}
	}
	if n := c.calls.Load(); n != 0 {
		t.Errorf("the console was called %d times for API paths", n)
	}
}

func TestOtherPathsReachTheConsole(t *testing.T) {
	for _, target := range []string{"/", "/events", "/apis", "/api.js", "/tree/abc"} {
		c := &console{}
		resp, body := do(t, withConsole(c), http.MethodGet, target, "")
		if resp.StatusCode != http.StatusOK || string(body) != `<div id="root"></div>` {
			t.Errorf("GET %s = %d %q, want the console", target, resp.StatusCode, body)
		}
		if n := c.calls.Load(); n != 1 {
			t.Errorf("GET %s called the console %d times, want 1", target, n)
		}
	}
}

func TestNilConsoleIsAPIOnly(t *testing.T) {
	h := withConsole(nil)
	resp, _ := do(t, h, http.MethodGet, "/", "")
	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("GET / without a console = %d, want 404", resp.StatusCode)
	}
	if resp, _ := do(t, h, http.MethodGet, "/api/v1/entries", ""); resp.StatusCode != http.StatusOK {
		t.Errorf("GET /api/v1/entries without a console = %d, want 200", resp.StatusCode)
	}
}

// securityHeaders are the headers every response carries, exactly.
var securityHeaders = map[string]string{
	"Content-Security-Policy":      "default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self'; font-src 'self'; connect-src 'self'; object-src 'none'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'",
	"X-Content-Type-Options":       "nosniff",
	"Referrer-Policy":              "no-referrer",
	"Cross-Origin-Opener-Policy":   "same-origin",
	"Cross-Origin-Resource-Policy": "same-origin",
	"Permissions-Policy":           "accelerometer=(), camera=(), display-capture=(), geolocation=(), gyroscope=(), hid=(), magnetometer=(), microphone=(), midi=(), payment=(), publickey-credentials-get=(), screen-wake-lock=(), serial=(), usb=(), xr-spatial-tracking=()",
}

func TestEveryResponseCarriesTheSecurityHeaders(t *testing.T) {
	for _, tc := range []struct {
		name, method, target, host string
		console                    http.Handler
	}{
		{"console", http.MethodGet, "/", "", &console{}},
		{"console route", http.MethodGet, "/events", "", &console{}},
		{"api", http.MethodGet, "/api/v1/entries", "", &console{}},
		{"api problem", http.MethodGet, "/api/v1/entries?limit=x", "", &console{}},
		{"api 404", http.MethodGet, "/api/v1/nope", "", &console{}},
		{"api 405", http.MethodPost, "/api/v1/entries", "", &console{}},
		{"foreign host", http.MethodGet, "/", "evil.example", &console{}},
		{"no console", http.MethodGet, "/", "", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			resp, _ := do(t, withConsole(tc.console), tc.method, tc.target, tc.host)
			for name, want := range securityHeaders {
				if got := resp.Header.Values(name); len(got) != 1 || got[0] != want {
					t.Errorf("%s = %q, want exactly %q", name, got, want)
				}
			}
		})
	}
}
