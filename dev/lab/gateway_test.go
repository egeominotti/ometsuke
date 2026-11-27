package main

import (
	"bufio"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLabGatewayAuthenticatesProxyAndRevokesRotatedSessions(t *testing.T) {
	const key = "AAAAAAAAAAAAAAAAAAAAAAAAAA"
	const host = "127.0.0.1:7079"
	const origin = "http://" + host
	path := filepath.Join(t.TempDir(), "operator.url")
	save := func(token string) {
		t.Helper()
		if err := os.WriteFile(path, []byte("http://127.0.0.1:7070/#k="+token+"\n"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		wantHost := r.Context().Value(http.LocalAddrContextKey).(net.Addr).String()
		if r.Host != wantHost || r.Header.Get("Origin") != "http://"+wantHost {
			t.Error("wrong upstream Host or Origin")
		}
		if r.Header.Get("Ometsuke-Token") != key || r.Header.Get("Cookie") != "" || r.Header.Get("X-Forwarded-Host") != "" {
			t.Error("wrong upstream session or mutation headers")
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()
	to, _ := url.Parse(server.URL)
	handler := newLabGateway(path, to, "")
	req := func(method, path, authority, requestOrigin, token string, cookie *http.Cookie) *httptest.ResponseRecorder {
		t.Helper()
		r := httptest.NewRequest(method, "http://"+authority+path, nil)
		if requestOrigin != "" {
			r.Header.Set("Origin", requestOrigin)
		}
		if token != "" {
			r.Header.Set("Ometsuke-Token", token)
		}
		if cookie != nil {
			r.AddCookie(cookie)
		}
		r.Header.Set("X-Forwarded-Host", "ignored.test")
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		return w
	}
	if w := req("GET", "/__dev/open", host, "", "", nil); w.Code != 200 || !strings.Contains(w.Header().Get("Content-Security-Policy"), "script-src 'self'") {
		t.Fatal("missing public login")
	}
	save(key)
	for _, p := range []string{"/", "/api/v1/alerts", "/assets/index.js", "/mcp"} {
		if w := req("GET", p, host, "", "", nil); w.Code != 401 || !strings.Contains(w.Body.String(), "docker compose -f compose.dev.yaml exec simulator /lab link") {
			t.Fatalf("anonymous %s: %d", p, w.Code)
		}
	}
	for _, r := range []struct{ host, origin, key string }{{"other.test", "http://other.test", key}, {host, "http://127.0.0.1:8000", key}, {host, "", key}, {host, origin, "wrong"}} {
		if w := req("POST", "/__dev/session", r.host, r.origin, r.key, nil); w.Code < 400 || len(w.Result().Cookies()) != 0 {
			t.Fatal("unauthorized session accepted", w.Code)
		}
	}
	w := req("POST", "/__dev/session", host, origin, key, nil)
	cookies := w.Result().Cookies()
	if w.Code != 204 || len(cookies) != 1 || !cookies[0].HttpOnly || cookies[0].SameSite != http.SameSiteStrictMode || cookies[0].Value == key {
		t.Fatal("missing private session cookie", w.Code)
	}
	c := cookies[0]
	if w := req("PUT", "/api/v1/alerts/channels/email", host, origin, key, c); w.Code != 204 {
		t.Fatal("refused authenticated request", w.Code)
	}
	for _, requestOrigin := range []string{"", "http://localhost:7079"} {
		if w := req("POST", "/api/v1/alerts", host, requestOrigin, key, c); w.Code != 403 {
			t.Fatal("accepted foreign or missing origin", w.Code)
		}
	}
	save("BBBBBBBBBBBBBBBBBBBBBBBBBB")
	if w := req("GET", "/api/v1/alerts", host, "", "", c); w.Code != 401 {
		t.Fatal("stale session accepted", w.Code)
	}
	if err := os.Chmod(path, 0644); err != nil {
		t.Fatal(err)
	}
	if w := req("POST", "/__dev/session", host, origin, "BBBBBBBBBBBBBBBBBBBBBBBBBB", nil); w.Code < 400 {
		t.Fatal("accepted non-private link")
	}
}

func TestLabGatewayStreamsEventsBeforeUpstreamCloses(t *testing.T) {
	const key = "AAAAAAAAAAAAAAAAAAAAAAAAAA"
	path := filepath.Join(t.TempDir(), "operator.url")
	if err := os.WriteFile(path, []byte("http://127.0.0.1:7070/#k="+key), 0600); err != nil {
		t.Fatal(err)
	}
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, "data: hello\n\n")
		w.(http.Flusher).Flush()
		<-r.Context().Done()
	}))
	defer up.Close()
	to, _ := url.Parse(up.URL)
	gateway := httptest.NewServer(newLabGateway(path, to, ""))
	defer gateway.Close()
	login, _ := http.NewRequestWithContext(t.Context(), "POST", gateway.URL+"/__dev/session", nil)
	login.Header.Set("Origin", gateway.URL)
	login.Header.Set("Ometsuke-Token", key)
	response, err := gateway.Client().Do(login)
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	cookies := response.Cookies()
	if len(cookies) != 1 {
		t.Fatal("no session")
	}
	req, _ := http.NewRequestWithContext(t.Context(), "GET", gateway.URL+"/api/v1/stream", nil)
	req.AddCookie(cookies[0])
	res, err := gateway.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	line, err := bufio.NewReader(res.Body).ReadString('\n')
	if err != nil || line != "data: hello\n" {
		t.Fatal("missing event", err)
	}
}
