package bootstrap

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

var linkLine = regexp.MustCompile(`^Open the console: (http://127\.0\.0\.1:\d+)/#k=([A-Za-z0-9]{26})\n$`)

// served runs Serve and waits for it to listen; it returns the base URL,
// the token of the link it printed, the link output and the logs.
func served(t *testing.T) (base, token string, link, logs *lockedBuffer) {
	t.Helper()
	link, logs = &lockedBuffer{}, &lockedBuffer{}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	cfg := Config{DataDir: filepath.Join(t.TempDir(), "data"), Replay: fixture}
	go func() { done <- Serve(ctx, cfg, listen(t), slog.New(slog.NewTextHandler(logs, nil)), link) }()
	t.Cleanup(func() { cancel(); <-done })
	deadline := time.Now().Add(5 * time.Second)
	for !strings.Contains(logs.String(), "msg=listening") {
		if time.Now().After(deadline) {
			t.Fatalf("Serve did not listen within 5 s: %s", logs.String())
		}
		time.Sleep(10 * time.Millisecond)
	}
	m := linkLine.FindStringSubmatch(link.String())
	if m == nil {
		t.Fatalf("Serve printed %q, want one line with the console's link", link.String())
	}
	return m[1], m[2], link, logs
}

// answer sends one request and returns its status and body.
func answer(t *testing.T, method, url string, header map[string]string) (int, string) {
	t.Helper()
	req, err := http.NewRequest(method, url, strings.NewReader("{}"))
	if err != nil {
		t.Fatal(err)
	}
	for k, v := range header {
		req.Header.Set(k, v)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(body)
}

// TestServePrintsTheTokenOnceAndNowhereElse: the one-time link is the only
// place the token appears; no page, answer or log line carries it.
func TestServePrintsTheTokenOnceAndNowhereElse(t *testing.T) {
	base, token, link, logs := served(t)
	for _, path := range []string{"/", "/index.html", "/events", "/api/v1/entries", "/theme-boot.js"} {
		if _, body := answer(t, http.MethodGet, base+path, nil); strings.Contains(body, token) {
			t.Errorf("GET %s carries the token", path)
		}
	}
	own := map[string]string{"Origin": base, "Content-Type": "application/json", "Ometsuke-Token": token}
	if status, _ := answer(t, http.MethodPost, base+"/api/v1/entries", own); status != http.StatusMethodNotAllowed {
		t.Errorf("a POST with the printed token = %d, want the router's 405 past the guard", status)
	}
	for _, header := range []map[string]string{
		{"Content-Type": "application/json", "Ometsuke-Token": token},
		{"Origin": base, "Content-Type": "text/plain", "Ometsuke-Token": token},
		{"Origin": base, "Content-Type": "application/json", "Ometsuke-Token": token + "x"},
	} {
		status, body := answer(t, http.MethodPost, base+"/api/v1/entries", header)
		if status/100 != 4 || strings.Contains(body, token) {
			t.Errorf("a refused POST = %d %q, want a 4xx without the token", status, body)
		}
	}
	if n := strings.Count(link.String(), token); n != 1 {
		t.Errorf("the token was printed %d times", n)
	}
	if strings.Contains(logs.String(), token) {
		t.Errorf("a log line carries the token:\n%s", logs.String())
	}
	if !strings.Contains(logs.String(), `msg="console link printed"`) {
		t.Errorf("no log line says where the link went:\n%s", logs.String())
	}
	if _, other, _, _ := served(t); other == token {
		t.Error("a second start printed the same token")
	}
}
