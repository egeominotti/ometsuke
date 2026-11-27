package main

import (
	"bufio"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestIngressStreamsToUnixGatewayWithOriginalBrowserHeaders(t *testing.T) {
	path := filepath.Join(t.TempDir(), "console.sock")
	ln, clean, err := listenGatewaySocket(path)
	if err != nil {
		t.Fatal(err)
	}
	defer clean()
	if info, err := os.Stat(path); err != nil || info.Mode().Perm() != 0600 {
		t.Fatal("expected private socket")
	}
	up := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != "localhost:7071" || r.Header.Get("Origin") != "http://localhost:7071" || r.Header.Get("Ometsuke-Token") != "test-key" || r.Header.Get("Cookie") != "test=session" {
			t.Error("lost original gateway headers")
		}
		if r.URL.Path != "/api/v1/stream" {
			t.Error("unexpected path")
		}
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, "data: hello\n\n")
		w.(http.Flusher).Flush()
		<-r.Context().Done()
	})}
	go up.Serve(ln)
	defer up.Close()
	front := httptest.NewServer(newLabIngress(path))
	defer front.Close()
	req, err := http.NewRequestWithContext(t.Context(), "GET", front.URL+"/api/v1/stream", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Host = "localhost:7071"
	req.Header.Set("Origin", "http://localhost:7071")
	req.Header.Set("Ometsuke-Token", "test-key")
	req.AddCookie(&http.Cookie{Name: "test", Value: "session"})
	front.Client().Timeout = 3 * time.Second
	res, err := front.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	line, err := bufio.NewReader(res.Body).ReadString('\n')
	if err != nil || line != "data: hello\n" {
		t.Fatal("event stream unavailable", err)
	}
}

func TestGatewaySocketRecoversStaleSocketAndPreservesOtherFiles(t *testing.T) {
	path := filepath.Join(t.TempDir(), "console.sock")
	if err := os.WriteFile(path, []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := listenGatewaySocket(path); err == nil {
		t.Fatal("unexpected socket over regular file")
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != "keep" {
		t.Fatal("unrelated file changed")
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	old, err := net.ListenUnix("unix", &net.UnixAddr{Name: path, Net: "unix"})
	if err != nil {
		t.Fatal(err)
	}
	old.SetUnlinkOnClose(false)
	if _, _, err := listenGatewaySocket(path); err == nil {
		t.Fatal("replaced active listener")
	}
	if err := old.Close(); err != nil {
		t.Fatal(err)
	}
	_, clean, err := listenGatewaySocket(path)
	if err != nil {
		t.Fatal("could not recover stale socket", err)
	}
	clean()
	if _, err := os.Lstat(path); !os.IsNotExist(err) {
		t.Fatal("socket survived clean shutdown", err)
	}
}
