package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHostHeaderParsingAndEnterpriseStatusClamping(t *testing.T) {
	s := &server{auth: stubAuth{}, allowedHosts: []string{"hub.acme.io", "exact.acme.io:8443", "[2001:db8::1]"}}
	cases := []struct {
		host string
		want bool
	}{
		{"localhost:8080", true},
		{"127.0.0.1:443", true},
		{"[::1]:8443", true},
		{"[::1]", true},
		{"localhost:evil", false},
		{"hub.acme.io:99999", false},
		{"hub.acme.io:443", true},
		{"exact.acme.io:8443", true},
		{"exact.acme.io:443", false},
		{"[2001:db8::1]:443", true},
		{"2001:db8::1", false},
	}
	for _, tc := range cases {
		if got := s.hostAllowed(tc.host); got != tc.want {
			t.Errorf("hostAllowed(%q) = %v, want %v", tc.host, got, tc.want)
		}
	}

	// Out-of-range status codes from remote RPC agents must clamp to 502 and never panic.
	for _, bad := range []int{0, 200, 9999, -5} {
		rec := httptest.NewRecorder()
		writeEnterpriseErr(rec, bad, "remote error")
		if rec.Code != http.StatusBadGateway {
			t.Fatalf("writeEnterpriseErr(%d) code = %d, want 502", bad, rec.Code)
		}
	}
}
