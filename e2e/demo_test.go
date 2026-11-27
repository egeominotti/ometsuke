package e2e

import (
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/shared/apitypes"
)

func TestDemoStartsFromOneCommandAndKeepsTheRealLedgerPrivate(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)
	t.Setenv("OMETSUKE_DATA", filepath.Join(tmp, "user-ledger"))
	t.Setenv("OMETSUKE_CONFIG", filepath.Join(tmp, "no-user-configuration"))
	addr := freeAddr(t)
	p := spawn(t, "demo", "-listen", addr)
	p.base = "http://" + addr
	p.waitReady()
	p.entries(11, 5*time.Second)
	checkDemoFirewall(t, p)
	if !strings.Contains(settingsBody(t, p, "/api/v1/settings", nil), "not configured") {
		t.Fatal("demo should run with local evidence only")
	}
	if err := p.stop(5 * time.Second); err != nil {
		t.Fatal(err)
	}
	left, err := os.ReadDir(tmp)
	if err != nil || len(left) != 0 {
		t.Fatalf("demo did not clean up its temporary ledger (%d files, %v)", len(left), err)
	}
}

func checkDemoFirewall(t *testing.T, p *proc) {
	t.Helper()
	const path = "/api/v1/egress"
	var inventory apitypes.EgressView
	p.getJSON(path, &inventory)
	if inventory.DataSource == nil || *inventory.DataSource != "demo" || !inventory.ReadOnly {
		t.Fatalf("demo inventory lost its source or read-only status: %+v", inventory)
	}
	if len(inventory.Targets) != 1 || inventory.Targets[0].Key != "systemd:checkout-demo.service" {
		t.Fatalf("expected the bundled Firewall workload in the demo picker, got %+v", inventory.Targets)
	}
	target := inventory.Targets[0]
	now := time.Now().UTC()
	query := url.Values{
		"target": {target.Key},
		"from":   {now.Add(-time.Hour).Format(time.RFC3339Nano)},
		"until":  {now.Format(time.RFC3339Nano)},
	}
	var v apitypes.EgressView
	p.getJSON(path+"?"+query.Encode(), &v)
	if v.Target == nil || v.Target.Generation != target.Generation || !v.ReadOnly || len(v.Actions) != 0 ||
		v.Coverage != "historical" || v.DataSource == nil || *v.DataSource != "demo" {
		t.Fatalf("selected demo workload must expose read-only example history: %+v", v)
	}
	if v.Preview.Insufficient || v.Preview.Allowed == 0 || v.Preview.Outside == 0 || len(v.Destinations) < 2 || len(v.Rules) == 0 {
		t.Fatalf("the default one-hour preview needs allowed and outside attempts: %+v", v)
	}
	counts := map[string]uint64{}
	for _, dest := range v.Destinations {
		for _, a := range dest.Attempts {
			if a.At.Before(now.Add(-time.Hour)) || !a.At.Before(now) || a.Revision == "" || a.Revision != v.PolicyRevision {
				t.Fatalf("attempt is outside the visible window or saved policy revision: %+v", a)
			}
			counts[a.Verdict] += a.Count
		}
	}
	if counts["allowed"] != v.Preview.Allowed || counts["outside"] != v.Preview.Outside {
		t.Fatalf("destination drill-down %v disagrees with the preview %+v", counts, v.Preview)
	}
	change := map[string]any{"action": "observe", "key": target.Key, "generation": target.Generation, "revision": v.Revision, "operation_id": "demo-read-only", "reason": "Inspect demo history"}
	if status, _ := putJSON(t, p, path, change, true); status != http.StatusServiceUnavailable {
		t.Fatalf("changing the demo workload returned HTTP %d", status)
	}
}
