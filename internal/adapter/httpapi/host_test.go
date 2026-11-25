package httpapi_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/egeominotti/ometsuke/internal/adapter/httpapi"
	"github.com/egeominotti/ometsuke/internal/app/apptest"
)

func TestOnlyLoopbackHostsAreServed(t *testing.T) {
	sub := apptest.NewSubscription()
	h := httpapi.New(&apptest.Viewer{}, &apptest.Feed{Sub: sub}, nil, nil, nil)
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
				problem(t, rec.Result(), rec.Body.Bytes(), http.StatusForbidden, "Forbidden host")
			}
		})
	}
	if sub.Closed() {
		t.Error("a request from a foreign host subscribed to the feed")
	}
}
