//go:build linux

package e2e

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"net"
	"net/netip"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/shared/apitypes"
)

// Only the disposable client's cgroup can be selected. All sockets use loopback.
func TestLabWorkloadEgress(t *testing.T) {
	if os.Getenv("OMETSUKE_LAB_WORKLOAD_EGRESS") != "1" {
		t.Skip("requires a disposable Linux host with systemd, bpffs and Python")
	}
	localDecisionEnv(t)
	t.Setenv("OMETSUKE_BUDGET_USD", "0")
	dir, data := t.TempDir(), t.TempDir()
	unit := "ometsuke-egress-" + strings.ToLower(rand.Text()[:12]) + ".service"
	key := "systemd:" + unit
	script := filepath.Join(dir, "client.py")
	if err := os.WriteFile(script, []byte(egressLoopbackClient), 0o600); err != nil {
		t.Fatal(err)
	}
	guard := "ExecCondition=+" + binary + " egress-prepare -data " + data + " -target " + key
	labCommand(t, "systemd-run", "--quiet", "--collect", "--unit", unit, "--property", guard, "/usr/bin/python3", script, dir)
	t.Cleanup(func() {
		labCommand(t, "systemctl", "stop", unit)
		labCommand(t, binary, "egress-prepare", "-data", data, "-target", key)
	})
	allowed, outside := privateTCPEndpoint(t, "127.0.0.1"), privateTCPEndpoint(t, "127.0.0.1")
	startConsole := func() *proc { return startSettingsIn(t, data, nil, "-operator", "Lab operator") }
	p := startConsole()
	path := "/api/v1/egress?target=" + url.QueryEscape(key)
	var v apitypes.EgressView
	p.getJSON(path, &v)
	if v.DataSource == nil || *v.DataSource != apitypes.EgressDataSourceLive || v.Target == nil || !v.Target.Enforceable || v.Target.Generation == "" || v.Coverage != "inactive" {
		t.Fatalf("guarded service discovery: target=%+v coverage=%q", v.Target, v.Coverage)
	}
	generation := v.Target.Generation
	rules := []apitypes.EgressRule{{Address: allowed.Addr().String(), Port: allowed.Port()}}
	change := func(action string) {
		t.Helper()
		body := map[string]any{"action": action, "generation": generation, "key": key, "revision": v.Revision, "operation_id": rand.Text(), "reason": "Verify the disposable loopback workload."}
		if action == "save" {
			body["rules"] = rules
		}
		code, response := putJSON(t, p, "/api/v1/egress", body, true)
		if code != 200 {
			t.Fatalf("%s HTTP %d: %s", action, code, response)
		}
		v = apitypes.EgressView{}
		if err := json.Unmarshal([]byte(response), &v); err != nil {
			t.Fatal(err)
		}
	}
	change("save")
	change("observe")
	if v.Status.Mode != "observe" || v.Coverage != "complete" {
		t.Fatalf("observation: %+v", v.Status)
	}
	request := func(destination netip.AddrPort, errno int) {
		t.Helper()
		path := filepath.Join(dir, "request")
		if err := os.WriteFile(path+".new", fmt.Appendf(nil, "%s %d", destination.Addr(), destination.Port()), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Rename(path+".new", path); err != nil {
			t.Fatal(err)
		}
		reply := filepath.Join(dir, "result")
		labWait(t, "the service's connect result", 5*time.Second, func() bool {
			buf, err := os.ReadFile(reply)
			if os.IsNotExist(err) {
				return false
			}
			if err != nil || string(buf) != strconv.Itoa(errno) {
				t.Fatalf("workload connect to %v: got %q (%v), want errno %d", destination, buf, err, errno)
			}
			if err := os.Remove(reply); err != nil {
				t.Fatal(err)
			}
			return true
		})
	}
	request(allowed, 0)
	request(outside, 0)
	labWait(t, "both observed destinations and the scoped deviation alert", 12*time.Second, func() bool {
		p.getJSON(path, &v)
		var feed apitypes.AlertOverview
		p.getJSON("/api/v1/alerts", &feed)
		for _, row := range feed.Alerts {
			if e := row.Egress; e != nil && e.Key == key && e.Generation == generation && e.Port == outside.Port() && e.Revision == v.PolicyRevision {
				return v.Preview.Allowed >= 1 && v.Preview.Outside >= 1
			}
		}
		return false
	})
	if err := p.stop(5 * time.Second); err != nil {
		t.Fatal(err)
	}
	if err := exec.Command(binary, "egress-restore", "-data", data, "-target", key, "-generation", "another-generation").Run(); err == nil {
		t.Fatal("offline recovery accepted a different generation")
	}
	// The emergency command uses verified pins even if the data volume is
	// temporarily unavailable. The daemon can import its audit receipt later.
	moved := filepath.Join(t.TempDir(), "offline-data")
	if err := os.Rename(data, moved); err != nil {
		t.Fatal(err)
	}
	labCommand(t, binary, "egress-restore", "-data", data, "-target", key, "-generation", generation)
	if err := os.Rename(moved, data); err != nil {
		t.Fatal(err)
	}
	request(outside, 0)
	p = startConsole()
	labWait(t, "the verified offline recovery receipt in the audit", 12*time.Second, func() bool {
		var audit apitypes.Audit
		p.getJSON("/api/v1/audit", &audit)
		return slices.ContainsFunc(audit.Rows, func(row apitypes.AuditRow) bool {
			return row.Target == key && strings.Contains(row.What, "local restore observe generation="+generation)
		})
	})
	p.getJSON(path, &v)
	if v.Status.Mode != "observe" || v.Coverage != "complete" || v.Status.Revision != v.PolicyRevision {
		t.Fatalf("restarted owner did not verify the original revision and hooks: %+v", v.Status)
	}
	if os.Getenv("OMETSUKE_LAB_ALLOW_EGRESS_ENFORCE") == "private-loopback-workload" {
		temporary := privateTCPEndpoint(t, "::1")
		expires := time.Now().UTC().Add(20 * time.Second)
		rules = append(rules, apitypes.EgressRule{Address: temporary.Addr().String(), Port: temporary.Port(), ExpiresAt: &expires})
		change("save")
		change("observe")
		started := time.Now()
		change("trial")
		if v.Status.Mode != "trial" || v.Status.Deadline == nil || v.Status.Deadline.Before(started.Add(59*time.Second)) || v.Status.Deadline.After(time.Now().Add(61*time.Second)) {
			t.Fatalf("expected a 60-second trial, got %+v", v.Status)
		}
		deadline := *v.Status.Deadline
		request(allowed, 0)
		request(temporary, 0)
		request(outside, int(syscall.EPERM))
		labWait(t, "a recorded kernel refusal for the reviewed tuple", 8*time.Second, func() bool {
			p.getJSON(path, &v)
			for _, d := range v.Destinations {
				if d.Port == outside.Port() && d.Address == outside.Addr().String() {
					return slices.ContainsFunc(d.Attempts, func(a apitypes.EgressAttempt) bool {
						return a.Verdict == "denied" && a.Revision == v.PolicyRevision && a.Count > 0
					})
				}
			}
			return false
		})
		// The same destination remains reachable from this sibling process.
		conn, err := net.DialTimeout("tcp4", outside.String(), 2*time.Second)
		if err != nil {
			t.Fatal(err)
		}
		conn.Close()
		t.Log("Trial allowed the approved ports, refused the outside port with EPERM and recorded the denial. A sibling process reached that same port.")
		if err := p.stop(5 * time.Second); err != nil {
			t.Fatal(err)
		}
		time.Sleep(max(0, time.Until(expires)) + 250*time.Millisecond)
		request(temporary, int(syscall.EPERM))
		request(outside, int(syscall.EPERM))
		request(allowed, 0)
		t.Log("With Ometsuke stopped, the IPv6 exception expired and the permanent IPv4 entry remained reachable.")
		time.Sleep(max(0, time.Until(deadline)) + 250*time.Millisecond)
		request(outside, 0)
		t.Log("The outside port became reachable after the trial deadline while Ometsuke was still stopped.")
		p = startConsole()
		p.getJSON(path, &v)
		change("trial")
		if v.Status.Deadline == nil {
			t.Fatal("missing deadline before confirmation")
		}
		confirmedDeadline := *v.Status.Deadline
		change("confirm")
		if v.Status.Mode != "enforced" || v.Status.Revision != v.PolicyRevision {
			t.Fatalf("failed to confirm the exact reviewed policy: %+v", v.Status)
		}
		if err := p.stop(5 * time.Second); err != nil {
			t.Fatal(err)
		}
		time.Sleep(max(0, time.Until(confirmedDeadline)) + 250*time.Millisecond)
		request(allowed, 0)
		request(outside, int(syscall.EPERM))
		request(temporary, int(syscall.EPERM))
		t.Log("The confirmed policy remained in force after its original trial deadline with Ometsuke stopped.")
		p = startConsole()
		v = apitypes.EgressView{}
		p.getJSON(path, &v)
		approvedRevision := v.Status.Revision
		rules = []apitypes.EgressRule{{Address: outside.Addr().String(), Port: outside.Port()}}
		change("save")
		replacementRevision := v.PolicyRevision
		if replacementRevision == approvedRevision || v.Status.Mode != "enforced" || v.Status.Revision != approvedRevision {
			t.Fatalf("saving the replacement changed the approved policy: %+v", v.Status)
		}
		change("trial")
		if v.Status.Mode != "trial" || v.Status.Deadline == nil || v.Status.Revision != replacementRevision {
			t.Fatalf("replacement trial: %+v", v.Status)
		}
		replacementDeadline := *v.Status.Deadline
		if err := p.stop(5 * time.Second); err != nil {
			t.Fatal(err)
		}
		request(outside, 0)
		request(allowed, int(syscall.EPERM))
		time.Sleep(max(0, time.Until(replacementDeadline)) + 250*time.Millisecond)
		request(allowed, 0)
		request(outside, int(syscall.EPERM))
		request(temporary, int(syscall.EPERM))
		p = startConsole()
		v = apitypes.EgressView{}
		p.getJSON(path, &v)
		if v.Target.Generation != generation || v.Status.Mode != "enforced" || v.Status.Revision != approvedRevision ||
			v.Status.Deadline != nil || v.Coverage != "complete" || v.PolicyRevision != replacementRevision {
			t.Fatalf("replacement expiry: target=%+v status=%+v draft=%q", v.Target, v.Status, v.PolicyRevision)
		}
		late := map[string]any{"action": "confirm", "generation": generation, "key": key, "revision": v.Revision, "operation_id": rand.Text(), "reason": "Verify an expired trial requires a new review."}
		if code, response := putJSON(t, p, "/api/v1/egress", late, true); code != 409 {
			t.Fatalf("late confirmation HTTP %d: %s", code, response)
		}
		t.Log("While Ometsuke was stopped, the replacement allowed only its newly selected port, then expiry restored the previous allowlist. After restart the API verified the confirmed revision, retained the replacement draft and rejected late confirmation.")
		if err := p.stop(5 * time.Second); err != nil {
			t.Fatal(err)
		}
		labCommand(t, binary, "egress-restore", "-data", data, "-target", key, "-generation", generation)
		request(outside, 0)
		request(temporary, 0)
		p = startConsole()
	}
	savedRevision := v.PolicyRevision
	labCommand(t, "systemctl", "restart", unit)
	p.getJSON(path, &v)
	if v.Target.Generation == generation || v.Status.Mode != "inactive" || len(v.Rules) != len(rules) || v.PolicyRevision != savedRevision {
		t.Fatalf("replacement did not retain only the draft: target=%+v status=%+v rules=%+v", v.Target, v.Status, v.Rules)
	}
}

func privateTCPEndpoint(t *testing.T, address string) netip.AddrPort {
	t.Helper()
	s, err := net.Listen("tcp", net.JoinHostPort(address, "0"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	go func() {
		for {
			c, err := s.Accept()
			if err != nil {
				return
			}
			c.Close()
		}
	}()
	return s.Addr().(*net.TCPAddr).AddrPort()
}

const egressLoopbackClient = `
import os, pathlib, socket, sys, time
os.chdir(sys.argv[1])
request = pathlib.Path("request")
while True:
    if not request.exists():
        time.sleep(0.02)
        continue
    address, port = request.read_text().split()
    request.unlink()
    family = socket.AF_INET6 if address == "::1" else socket.AF_INET
    with socket.socket(family) as conn:
        conn.settimeout(2)
        result = conn.connect_ex((address, int(port)))
    pathlib.Path("result.tmp").write_text(str(result))
    os.replace("result.tmp", "result")
`
