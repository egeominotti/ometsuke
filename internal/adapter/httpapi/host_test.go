package httpapi_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/egeominotti/ometsuke/internal/adapter/httpapi"
	"github.com/egeominotti/ometsuke/internal/adapter/shared/apitypes"
	"github.com/egeominotti/ometsuke/internal/app/apptest"
)

func TestOnlyLoopbackHostsAreServed(t *testing.T) {
	sub := apptest.NewSubscription()
	h := httpapi.New(httpapi.Deps{Viewer: &apptest.Viewer{}, Feed: &apptest.Feed{Sub: sub}, Token: testToken})
	for _, tc := range []struct {
		host string
		ok   bool
	}{
		{"127.0.0.1:7070", true},
		{"127.0.0.2:80", true},
		{"[::1]:7070", true},
		{"[::1]", true},
		{"localhost:7070", true},
		{"LocalHost", true},
		{"evil.example", false},
		{"evil.example:7070", false},
		{"localhost.evil.example:7070", false},
		{"0.0.0.0:7070", false},
		{"192.168.1.5:7070", false},
		{"", false},
	} {
		t.Run(tc.host, func(t *testing.T) {
			// The stream is only tried where it must be refused: served, it
			// would not return.
			paths := []string{"/api/v1/entries"}
			if !tc.ok {
				paths = append(paths, "/api/v1/stream")
			}
			for _, path := range paths {
				req := httptest.NewRequest(http.MethodGet, path, nil)
				req.Host = tc.host
				rec := httptest.NewRecorder()
				h.ServeHTTP(rec, req)
				if tc.ok {
					if rec.Code != http.StatusOK {
						t.Errorf("GET %s with Host %q = %d, want 200", path, tc.host, rec.Code)
					}
					continue
				}
				if p := problem(t, rec.Result(), rec.Body.Bytes(), http.StatusForbidden, "Forbidden host"); p.Code == nil || *p.Code != apitypes.ProblemCodeForbiddenHost {
					t.Errorf("Host %q: code %v, want forbidden_host", tc.host, deref(p.Code))
				}
			}
		})
	}
	if sub.Closed() {
		t.Error("a request from a foreign host subscribed to the feed")
	}
}

// TestAPIResponsesAreNotStored checks that every answer under /api, a
// refusal or an unknown path included, tells caches not to keep it, and
// that the console's paths are left to the console.
func TestAPIResponsesAreNotStored(t *testing.T) {
	console := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.Header().Set("Cache-Control", "no-cache") })
	h := httpapi.New(httpapi.Deps{Viewer: &apptest.Viewer{}, Feed: &apptest.Feed{Sub: apptest.NewSubscription()}, Console: console, Token: testToken})
	for _, tc := range []struct {
		path, host string
		status     int
		cache      string
	}{
		{"/api/v1/entries", "127.0.0.1", http.StatusOK, "no-store"},
		{"/api/v1/containers", "127.0.0.1", http.StatusOK, "no-store"},
		{"/api/v1/density?buckets=many", "127.0.0.1", http.StatusBadRequest, "no-store"},
		{"/api/v1/nope", "127.0.0.1", http.StatusNotFound, "no-store"},
		{"/api", "127.0.0.1", http.StatusNotFound, "no-store"},
		{"/api/v1/entries", "evil.example", http.StatusForbidden, "no-store"},
		{"/events", "127.0.0.1", http.StatusOK, "no-cache"},
		{"/apiary", "127.0.0.1", http.StatusOK, "no-cache"},
	} {
		req := httptest.NewRequest(http.MethodGet, tc.path, nil)
		req.Host = tc.host
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != tc.status || rec.Header().Get("Cache-Control") != tc.cache {
			t.Errorf("GET %s for %s = %d with Cache-Control %q, want %d with %q",
				tc.path, tc.host, rec.Code, rec.Header().Get("Cache-Control"), tc.status, tc.cache)
		}
	}
}
