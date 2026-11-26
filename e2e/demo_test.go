package e2e

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestDemoStartsFromOneCommandAndKeepsTheRealLedgerPrivate(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)
	t.Setenv("OMETSUKE_CONFIG", filepath.Join(tmp, "no-user-configuration"))
	addr := freeAddr(t)
	p := spawn(t, "demo", "-listen", addr)
	p.base = "http://" + addr
	p.waitReady()
	p.entries(11, 5*time.Second)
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
