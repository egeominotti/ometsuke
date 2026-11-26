//go:build linux

package e2e

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/shared/apitypes"
)

// A private executable contacts a loopback HTTP server. All policies belong
// to this run, use exact binary selectors, and load in monitor mode.
func TestLabThreatToProtection(t *testing.T) {
	socket := os.Getenv("OMETSUKE_LAB_TETRAGON")
	if socket == "" || os.Getenv("OMETSUKE_LAB_TEST_PROTECTION") != "1" {
		t.Skip("requires an opted-in Linux host with Tetragon and python3")
	}
	executableDir, err := os.MkdirTemp("/var/tmp", "ometsuke-response-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.RemoveAll(executableDir); err != nil {
			t.Error(err)
		}
	})
	target := filepath.Join(executableDir, "client")
	labCommand(t, "cp", "/usr/bin/python3", target)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) }))
	t.Cleanup(server.Close)
	connect := func(binary string) {
		t.Helper()
		labCommand(t, binary, "-c", "import sys,urllib.request; assert urllib.request.build_opener(urllib.request.ProxyHandler({})).open(sys.argv[1],timeout=3).status==204", server.URL)
	}
	localDecisionEnv(t)
	t.Setenv("OMETSUKE_CONFIG", "")
	t.Setenv("OMETSUKE_BUDGET_USD", "0")
	addr := freeAddr(t)
	filter := fmt.Sprintf("(process_exec != null && process_exec.process.binary == %q) || (process_kprobe != null && process_kprobe.process.binary == %q)", target, target)
	p := spawn(t, "-listen", addr, "-data", t.TempDir(), "-tetragon", socket, "-tetragon-filter", filter, "-docker", "off", "-operator", "Lab operator")
	p.base = "http://" + addr
	p.waitReady()
	p.waitAgent("connected")
	watchName := "lab-connect-" + strings.ToLower(rand.Text()[:12])
	watch := strings.NewReplacer("ometsuke-lab-watch", watchName, "operator: Prefix, values: [/tmp/ometsuke-lab/]", fmt.Sprintf("operator: In, values: [%q]", target)).Replace(policyFixture(t, "ometsuke-lab-watch"))
	ownLabPolicy(t, watchName)
	p.policyPost("/load", map[string]string{"text": watch, "reason": "Observe only the private loopback client."}, 200)
	connect(target)
	var draft *apitypes.SignalResponsePolicy
	labWait(t, "the selected executable's two linked ledger observations", 15*time.Second, func() bool {
		var view apitypes.ThreatSignals
		p.getJSON("/api/v1/threat-signals", &view)
		for _, s := range view.Signals {
			if s.Target != target || s.ResponsePolicy == nil {
				continue
			}
			if len(s.Evidence) != 2 {
				t.Fatal("expected separate exec and TCP hook evidence")
			}
			for _, e := range s.Evidence {
				var stored apitypes.EntryDetail
				p.getJSON("/api/v1/entries/"+e.EntryID, &stored)
				if stored.Entry.ID != e.EntryID {
					t.Fatal("the signal must link to its exact ledger entry")
				}
			}
			draft = s.ResponsePolicy
			return true
		}
		return false
	})
	ownLabPolicy(t, draft.Name)
	p.policyPost("/load", map[string]string{"text": draft.Text, "reason": "Measure socket overrides for the exact test executable."}, 200)
	var v apitypes.ProtectionView
	const profilePath = "/api/v1/protection"
	p.getJSON(profilePath, &v)
	index := slices.IndexFunc(v.Candidates, func(c apitypes.ProtectionCandidate) bool { return c.Name == draft.Name })
	if v.State != "manual" || index < 0 {
		t.Fatal("expected a fully attached monitor policy eligible for review")
	}
	change := map[string]any{"revision": v.Revision, "mode": "automatic", "policy_name": draft.Name, "confirm_name": draft.Name, "binding": v.Candidates[index].Binding, "reason": "Review new matches on the disposable executable."}
	if code, _ := putJSON(t, p, profilePath, change, true); code != 200 {
		t.Fatalf("arm profile HTTP %d", code)
	}
	connect("/usr/bin/python3")
	connect("/usr/bin/python3")
	if monitorOverrides(t, draft.Name) != 0 {
		t.Fatal("out-of-scope binaries matched the response")
	}
	connect(target)
	labWait(t, "a fresh, persisted response review", 12*time.Second, func() bool {
		p.getJSON(profilePath, &v)
		return v.State == "review"
	})
	if monitorOverrides(t, draft.Name) < 1 {
		t.Fatal("missing withheld override from the matching executable")
	}
	if !slices.ContainsFunc(labPolicies(t), func(row labPolicy) bool {
		return row.Name == draft.Name && row.Mode == "TP_MODE_MONITOR" && row.State == "TP_STATE_ENABLED"
	}) {
		t.Fatal("review did not preserve the verified kernel mode")
	}
	connect(target)
	change["revision"], change["mode"], change["reason"] = v.Revision, "manual", "Close the private test profile."
	if code, _ := putJSON(t, p, profilePath, change, true); code != 200 {
		t.Fatalf("disarm profile HTTP %d", code)
	}
	p.getJSON(profilePath, &v)
	if v.State != "manual" {
		t.Fatal("disarm did not return to manual mode")
	}
	if os.Getenv("OMETSUKE_LAB_ALLOW_ENFORCE") == "private-loopback-client" {
		seal := map[string]string{"confirm": draft.Name, "reason": "Verify this disposable client alone is denied on loopback."}
		p.policyPost("/"+draft.Name+"/enforce", seal, 204)
		u, err := url.Parse(server.URL)
		if err != nil {
			t.Fatal(err)
		}
		labCommand(t, target, "-c", "import errno,socket,sys; s=socket.socket(); assert s.connect_ex(('127.0.0.1',int(sys.argv[1])))==errno.EPERM", u.Port())
		connect("/usr/bin/python3")
		seal["reason"] = "Restore the private test client to watch mode."
		p.policyPost("/"+draft.Name+"/watch", seal, 204)
		connect(target)
		t.Log("Verified EPERM for the selected client, HTTP 204 for the outside control, and HTTP 204 after returning the policy to watch.")
	}
}

func monitorOverrides(t *testing.T, name string) uint64 {
	t.Helper()
	var list struct {
		Policies []struct {
			Name  string
			Hooks []struct{ State string } `json:"hook_statuses"`
			Stats struct {
				Actions struct {
					Held json.Number `json:"monitor_override"`
				} `json:"action_counters"`
			}
		}
	}
	if err := json.Unmarshal(labCommand(t, "tetra", "tracingpolicy", "list", "-o", "json"), &list); err != nil {
		t.Fatal(err)
	}
	for _, p := range list.Policies {
		if p.Name != name {
			continue
		}
		if len(p.Hooks) != 1 || p.Hooks[0].State != "STATUS_LOADED" {
			t.Fatal("the scoped response hook is not attached")
		}
		if p.Stats.Actions.Held == "" {
			return 0
		}
		n, err := strconv.ParseUint(p.Stats.Actions.Held.String(), 10, 64)
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	t.Fatal("owned response policy missing from the live agent")
	return 0
}

func ownLabPolicy(t *testing.T, name string) {
	t.Helper()
	exists := func() bool {
		return slices.ContainsFunc(labPolicies(t), func(p labPolicy) bool { return p.Name == name })
	}
	if exists() {
		t.Fatal("the temporary policy name already exists")
	}
	t.Cleanup(func() {
		if exists() {
			labCommand(t, "tetra", "tracingpolicy", "delete", name)
		}
	})
}
