//go:build linux

package docker_test

import (
	"log/slog"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/egeominotti/ometsuke/internal/adapter/docker"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

const (
	labName  = "ometsuke-lab-names"
	labImage = "debian:trixie-slim"
)

// labDocker runs the docker command on the daemon at socket, the one the
// adapter asks, and returns its trimmed output.
func labDocker(t *testing.T, socket string, args ...string) (string, error) {
	t.Helper()
	cmd := exec.Command("docker", args...)
	cmd.Env = append(os.Environ(), "DOCKER_HOST="+socket)
	out, err := cmd.CombinedOutput()
	return strings.TrimSpace(string(out)), err
}

// TestLabPrefix checks on the lab VM that Docker resolves the 31-character
// prefix Tetragon reports. It is skipped unless OMETSUKE_LAB_DOCKER names
// the Docker socket, and it needs the docker command and the right to use
// the socket.
func TestLabPrefix(t *testing.T) {
	socket := os.Getenv("OMETSUKE_LAB_DOCKER")
	if socket == "" {
		t.Skip("set OMETSUKE_LAB_DOCKER to the lab VM's Docker socket, such as unix:///var/run/docker.sock")
	}
	_, _ = labDocker(t, socket, "rm", "-f", labName) // a run that was killed may have left it
	full, err := labDocker(t, socket, "run", "-d", "--name", labName, labImage, "sleep", "30")
	if err != nil {
		t.Fatalf("docker run: %v: %s", err, full)
	}
	t.Cleanup(func() {
		if out, err := labDocker(t, socket, "rm", "-f", labName); err != nil {
			t.Errorf("docker rm -f %s: %v: %s", labName, err, out)
		}
	})
	if len(full) != 64 {
		t.Fatalf("docker run printed %q, want a 64-character ID", full)
	}
	prefix := ledger.ContainerID(full[:31])
	d := docker.New(socket, slog.New(slog.NewTextHandler(os.Stderr, nil)))
	got, err := d.Lookup(t.Context(), prefix)
	if err != nil {
		t.Fatalf("Lookup(%q): %v", prefix, err)
	}
	want := ledger.Container{ID: prefix, Name: labName, Image: labImage}
	if got != want {
		t.Errorf("Lookup(%q) = %+v, want %+v", prefix, got, want)
	}
	t.Logf("Docker named %s (from %s) %q, image %q", prefix, full, got.Name, got.Image)
}
