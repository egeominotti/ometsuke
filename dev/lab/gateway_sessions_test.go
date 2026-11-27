package main

import (
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"testing"
)

func TestGatewaySessionsCoexistOnOneHostAtDifferentPorts(t *testing.T) {
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Cookie") != "" {
			t.Error("session cookies reached the console")
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer up.Close()
	to, _ := url.Parse(up.URL)
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	client := &http.Client{Jar: jar}
	var gateways []string
	for _, key := range []string{"AAAAAAAAAAAAAAAAAAAAAAAAAA", "BBBBBBBBBBBBBBBBBBBBBBBBBB"} {
		path := filepath.Join(t.TempDir(), "operator.url")
		if err := os.WriteFile(path, []byte("http://127.0.0.1:7070/#k="+key), 0600); err != nil {
			t.Fatal(err)
		}
		s := httptest.NewServer(newLabGateway(path, to, ""))
		t.Cleanup(s.Close)
		req, _ := http.NewRequestWithContext(t.Context(), "POST", s.URL+"/__dev/session", nil)
		req.Header.Set("Origin", s.URL)
		req.Header.Set("Ometsuke-Token", key)
		res, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != 204 {
			t.Fatal("login failed", res.StatusCode)
		}
		gateways = append(gateways, s.URL)
	}
	for _, g := range gateways {
		req, _ := http.NewRequestWithContext(t.Context(), "GET", g+"/alerts", nil)
		res, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != 204 {
			t.Errorf("lost session on %s after opening second stack: %d", g, res.StatusCode)
		}
	}
}
