//go:build linux

package workload_test

import (
	"crypto/rand"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/egeominotti/ometsuke/internal/adapter/workload"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
)

func TestLabWorkloadDiscovery(t *testing.T) {
	if os.Getenv("OMETSUKE_LAB_WORKLOAD_EGRESS") != "1" {
		t.Skip("requires the disposable Debian lab guest")
	}
	socket := "unix:///var/run/docker.sock"
	d := workload.New(socket, t.TempDir(), "/usr/local/bin/ometsuke")
	name := "ometsuke-egress-discovery-" + strings.ToLower(rand.Text()[:12])
	create := func() string {
		t.Helper()
		out, err := exec.CommandContext(t.Context(), "docker", "-H", socket, "run", "--pull", "never", "--network", "none", "-d", "--name", name, "debian:trixie-slim", "sleep", "180").Output()
		if err != nil {
			t.Fatal(err)
		}
		return strings.TrimSpace(string(out))
	}
	remove := func(id string) {
		t.Helper()
		if err := exec.Command("docker", "-H", socket, "rm", "-f", id).Run(); err != nil {
			t.Error(err)
		}
	}
	id := create()
	var removed bool
	t.Cleanup(func() {
		if !removed {
			remove(id)
		}
	})
	key := "docker:" + id
	porttest.RunEgressTargetsContract(t, d, key)
	first, err := d.Resolve(t.Context(), key)
	if err != nil || !first.Enforceable {
		t.Fatalf("container identity: %+v, %v", first, err)
	}
	remove(id)
	removed = true
	secondID := create()
	t.Cleanup(func() { remove(secondID) })
	second, err := d.Resolve(t.Context(), "docker:"+secondID)
	if err != nil {
		t.Fatal(err)
	}
	if second.Name != first.Name || second.Generation == first.Generation || second.Inode == first.Inode {
		t.Fatalf("replacement inherited prior identity: %+v", second)
	}
	if d.Verify(t.Context(), first) == nil {
		t.Fatal("retired ID still verified")
	}
}
