package e2e

import (
	"io"
	"maps"
	"net/http"
	"regexp"
	"strings"
	"testing"
	"time"
)

type wireDensity struct {
	From          string `json:"from"`
	Until         string `json:"until"`
	BucketSeconds int    `json:"bucket_seconds"`
	Total         int    `json:"total"`
	Buckets       []struct {
		Low      int `json:"low"`
		Medium   int `json:"medium"`
		High     int `json:"high"`
		Critical int `json:"critical"`
	} `json:"buckets"`
}

func TestBinaryListsContainers(t *testing.T) {
	p := start(t, "")
	p.entries(11, 5*time.Second)

	var list struct {
		Containers []struct {
			ID    string `json:"id"`
			Name  string `json:"name"`
			Image string `json:"image"`
		} `json:"containers"`
	}
	p.getJSON("/api/v1/containers", &list)
	if len(list.Containers) != 1 {
		t.Fatalf("containers = %+v, want exactly one", list.Containers)
	}
	c := list.Containers[0]
	if c.ID != containerID || c.Name != "checkout-api" || c.Image != "registry.example/checkout-api:2.4.1" {
		t.Errorf("container = %+v", c)
	}
}

func TestBinaryCountsDensity(t *testing.T) {
	p := start(t, "")
	p.entries(11, 5*time.Second)

	var d wireDensity
	p.getJSON("/api/v1/density", &d)
	if d.Total != 11 || len(d.Buckets) != 30 || d.BucketSeconds != 30 {
		t.Fatalf("total %d, %d buckets of %d seconds, want 11 and 30 of 30", d.Total, len(d.Buckets), d.BucketSeconds)
	}
	if d.From != "2026-11-25T13:47:30Z" || d.Until != "2026-11-25T14:02:30Z" {
		t.Errorf("window = %s to %s", d.From, d.Until)
	}
	type counts struct{ low, medium, high, critical int }
	want := map[int]counts{29: {low: 7, critical: 1}, 21: {low: 1}, 23: {low: 1}, 26: {low: 1}}
	for i, b := range d.Buckets {
		if got := (counts{b.Low, b.Medium, b.High, b.Critical}); got != want[i] {
			t.Errorf("bucket %d = %+v, want %+v", i, got, want[i])
		}
	}

	// Out of range, and present but zero: only an absent parameter means
	// the default.
	for _, query := range []string{"window_seconds=10", "window_seconds=0", "buckets=0"} {
		resp, err := client.Get(p.base + "/api/v1/density?" + query)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusBadRequest {
			t.Errorf("%s status = %d, want 400", query, resp.StatusCode)
		}
	}
}

