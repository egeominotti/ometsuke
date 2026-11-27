//go:build linux

package e2e

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// The bind mounts exist only in unshare's private mount namespace.
func TestBinaryBackupLedgerBindMountAliases(t *testing.T) {
	if os.Getenv("OMETSUKE_BACKUP_MOUNT_TEST") != "1" {
		t.Skip("requires private Linux mount namespace")
	}
	data, alias := t.TempDir(), t.TempDir()
	p := start(t, data)
	p.entries(11, 5*time.Second)
	if err := p.stop(5 * time.Second); err != nil {
		t.Fatal(err)
	}
	nested := filepath.Join(data, "policies", "deep")
	if err := os.MkdirAll(nested, 0700); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ src, name string }{{data, "ometsuke.db-wal"}, {data, "inside.db"}, {nested, "copied.db"}} {
		cmd := exec.CommandContext(t.Context(), "unshare", "--mount", "--propagation", "private", "sh", "-c",
			"mount --bind \"$1\" \"$2\" || exit 42; exec \"$3\" backup-ledger -data \"$4\" -out \"$2/$5\"", "test", tc.src, alias, binary, data, tc.name)
		msg, err := cmd.CombinedOutput()
		if exitCode(err) != 1 {
			t.Errorf("bind mount of %s: exit %d, want refusal: %s", tc.src, exitCode(err), msg)
		}
		if _, err := os.Stat(filepath.Join(tc.src, tc.name)); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("output appeared in source via %s: %v", alias, err)
			// Isolate the next case from an output produced by a broken binary.
			t.FailNow()
		}
	}
}
