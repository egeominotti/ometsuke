package health_test

import (
	"errors"
	"testing"

	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/health"
)

func TestSocketPathTakesUnixAndAnAbsolutePath(t *testing.T) {
	got, err := health.SocketPath("unix:///var/run/tetragon/tetragon.sock")
	if err != nil || got != "/var/run/tetragon/tetragon.sock" {
		t.Fatalf("SocketPath = %q, %v, want the path", got, err)
	}
}

func TestSocketPathRefusesEverythingElse(t *testing.T) {
	for _, addr := range []string{
		"",
		"tcp://127.0.0.1:1",
		"127.0.0.1:54321",
		"localhost:54321",
		"unix://relative.sock",
		"unix://",
		"unix:///",
		"unix:///var/run/te\x00tragon.sock",
		"unix:///var/run/tetragon#x.sock",
		"unix:///var/run/tetragon.sock?x=1",
		"unix:///var/run/tetra%67on.sock",
		"/var/run/tetragon/tetragon.sock",
		"UNIX:///var/run/tetragon/tetragon.sock",
	} {
		if _, err := health.SocketPath(addr); !errors.Is(err, errs.ErrInvalid) {
			t.Errorf("SocketPath(%q) = %v, want ErrInvalid", addr, err)
		}
	}
}
