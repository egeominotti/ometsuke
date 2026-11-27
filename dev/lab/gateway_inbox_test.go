package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGatewayInboxShowsEscapedMessagesOnlyAfterLogin(t *testing.T) {
	const key = "CCCCCCCCCCCCCCCCCCCCCCCCCC"
	file := filepath.Join(t.TempDir(), "operator.url")
	if err := os.WriteFile(file, []byte("http://127.0.0.1:7070/#k="+key), 0600); err != nil {
		t.Fatal(err)
	}
	calls := 0
	inbox := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if r.URL.Path != "/inbox" || r.Method != "GET" || r.Header.Get("Cookie") != "" || r.Header.Get("Ometsuke-Token") != "" {
			t.Error("unexpected inbox request")
		}
		fmt.Fprint(w, `[{"channel":"email","text":"first & earlier","received_at":"2026-01-01T08:05:06Z"},{"channel":"telegram","text":"<sample>","received_at":"2026-01-02T09:10:11Z"}]`)
	}))
	defer inbox.Close()
	to, _ := url.Parse("http://127.0.0.1:7070")
	gateway := newLabGateway(file, to, inbox.URL+"/inbox")
	req := httptest.NewRequest("GET", "http://localhost:17070/__dev/inbox", nil)
	w := httptest.NewRecorder()
	gateway.ServeHTTP(w, req)
	if w.Code != http.StatusUnauthorized || calls != 0 {
		t.Fatal("anonymous inbox access", w.Code)
	}
	login := httptest.NewRequest("POST", "http://localhost:17070/__dev/session", nil)
	login.Header.Set("Origin", "http://localhost:17070")
	login.Header.Set("Ometsuke-Token", key)
	w = httptest.NewRecorder()
	gateway.ServeHTTP(w, login)
	cookies := w.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatal("no session")
	}
	req.AddCookie(cookies[0])
	req.Header.Set("Ometsuke-Token", key)
	w = httptest.NewRecorder()
	gateway.ServeHTTP(w, req)
	body := w.Body.String()
	if w.Code != http.StatusOK || calls != 1 {
		t.Fatal("inbox unavailable", w.Code)
	}
	for _, part := range []string{"&lt;sample&gt;", "email", "2026-01-02", "first &amp; earlier", `href="/alerts"`} {
		if !strings.Contains(body, part) {
			t.Errorf("inbox missing %q", part)
		}
	}
	if strings.Contains(body, "<sample>") || strings.Index(body, "&lt;sample&gt;") > strings.Index(body, "first &amp; earlier") {
		t.Error("message rendered unsafely or out of order")
	}
}
