package e2e

import (
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestBinaryRefusesASecondInstance runs a second ometsuke on the data
// directory of a running one: it must exit with status 1 and say why.
func TestBinaryRefusesASecondInstance(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "data")
	first := start(t, dir)
	first.entries(11, 5*time.Second)

	second := spawn(t, "-listen", testListenAddr, "-data", dir, "-replay", fixture(t))
	select {
	case <-second.exited:
	case <-time.After(5 * time.Second):
		t.Fatal("the second ometsuke did not exit within 5 seconds")
	}
	if code := exitCode(second.err); code != 1 {
		t.Errorf("exit status = %d, want 1", code)
	}
	if !strings.Contains(second.stderr.String(), "another ometsuke is already using the data directory") {
		t.Errorf("stderr = %q, want the reason", second.stderr.String())
	}
	first.entries(11, time.Second)
}
