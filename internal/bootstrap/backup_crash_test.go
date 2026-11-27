//go:build linux || darwin

package bootstrap

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/sqlite"
)

// Kill a real writer after the backup holds both flocks, immediately before
// SQLite opens the live read connection. Keep the crashed SHM for comparison.
func TestBackupPreservesWALIndexAcrossHandoffCrash(t *testing.T) {
	const child = "OMETSUKE_TEST_BACKUP_CRASH_DATA"
	if data := os.Getenv(child); data != "" {
		r := start(t, data)
		r.entries(t, 11)
		fmt.Println("ledger ready")
		time.Sleep(30 * time.Second)
		return
	}
	data := t.TempDir()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(t.Context(), exe, "-test.run=^TestBackupPreservesWALIndexAcrossHandoffCrash$")
	cmd.Env = append(os.Environ(), child+"="+data)
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer cmd.Process.Kill()
	s := bufio.NewScanner(out)
	if !s.Scan() || s.Text() != "ledger ready" {
		t.Fatalf("writer startup: %s, %v", s.Text(), s.Err())
	}
	cold, release, err := guardBackupSource(t.Context(), data)
	if err != nil {
		t.Fatal(err)
	}
	defer release()
	if cold {
		t.Fatal("live writer classified as cold")
	}
	if err := cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	if err := cmd.Wait(); err == nil {
		t.Fatal("writer did not crash")
	}
	source := filepath.Join(data, ledgerName)
	type state struct {
		data  []byte
		mtime time.Time
	}
	sourceState := func(path string) state {
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		st, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		return state{b, st.ModTime()}
	}
	wal, shm := sourceState(source+"-wal"), sourceState(source+"-shm")
	snapshot := filepath.Join(t.TempDir(), "snapshot.db")
	err = sqlite.Backup(t.Context(), source, snapshot, cold, nil)
	for suffix, before := range map[string]state{"-wal": wal, "-shm": shm} {
		after := sourceState(source + suffix)
		if !bytes.Equal(before.data, after.data) || !before.mtime.Equal(after.mtime) {
			t.Errorf("live read after crash modified source %s (mtime %v -> %v)", suffix, before.mtime, after.mtime)
		}
	}
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(snapshot)
	if err != nil || !bytes.Contains(b, []byte(containerID)) {
		t.Fatalf("missing committed WAL row: %v", err)
	}
}
