//go:build linux

package e2e

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// The lab suite uses only a locally installed image, an isolated network
// namespace and a benign executable. It never requests enforcement.
func TestLabLive(t *testing.T) {
	socket, metrics, docker := os.Getenv("OMETSUKE_LAB_TETRAGON"), os.Getenv("OMETSUKE_LAB_TETRAGON_METRICS"), os.Getenv("OMETSUKE_LAB_DOCKER")
	if socket == "" || metrics == "" || docker == "" {
		t.Skip("set the three OMETSUKE_LAB_ socket and metrics variables on the test guest")
	}
	for _, key := range []string{"TYPESAFE_API_KEY", "LIQUID_API_KEY", "ANTHROPIC_API_KEY"} {
		t.Setenv(key, "")
	}
	t.Setenv("OMETSUKE_JUDGE", "")
	if os.Getenv("OMETSUKE_LAB_RESTART") != "" && len(labPolicies(t)) != 0 {
		t.Fatal("the restart scenario needs an agent with no existing policies")
	}
	if slices.ContainsFunc(labPolicies(t), func(r labPolicy) bool { return r.Name == markerName }) {
		t.Fatal("fixture policy name already exists")
	}
	const dir = "/tmp/ometsuke-lab"
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Remove(dir); err != nil {
			t.Error(err)
		}
	})
	marker := filepath.Join(dir, "marker")
	f, err := os.OpenFile(marker, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Remove(marker); err != nil {
			t.Error(err)
		}
	})
	if err = f.Close(); err != nil {
		t.Fatal(err)
	}
	addr := freeAddr(t)
	p := spawn(t, "-listen", addr, "-data", t.TempDir(), "-tetragon", socket, "-tetragon-metrics", metrics, "-docker", docker)
	p.base = "http://" + addr
	p.waitReady()
	p.waitAgent("connected")
	h := p.health()
	if len(h.Stages) != 5 || !strings.HasPrefix(h.Kernel.Line, "Linux 6.12") || !strings.Contains(h.Agent.Version, "1.8.0") {
		t.Fatal("unexpected lab kernel, version or number of health stages")
	}
	t.Logf("%s; %s; %d health stages", h.Agent.Version, h.Kernel.Line, len(h.Stages))
	name := "ometsuke-lab-web-" + strings.ToLower(rand.Text()[:10])
	id := strings.TrimSpace(string(labCommand(t, "docker", "--host", docker, "run", "--pull=never", "--network", "none", "-d", "--name", name, "debian:trixie-slim", "sleep", "180")))
	if len(id) != 64 || strings.Trim(id, "0123456789abcdef") != "" {
		t.Fatal("Docker returned no container ID")
	}
	t.Cleanup(func() { labCommand(t, "docker", "--host", docker, "rm", "-f", id) })
	const executable = "/tmp/ometsuke-lab-observer"
	labCommand(t, "docker", "--host", docker, "exec", id, "cp", "/usr/bin/true", executable)
	labCommand(t, "docker", "--host", docker, "exec", id, executable)
	labWait(t, "the container's recorded exec", 10*time.Second, func() bool {
		var page struct{ Entries []labEntry }
		p.getJSON("/api/v1/entries?kind=exec&limit=500", &page)
		for _, e := range page.Entries {
			if e.Process.Binary != executable {
				continue
			}
			var v labDetail
			p.getJSON("/api/v1/entries/"+e.ID, &v)
			if v.Container.Name == name {
				return true
			}
		}
		return false
	})
	var caseID string
	labWait(t, "a waiting case for the test container", 12*time.Second, func() bool {
		var page struct{ Waiting []struct{ ID string } }
		p.getJSON("/api/v1/decisions", &page)
		for _, r := range page.Waiting {
			var c struct{ Container, Status string }
			p.getJSON("/api/v1/decisions/"+r.ID, &c)
			if c.Container == name && c.Status == "waiting" {
				caseID = r.ID
				return true
			}
		}
		return false
	})
	p.policyPost("/load", map[string]string{"text": policyFixture(t, markerName), "reason": "Observe the private lab marker."}, 200)
	t.Cleanup(func() { labCommand(t, "tetra", "tracingpolicy", "delete", markerName) })
	observe := func() bool {
		return slices.ContainsFunc(labPolicies(t), func(r labPolicy) bool {
			return r.Name == markerName && r.Mode == "TP_MODE_MONITOR" && r.State == "TP_STATE_ENABLED"
		})
	}
	labWait(t, "fixture loaded in monitor", 5*time.Second, observe)
	labCommand(t, "cat", marker)
	labWait(t, "one monitored match", 5*time.Second, func() bool {
		var v struct {
			Rows []struct{ Name, Standing, Did string }
		}
		p.getJSON(policyBase, &v)
		return slices.ContainsFunc(v.Rows, func(r struct{ Name, Standing, Did string }) bool {
			return r.Name == markerName && r.Standing == "watching" && r.Did == "Would have killed 1"
		})
	})
	if output := os.Getenv("OMETSUKE_LAB_SCREENSHOTS"); output != "" {
		root, err := repoRoot()
		if err != nil {
			t.Fatal(err)
		}
		labCommand(t, "node", filepath.Join(root, "web/scripts/lab-screenshots.ts"), p.base, caseID, output)
	}
	if os.Getenv("OMETSUKE_LAB_RESTART") != "tetragon" {
		return
	}
	if len(labPolicies(t)) != 1 {
		t.Fatal("unexpected policies before restart")
	}
	cmd := exec.CommandContext(t.Context(), "systemctl", "restart", "tetragon")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	labWait(t, "visible reconnecting state", 20*time.Second, func() bool { return p.agent().State == "reconnecting" })
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(30 * time.Second):
		t.Fatal("Tetragon did not restart within 30 seconds")
	}
	labWait(t, "reconnected and reconciled in monitor", 30*time.Second, func() bool {
		if p.agent().State != "connected" || !observe() {
			return false
		}
		var audit struct{ Rows []wireAuditRow }
		p.getJSON("/api/v1/audit", &audit)
		return slices.ContainsFunc(audit.Rows, func(r wireAuditRow) bool { return strings.Contains(r.What, "again after Tetragon restarted") })
	})
}

type labPolicy struct{ Name, Mode, State string }

func labPolicies(t *testing.T) []labPolicy {
	t.Helper()
	var list struct{ Policies []labPolicy }
	if err := json.Unmarshal(labCommand(t, "tetra", "tracingpolicy", "list", "-o", "json"), &list); err != nil {
		t.Fatal(err)
	}
	return list.Policies
}
func labCommand(t *testing.T, program string, args ...string) []byte {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, program, args...)
	output, err := cmd.Output()
	if err != nil {
		t.Fatalf("lab command %s %s: %v", program, args[0], err)
	}
	return output
}
func labWait(t *testing.T, what string, within time.Duration, ready func() bool) {
	t.Helper()
	end := time.Now().Add(within)
	for !ready() {
		if time.Now().After(end) {
			t.Fatalf("did not observe %s in %s", what, within)
		}
		time.Sleep(70 * time.Millisecond)
	}
}
