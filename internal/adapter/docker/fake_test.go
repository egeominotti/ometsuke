package docker

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port"
)

var _ port.ContainerDirectory = (*Directory)(nil)

const (
	// prefix is what Tetragon reports: the first 31 characters of full.
	prefix = "79468db89ca1f24eedc282e9a74ba93"
	full   = prefix + "0123456789abcdef0123456789abcdef0"
	absent = "0123456789abcdef0123456789abcde"
)

// fakeDocker answers /containers/{id}/json from containers, keyed by the ID
// asked for, and 404 for any other. status, when set, replaces every
// answer, and raw, when set, is every answer's body under 200. It fails the
// test on any method but GET, for every test of this package.
type fakeDocker struct {
	t          *testing.T
	mu         sync.Mutex
	containers map[string]inspect
	status     int
	raw        []byte
	delay      time.Duration
	asked      map[string]int
	methods    []string
}

// inspect is the part of Docker's inspect answer the adapter reads.
type inspect struct {
	ID     string `json:"Id"`
	Name   string `json:"Name"`
	Config struct {
		Image string `json:"Image"`
	} `json:"Config"`
}

func container(id, name, image string) inspect {
	c := inspect{ID: id, Name: name}
	c.Config.Image = image
	return c
}

func (f *fakeDocker) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	f.methods = append(f.methods, r.Method)
	if r.Method != http.MethodGet {
		f.t.Errorf("%s %s sent; the adapter may only send GET", r.Method, r.URL.Path)
	}
	id, ok := strings.CutPrefix(r.URL.Path, "/containers/")
	id, ok2 := strings.CutSuffix(id, "/json")
	if !ok || !ok2 {
		f.t.Errorf("path %q, want /containers/{id}/json", r.URL.Path)
	}
	f.asked[id]++
	c, found := f.containers[id]
	status, raw, delay := f.status, f.raw, f.delay
	f.mu.Unlock()
	time.Sleep(delay)
	switch {
	case raw != nil:
		_, _ = w.Write(raw)
	case status != 0:
		http.Error(w, `{"message":"boom"}`, status)
	case !found:
		http.Error(w, `{"message":"No such container: `+id+`"}`, http.StatusNotFound)
	default:
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(c)
	}
}

func (f *fakeDocker) times(id string) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.asked[id]
}

// requests counts every request f answered.
func (f *fakeDocker) requests() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.methods)
}

// set changes f while it serves.
func (f *fakeDocker) set(change func(f *fakeDocker)) {
	f.mu.Lock()
	defer f.mu.Unlock()
	change(f)
}

// clock is a time that only moves when the test says.
type clock struct {
	mu  sync.Mutex
	now time.Time
}

func (c *clock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *clock) advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}

// socketDir returns a short directory: macOS refuses a socket path past 104
// bytes, and t.TempDir's paths are longer.
func socketDir(t *testing.T) string {
	t.Helper()
	dir, err := os.MkdirTemp("", "dk")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	return dir
}

// serve starts f on a Unix socket and returns a directory reading it, its
// clock and its log.
func serve(t *testing.T, f *fakeDocker) (*Directory, *clock, *bytes.Buffer) {
	t.Helper()
	sock := filepath.Join(socketDir(t), "docker.sock")
	serveAt(t, f, sock)
	return newDirectory(t, "unix://"+sock)
}

// serveAt starts f on a Unix socket at sock.
func serveAt(t *testing.T, f *fakeDocker, sock string) {
	t.Helper()
	f.t = t
	f.asked = map[string]int{}
	ln, err := net.Listen("unix", sock)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewUnstartedServer(f)
	srv.Listener = ln
	srv.Start()
	t.Cleanup(srv.Close)
}

func newDirectory(t *testing.T, socket string) (*Directory, *clock, *bytes.Buffer) {
	t.Helper()
	var logs bytes.Buffer
	d := New(socket, slog.New(slog.NewTextHandler(&logs, nil)))
	c := &clock{now: time.Date(2026, 11, 25, 12, 0, 0, 0, time.UTC)}
	d.now = c.Now
	return d, c, &logs
}

func checkout() *fakeDocker {
	return &fakeDocker{containers: map[string]inspect{prefix: container(full, "/checkout-api", "nginx:1.27")}}
}

// cached counts the containers d keeps.
func (d *Directory) cached() int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return len(d.found)
}

// missing counts the misses d keeps.
func (d *Directory) missing() int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return len(d.missed)
}
