//go:build linux

package tetragon_test

import (
	"context"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/tetragon"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/domain/policy"
	"github.com/egeominotti/ometsuke/internal/integration/policytest"
)

func TestLabPolicyGateway(t *testing.T) {
	a := labAgent(t, tetragon.Dialer{})
	_, lab := policytest.Fixtures(t, "../../../testdata/policies")
	porttest.RunPolicyGatewayContract(t, a, lab, os.Getenv("OMETSUKE_LAB_ALLOW_ENFORCE") == porttest.LabEnforce)
}

func TestLabCounters(t *testing.T) {
	a := labAgent(t, tetragon.Dialer{})
	_, lab := policytest.Fixtures(t, "../../../testdata/policies")
	read := func() (policy.Status, bool) {
		t.Helper()
		rows, err := a.Policies(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		for _, row := range rows {
			if row.Name == porttest.LabWatch {
				return row, true
			}
		}
		return policy.Status{}, false
	}
	if _, exists := read(); exists {
		t.Fatal("watch policy is already loaded")
	}
	// Take exclusive ownership of the path named by this synthetic fixture.
	const dir = "/tmp/ometsuke-lab"
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatalf("create fresh lab directory: %v", err)
	}
	t.Cleanup(func() {
		if err := os.Remove(dir); err != nil {
			t.Error(err)
		}
	})
	probe := filepath.Join(dir, "probe")
	body, err := os.ReadFile("/usr/bin/bash")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(probe, body, 0700); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Remove(probe); err != nil {
			t.Error(err)
		}
	})
	if err := a.AddPolicy(t.Context(), lab.Watch); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := a.DeletePolicy(context.Background(), porttest.LabWatch); err != nil {
			t.Error(err)
		}
	})
	p, exists := read()
	if !exists || p.Mode != policy.WatchOnly || p.State != policy.Enabled || len(p.Hooks) != 1 || p.Hooks[0].State != policy.HookLoaded || p.Counters != (policy.Counters{}) {
		t.Fatalf("watch fixture not ready: %+v", p)
	}
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	// Bash's numeric port is positional data. Only the copy matches the binary prefix.
	_, port, err := net.SplitHostPort(listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	connect := func(binary string) {
		t.Helper()
		cmd := exec.CommandContext(t.Context(), binary, "-c", `echo >"/dev/tcp/127.0.0.1/$1"`, "probe", port)
		if err := cmd.Run(); err != nil {
			t.Fatalf("loopback connection from %s: %v", binary, err)
		}
	}
	connect("/usr/bin/bash")
	if p, _ := read(); p.Counters.Post != 0 {
		t.Fatalf("unmatched process counted: %+v", p.Counters)
	}
	connect(probe)
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		p, _ := read()
		if p.Counters.Post >= 1 && p.Counters.Acted() == 0 {
			return
		}
		time.Sleep(25 * time.Millisecond)
	}
	t.Fatal("matched process did not produce a post within five seconds")
}
