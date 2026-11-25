//go:build linux

package e2e

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// TestLabHealth runs the binary on the lab VM's real Tetragon and its
// metrics: Health lists the five stages with what the agent received, the
// kernel the VM runs, the probes in the mockup's words, and the top bar
// names the version. It is skipped unless OMETSUKE_LAB_TETRAGON and
// OMETSUKE_LAB_TETRAGON_METRICS are set.
func TestLabHealth(t *testing.T) {
	socket, metrics := os.Getenv("OMETSUKE_LAB_TETRAGON"), os.Getenv("OMETSUKE_LAB_TETRAGON_METRICS")
	if socket == "" || metrics == "" {
		t.Skip("set OMETSUKE_LAB_TETRAGON and OMETSUKE_LAB_TETRAGON_METRICS")
	}
	addr := freeAddr(t)
	p := spawn(t, "-listen", addr, "-data", filepath.Join(t.TempDir(), "data"), "-tetragon", socket, "-tetragon-metrics", metrics)
	p.base = "http://" + addr
	p.waitReady()
	p.waitAgent("connected")
	time.Sleep(2 * time.Second) // the sampler's baseline

	var h struct {
		Summary []struct{ Text string }
		Stages  []struct {
			Stage, Load string
			Lost        struct{ Count int }
		}
		Kernel struct {
			Line   string
			Probes []struct{ Name, Note, State string }
		}
		Agent struct {
			Version string
			Rows    []struct{ Label, Value string }
		}
	}
	p.getJSON("/api/v1/health", &h)
	t.Logf("health: %+v", h)
	var names []string
	for _, s := range h.Stages {
		names = append(names, s.Stage)
	}
	if want := "Kernel ring buffer|Agent queue|Missing process data|Stream to Ometsuke|Ometsuke ledger"; strings.Join(names, "|") != want {
		t.Fatalf("stages = %v, want %s", names, want)
	}
	if !strings.HasSuffix(h.Stages[0].Load, " received") || h.Stages[0].Load == "0 received" {
		t.Errorf("ring buffer load = %q, want what it received", h.Stages[0].Load)
	}
	if !strings.HasPrefix(h.Kernel.Line, "Linux 6.") || !strings.HasSuffix(h.Kernel.Line, "BTF present") {
		t.Errorf("kernel line = %q", h.Kernel.Line)
	}
	probes := map[string]string{}
	for _, pr := range h.Kernel.Probes {
		probes[pr.Name] = pr.State
	}
	// What tetra probe and GetInfo say on this kernel (testdata/tetragon/info.json).
	for name, state := range map[string]string{"Kill a process": "available", "Refuse a system call": "missing", "Many hooks at once": "available"} {
		if probes[name] != state {
			t.Errorf("probe %q = %q, want %q (all: %v)", name, probes[name], state, probes)
		}
	}
	if h.Agent.Version != "Tetragon 1.8.0" || !slices.ContainsFunc(h.Agent.Rows, func(r struct{ Label, Value string }) bool {
		return r.Label == "Process cache" && strings.Contains(r.Value, " of 65,536, ")
	}) {
		t.Errorf("agent = %+v", h.Agent)
	}
	if s := p.instruments(); s.Tetragon == nil || s.Tetragon.Text != "1.8.0 connected" || s.Lost == nil {
		t.Errorf("status = %+v / %+v", s.Tetragon, s.Lost)
	}
}
