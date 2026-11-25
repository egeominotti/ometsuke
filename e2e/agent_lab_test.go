//go:build linux

package e2e

import (
	"crypto/rand"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// TestLabTetragonRestart runs the binary on the lab VM's real Tetragon and
// restarts Tetragon under it: the console says it is reconnecting, picks
// the stream up again, stores what Tetragon sees after the restart, and
// keeps each entry from before it once. Restarting the agent is a change to
// the host, so it runs only when OMETSUKE_LAB_RESTART names the unit,
// besides OMETSUKE_LAB_TETRAGON, and needs an account that may restart it.
func TestLabTetragonRestart(t *testing.T) {
	socket, unit := os.Getenv("OMETSUKE_LAB_TETRAGON"), os.Getenv("OMETSUKE_LAB_RESTART")
	if socket == "" || unit == "" {
		t.Skip("set OMETSUKE_LAB_TETRAGON and OMETSUKE_LAB_RESTART=tetragon to restart the lab's Tetragon")
	}
	addr := freeAddr(t)
	p := spawn(t, "-listen", addr, "-data", filepath.Join(t.TempDir(), "data"), "-tetragon", socket)
	p.base = "http://" + addr
	p.waitReady()
	p.waitAgent("connected")
	before := p.agent()

	first, stop := marker(t)
	p.sees(first)
	stop()
	time.Sleep(time.Second)
	k := p.matching(first)
	restart := exec.Command("systemctl", "restart", unit)
	if out, err := restart.CombinedOutput(); err != nil {
		t.Fatalf("systemctl restart %s: %v\n%s", unit, err, out)
	}
	t.Logf("restarted %s at %s", unit, time.Now().UTC().Format(time.RFC3339Nano))

	// Tetragon takes seconds to start again; the supervisor pauses 1 s,
	// then 2, 4, 8 between dials.
	var states []string
	var problems []string
	deadline := time.Now().Add(60 * time.Second)
	for {
		a := p.agent()
		if len(states) == 0 || states[len(states)-1] != a.State {
			states = append(states, a.State)
		}
		if a.Problem != nil && (len(problems) == 0 || problems[len(problems)-1] != *a.Problem) {
			problems = append(problems, *a.Problem)
		}
		if a.State == "connected" && a.Since != nil && *a.Since != *before.Since {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("not connected again within 60 s: states %v, problems %q", states, problems)
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Logf("states after the restart: %v", states)
	t.Logf("problems while reconnecting: %q", problems)
	if !strings.Contains(strings.Join(states, " "), "reconnecting") {
		t.Errorf("the console never said it was reconnecting: %v", states)
	}

	second, _ := marker(t)
	p.sees(second)
	if n := p.matching(first); n != k {
		t.Errorf("the %d entries from before the restart are now %d, want each once", k, n)
	}
}

// marker runs /usr/bin/true with a marker argument every 500 ms until stop
// is called or the test ends, and returns the marker.
func marker(t *testing.T) (string, func()) {
	t.Helper()
	m := "ometsuke-lab-" + strings.ToLower(rand.Text()[:12])
	stop := make(chan struct{})
	end := sync.OnceFunc(func() { close(stop) })
	t.Cleanup(end)
	go func() {
		for {
			_ = exec.Command("/usr/bin/true", m).Run()
			select {
			case <-stop:
				return
			case <-time.After(500 * time.Millisecond):
			}
		}
	}()
	return m, end
}

// sees waits up to 10 s for an exec entry whose arguments hold m.
func (p *proc) sees(m string) {
	p.t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for p.matching(m) == 0 {
		if time.Now().After(deadline) {
			p.t.Fatalf("no exec entry with %s within 10 s", m)
		}
		time.Sleep(100 * time.Millisecond)
	}
}

// matching counts the newest 500 exec entries whose arguments hold m.
func (p *proc) matching(m string) int {
	p.t.Helper()
	var page struct {
		Entries []struct {
			Process struct{ Args string } `json:"process"`
		}
	}
	resp, err := client.Get(p.base + "/api/v1/entries?kind=exec&limit=500")
	if err != nil {
		p.t.Fatal(err)
	}
	defer resp.Body.Close()
	if err := json.NewDecoder(resp.Body).Decode(&page); err != nil {
		p.t.Fatal(err)
	}
	n := 0
	for _, e := range page.Entries {
		if strings.Contains(e.Process.Args, m) {
			n++
		}
	}
	return n
}
