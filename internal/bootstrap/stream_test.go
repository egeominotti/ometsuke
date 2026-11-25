package bootstrap

import (
	"bufio"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// burstRecording writes a recording of n exec events and returns its path.
func burstRecording(t *testing.T, n int) string {
	t.Helper()
	var b strings.Builder
	for i := range n {
		at := time.Date(2026, 11, 25, 10, 0, 0, i*1000, time.UTC).Format(time.RFC3339Nano)
		fmt.Fprintf(&b, `{"process_exec":{"process":{"exec_id":"burst-%d","pid":%d,"binary":"/bin/true","start_time":%q}},"node_name":"lab","time":%q}`+"\n",
			i, i+100, at, at)
	}
	path := filepath.Join(t.TempDir(), "burst.jsonl")
	if err := os.WriteFile(path, []byte(b.String()), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// dialStream sends GET /api/v1/stream to ln before anything serves it, so
// the stream is subscribed before ingest publishes its first batch. It
// returns the reader of the response.
func dialStream(t *testing.T, ln net.Listener) *bufio.Reader {
	t.Helper()
	conn, err := net.Dial("tcp", ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	if err := conn.SetDeadline(time.Now().Add(10 * time.Second)); err != nil {
		t.Fatal(err)
	}
	if _, err := fmt.Fprintf(conn, "GET /api/v1/stream HTTP/1.1\r\nHost: %s\r\n\r\n", ln.Addr()); err != nil {
		t.Fatal(err)
	}
	return bufio.NewReader(conn)
}

func TestStreamKeepsUpWithABurstLargerThanABatch(t *testing.T) {
	const n = 600
	ln := listen(t)
	br := dialStream(t, ln)
	startOn(t, ln, Config{DataDir: filepath.Join(t.TempDir(), "data"), Replay: burstRecording(t, n)})

	// The body is not closed: closing it would drain the endless stream.
	// The connection's cleanup ends it instead.
	resp, err := http.ReadResponse(br, nil)
	if err != nil {
		t.Fatalf("read stream response: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("stream status = %d", resp.StatusCode)
	}
	body := bufio.NewReader(resp.Body)
	for got := 0; got < n; {
		line, err := body.ReadString('\n')
		if err != nil {
			t.Fatalf("stream ended after %d of %d entries: %v", got, n, err)
		}
		switch line {
		case "event: entry\n":
			got++
		case "event: reset\n":
			t.Fatalf("reset after %d of %d entries", got, n)
		}
	}
}