// fetch sends one request to the binary, with the given Host unless it is
// empty, and returns the response with its body read.
func (p *proc) fetch(method, path, host string) (*http.Response, string) {
	p.t.Helper()
	req, err := http.NewRequest(method, p.base+path, nil)
	if err != nil {
		p.t.Fatal(err)
	}
	if host != "" {
		req.Host = host
	}
	resp, err := client.Do(req)
	if err != nil {
		p.t.Fatalf("%s %s: %v", method, path, err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		p.t.Fatalf("read %s: %v", path, err)
	}
	return resp, string(body)
}

// expect fails unless resp has status and each header in want has its value.
func expect(t *testing.T, what string, resp *http.Response, status int, want map[string]string) {
	t.Helper()
	if resp.StatusCode != status {
		t.Errorf("%s = %d, want %d", what, resp.StatusCode, status)
	}
	for name, value := range want {
		if got := resp.Header.Get(name); got != value {
			t.Errorf("%s %s = %q, want %q", what, name, got, value)
		}
	}
}

func TestBinaryServesConsole(t *testing.T) {
	p := start(t, "")
	secure := map[string]string{
		"Content-Security-Policy":      "default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self'; font-src 'self'; connect-src 'self'; object-src 'none'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'",
		"X-Content-Type-Options":       "nosniff",
		"Referrer-Policy":              "no-referrer",
		"Cross-Origin-Opener-Policy":   "same-origin",
		"Cross-Origin-Resource-Policy": "same-origin",
		"Permissions-Policy":           "accelerometer=(), camera=(), display-capture=(), geolocation=(), gyroscope=(), hid=(), magnetometer=(), microphone=(), midi=(), payment=(), publickey-credentials-get=(), screen-wake-lock=(), serial=(), usb=(), xr-spatial-tracking=()",
	}
	with := func(extra map[string]string) map[string]string {
		m := map[string]string{}
		maps.Copy(m, secure)
		maps.Copy(m, extra)
		return m
	}
	html := map[string]string{"Content-Type": "text/html; charset=utf-8", "Cache-Control": "no-cache"}

	resp, index := p.fetch(http.MethodGet, "/", "")
	expect(t, "GET /", resp, http.StatusOK, with(html))
	for _, tag := range []string{`<div id="root"></div>`, `<script src="/theme-boot.js"></script>`} {
		if !strings.Contains(index, tag) {
			t.Errorf("GET / lacks %s:\n%s", tag, index)
		}
	}
	script := regexp.MustCompile(`<script type="module" crossorigin src="(/assets/[^"]+\.js)"></script>`).FindStringSubmatch(index)
	style := regexp.MustCompile(`<link rel="stylesheet" crossorigin href="(/assets/[^"]+\.css)">`).FindStringSubmatch(index)
	if script == nil || style == nil {
		t.Fatalf("GET / names no module script or no stylesheet under /assets/:\n%s", index)
	}
	immutable := "public, max-age=31536000, immutable"
	resp, _ = p.fetch(http.MethodGet, script[1], "")
	expect(t, "GET "+script[1], resp, http.StatusOK, with(map[string]string{"Content-Type": "text/javascript; charset=utf-8", "Cache-Control": immutable}))
	resp, _ = p.fetch(http.MethodGet, style[1], "")
	expect(t, "GET "+style[1], resp, http.StatusOK, with(map[string]string{"Content-Type": "text/css; charset=utf-8", "Cache-Control": immutable}))

	resp, events := p.fetch(http.MethodGet, "/events", "")
	expect(t, "GET /events", resp, http.StatusOK, with(html))
	if events != index {
		t.Error("GET /events is not the document GET / answers")
	}
	resp, boot := p.fetch(http.MethodGet, "/theme-boot.js", "")
	expect(t, "GET /theme-boot.js", resp, http.StatusOK, with(map[string]string{"Content-Type": "text/javascript; charset=utf-8", "Cache-Control": "no-cache"}))
	if !strings.Contains(boot, "ometsuke.theme") {
		t.Errorf("GET /theme-boot.js is not the theme boot script:\n%s", boot)
	}
	resp, license := p.fetch(http.MethodGet, "/licenses/jost-OFL.txt", "")
	expect(t, "GET /licenses/jost-OFL.txt", resp, http.StatusOK, with(map[string]string{"Content-Type": "text/plain; charset=utf-8", "Cache-Control": "no-cache"}))
	if !strings.Contains(license, "SIL OPEN FONT LICENSE") {
		t.Errorf("GET /licenses/jost-OFL.txt is not the font licence")
	}

	resp, _ = p.fetch(http.MethodGet, "/assets/missing.js", "")
	expect(t, "GET /assets/missing.js", resp, http.StatusNotFound, secure)
	// Nothing under /api is kept by a cache, errors included.
	resp, body := p.fetch(http.MethodGet, "/api/v1/nope", "")
	expect(t, "GET /api/v1/nope", resp, http.StatusNotFound, with(map[string]string{"Content-Type": "text/plain; charset=utf-8", "Cache-Control": "no-store"}))
	if strings.Contains(body, "root") {
		t.Error("an unknown API path answered the console")
	}
	resp, _ = p.fetch(http.MethodGet, "/api/v1/entries", "")
	expect(t, "GET /api/v1/entries", resp, http.StatusOK, with(map[string]string{"Content-Type": "application/json", "Cache-Control": "no-store"}))
	resp, _ = p.fetch(http.MethodGet, "/api/v1/density?buckets=0", "")
	expect(t, "GET /api/v1/density?buckets=0", resp, http.StatusBadRequest, with(map[string]string{"Content-Type": "application/problem+json", "Cache-Control": "no-store"}))

	for _, path := range []string{"/", "/events", script[1], "/theme-boot.js", "/api/v1/entries"} {
		resp, _ = p.fetch(http.MethodGet, path, "evil.example")
		refusal := map[string]string{"Content-Type": "application/problem+json"}
		if strings.HasPrefix(path, "/api/") {
			refusal["Cache-Control"] = "no-store"
		}
		expect(t, "GET "+path+" for evil.example", resp, http.StatusForbidden, with(refusal))
	}
}
