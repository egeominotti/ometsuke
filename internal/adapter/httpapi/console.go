package httpapi

import (
	"net/http"
	"strings"
)

// The security headers every response carries, the API's as well as the
// console's. The policy allows only this origin's own files: no inline
// script or style (index.html has neither; React sets its computed positions
// through the CSSOM, which style-src does not govern), no data: images (the
// build has none: Vite inlines nothing, assetsInlineLimit is 0), no
// plug-ins, no <base>, and no framing. The console has no feature that needs
// a device or a sensor, so the permissions policy denies them all.
const (
	contentSecurityPolicy = "default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self'; " +
		"font-src 'self'; connect-src 'self'; object-src 'none'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'"
	permissionsPolicy = "accelerometer=(), camera=(), display-capture=(), geolocation=(), gyroscope=(), hid=(), " +
		"magnetometer=(), microphone=(), midi=(), payment=(), publickey-credentials-get=(), screen-wake-lock=(), " +
		"serial=(), usb=(), xr-spatial-tracking=()"
)

// secured sets the security headers before next answers, so that every
// response has them, refusals included. Every answer under /api is
// no-store: ledger data, and refusals that a later request may not get,
// are never kept by a cache; the console sets its own caching.
func secured(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", contentSecurityPolicy)
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Cross-Origin-Opener-Policy", "same-origin")
		h.Set("Cross-Origin-Resource-Policy", "same-origin")
		h.Set("Permissions-Policy", permissionsPolicy)
		if r.TLS != nil {
			h.Set("Strict-Transport-Security", "max-age=63072000; includeSubDomains")
		}
		if apiPath(r.URL.Path) || strings.HasPrefix(r.URL.Path, "/auth/") || r.URL.Path == "/metrics" {
			h.Set("Cache-Control", "no-store")
		}
		next.ServeHTTP(w, r)
	})
}

// routed sends a path equal to /api or under /api/ to api, so that an
// unknown API path keeps the mux's 404 and a wrong method its 405, and every
// other path to console. A nil console answers 404. A path that only becomes
// an API path once cleaned, such as /x/../api/v1, goes to console, which
// redirects it to the clean path.
func routed(api, console http.Handler, exposeMetrics bool) http.Handler {
	if console == nil {
		console = http.NotFoundHandler()
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if apiPath(r.URL.Path) || (exposeMetrics && r.URL.Path == "/metrics") {
			api.ServeHTTP(w, r)
			return
		}
		console.ServeHTTP(w, r)
	})
}

// apiPath reports whether p is /api or under /api/.
func apiPath(p string) bool { return p == "/api" || strings.HasPrefix(p, "/api/") }
