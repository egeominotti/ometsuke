package docker

import (
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"sync/atomic"
	"testing"
)

func TestDirectoryAddedFilesParsesAndCachesChanges(t *testing.T) {
	dir, err := os.MkdirTemp("/tmp", "om-dk-*")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	sock := filepath.Join(dir, "d.sock")
	ln, err := net.Listen("unix", sock)
	if err != nil {
		t.Fatal(err)
	}
	var hits atomic.Int32
	srv := &httptest.Server{
		Listener: ln,
		Config: &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodGet || r.URL.Path != "/containers/abcdef012345/changes" {
				http.NotFound(w, r)
				return
			}
			hits.Add(1)
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`[
				{"Path":"/usr/local/bin/dropper","Kind":1},
				{"Path":"/etc/crontab","Kind":0},
				{"Path":"/var/cache/deleted","Kind":2},
				{"Path":"/usr/local/bin/dropper","Kind":1}
			]`))
		})},
	}
	srv.Start()
	defer srv.Close()

	d := New("unix://"+sock, slog.New(slog.NewTextHandler(io.Discard, nil)))
	paths, known, err := d.AddedFiles(t.Context(), "abcdef012345")
	if err != nil || !known {
		t.Fatalf("AddedFiles = %v, %v, %v; want known=true", paths, known, err)
	}
	want := []string{"/etc/crontab", "/usr/local/bin/dropper"}
	if !slices.Equal(paths, want) {
		t.Fatalf("paths = %v, want %v", paths, want)
	}
	// Second call hits short TTL cache.
	paths2, known2, err := d.AddedFiles(t.Context(), "abcdef012345")
	if err != nil || !known2 || !slices.Equal(paths2, want) || hits.Load() != 1 {
		t.Fatalf("cached AddedFiles = %v, %v, %v (hits=%d)", paths2, known2, err, hits.Load())
	}
	// Missing container degrades gracefully.
	if _, known, err := d.AddedFiles(t.Context(), "000000000000"); err != nil || known {
		t.Fatalf("missing container = known:%v err:%v; want false, nil", known, err)
	}
}
