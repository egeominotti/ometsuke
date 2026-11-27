package e2e

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"sync"
	"testing"
	"time"
)

func backupLedger(t *testing.T, data, out string) error {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	output, err := exec.CommandContext(ctx, binary, "backup-ledger", "-data", data, "-out", out).CombinedOutput()
	if err != nil {
		t.Logf("backup-ledger: %s", output)
	}
	return err
}

func TestBinaryBackupLedgerIncludesWALAndRestoresOffline(t *testing.T) {
	localDecisionEnv(t)
	data := t.TempDir()
	p := start(t, data)
	want := p.entries(11, 5*time.Second)
	// This row exists only in committed WAL pages, so copying the main
	// database while the original process holds its data lock would lose it.
	marker := []byte(containerID)
	for _, tc := range []struct {
		file string
		has  bool
	}{{"ometsuke.db", false}, {"ometsuke.db-wal", true}} {
		buf, err := os.ReadFile(filepath.Join(data, tc.file))
		if err != nil || bytes.Contains(buf, marker) != tc.has {
			t.Fatalf("missing WAL-only fixture in %s (%v)", tc.file, err)
		}
	}
	const outsideSecret = "synthetic-credential-in-separate-file"
	if err := os.WriteFile(filepath.Join(data, "unrelated-credential"), []byte(outsideSecret), 0600); err != nil {
		t.Fatal(err)
	}
	other := t.TempDir()
	out := filepath.Join(other, "snapshot ?#%.db")
	if err := backupLedger(t, data, out); err != nil {
		t.Fatal(err)
	}
	st, err := os.Lstat(out)
	if err != nil || !st.Mode().IsRegular() || st.Mode().Perm() != 0600 {
		t.Fatalf("snapshot permissions: %v %v", st, err)
	}
	buf, err := os.ReadFile(out)
	if err != nil || bytes.Contains(buf, []byte(outsideSecret)) {
		t.Fatalf("snapshot contains an unrelated credential, or read failed: %v", err)
	}
	files, err := os.ReadDir(other)
	if err != nil || len(files) != 1 {
		t.Fatalf("unexpected backup files: %v %v", files, err)
	}
	// Reopen just the published file under a fresh data directory, without
	// replaying any source records or using a real agent or Docker socket.
	if err := os.Rename(out, filepath.Join(other, "ometsuke.db")); err != nil {
		t.Fatal(err)
	}
	empty := filepath.Join(t.TempDir(), "empty.jsonl")
	if err := os.WriteFile(empty, nil, 0600); err != nil {
		t.Fatal(err)
	}
	restored := startSettingsIn(t, other, nil, "-replay", empty)
	if got := restored.entries(11, 5*time.Second); !reflect.DeepEqual(got, want) {
		t.Fatalf("restored entries do not match source: got %d, want %d", len(got), len(want))
	}
	if got := p.entries(11, time.Second); !reflect.DeepEqual(got, want) {
		t.Fatal("original ledger changed")
	}
}

func TestBinaryBackupLedgerRefusesCollisionsAndPreservesSource(t *testing.T) {
	localDecisionEnv(t)
	data := t.TempDir()
	p := start(t, data)
	p.entries(11, 5*time.Second)
	if err := p.stop(5 * time.Second); err != nil {
		t.Fatal(err)
	}
	parent := t.TempDir()
	existing := filepath.Join(parent, "existing")
	sentinel := []byte("keep this content")
	if err := os.WriteFile(existing, sentinel, 0600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(parent, "link")
	dangling := filepath.Join(parent, "dangling")
	if err := os.Symlink(existing, link); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(parent, "missing"), dangling); err != nil {
		t.Fatal(err)
	}
	alias := filepath.Join(parent, "alias")
	if err := os.Symlink(data, alias); err != nil {
		t.Fatal(err)
	}
	for _, out := range []string{existing, link, dangling, filepath.Join(alias, "ometsuke.db"), filepath.Join(alias, "ometsuke.db-wal"), filepath.Join(alias, "ometsuke.db-shm"), filepath.Join(alias, "ometsuke.db-journal"), filepath.Join(alias, "providers.json"), filepath.Join(alias, "providers.json.pending"), filepath.Join(alias, "operator.url")} {
		if err := backupLedger(t, data, out); err == nil {
			t.Fatalf("published to protected location %s", out)
		}
	}
	buf, err := os.ReadFile(existing)
	if err != nil || !bytes.Equal(buf, sentinel) {
		t.Fatalf("existing destination changed: %v", err)
	}
	if _, err := os.Readlink(dangling); err != nil {
		t.Fatalf("replaced dangling link: %v", err)
	}
	if _, err := os.Stat(filepath.Join(parent, "missing")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("followed dangling link: %v", err)
	}
	sourceDB := filepath.Join(data, "ometsuke.db")
	sourceBefore, err := os.ReadFile(sourceDB)
	if err != nil {
		t.Fatal(err)
	}
	filesBefore, err := os.ReadDir(data)
	if err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(parent, "ometsuke.db")
	var wg sync.WaitGroup
	results := make(chan error, 2)
	for range 2 {
		wg.Go(func() { results <- backupLedger(t, data, out) })
	}
	wg.Wait()
	close(results)
	var successes int
	for err := range results {
		if err == nil {
			successes++
		}
	}
	if successes != 1 {
		t.Fatalf("concurrent publishes: %d succeeded", successes)
	}
	sourceAfter, err := os.ReadFile(sourceDB)
	if err != nil || !bytes.Equal(sourceBefore, sourceAfter) {
		t.Fatalf("backup modified original database: %v", err)
	}
	filesAfter, err := os.ReadDir(data)
	if err != nil || !reflect.DeepEqual(filesBefore, filesAfter) {
		t.Fatalf("backup changed offline source files: before=%v after=%v err=%v", filesBefore, filesAfter, err)
	}
}

func TestBinaryBackupLedgerDoesNotPublishInvalidData(t *testing.T) {
	for _, source := range []string{"missing", "corrupt"} {
		t.Run(source, func(t *testing.T) {
			data := t.TempDir()
			dir := t.TempDir()
			if err := os.WriteFile(filepath.Join(data, "ometsuke.lock"), nil, 0600); err != nil {
				t.Fatal(err)
			}
			sourcePath := filepath.Join(data, "ometsuke.db")
			if source == "corrupt" {
				if err := os.WriteFile(sourcePath, []byte("not sqlite"), 0400); err != nil {
					t.Fatal(err)
				}
			}
			if err := backupLedger(t, data, filepath.Join(dir, "out.db")); err == nil {
				t.Fatal("accepted invalid source")
			}
			files, err := os.ReadDir(dir)
			if err != nil || len(files) != 0 {
				t.Fatalf("failed backup published or left staging files: %v %v", files, err)
			}
			if source == "missing" {
				if _, err := os.Stat(sourcePath); !errors.Is(err, os.ErrNotExist) {
					t.Fatalf("missing source was created: %v", err)
				}
			} else {
				st, err := os.Stat(sourcePath)
				if err != nil || st.Mode().Perm() != 0400 {
					t.Fatalf("backup changed source permissions: %v %v", st, err)
				}
				buf, err := os.ReadFile(sourcePath)
				if err != nil || string(buf) != "not sqlite" {
					t.Fatalf("backup changed corrupt source: %v", err)
				}
			}
		})
	}
}

func TestBinaryBackupLedgerTimeoutAndUsage(t *testing.T) {
	localDecisionEnv(t)
	data, dir := t.TempDir(), t.TempDir()
	p := start(t, data)
	p.entries(11, 5*time.Second)
	for _, tc := range []struct {
		duration string
		code     int
	}{{"1ns", 1}, {"0s", 2}, {"-2s", 2}} {
		out := filepath.Join(dir, "snapshot.db")
		err := exec.CommandContext(t.Context(), binary, "backup-ledger", "-data", data, "-out", out, "-timeout", tc.duration).Run()
		if exitCode(err) != tc.code {
			t.Fatalf("timeout %s: exit %d, want %d", tc.duration, exitCode(err), tc.code)
		}
		files, err := os.ReadDir(dir)
		if err != nil || len(files) != 0 {
			t.Fatalf("failed backup left staging files: %v %v", files, err)
		}
	}
}

func TestBinaryBackupLedgerRecoversCrashedWALPrivately(t *testing.T) {
	localDecisionEnv(t)
	data := t.TempDir()
	p := start(t, data)
	p.entries(11, 5*time.Second)
	if err := p.cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	<-p.exited
	main := filepath.Join(data, "ometsuke.db")
	if err := os.Remove(main + "-shm"); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(main + "-wal")
	if err != nil || !bytes.Contains(before, []byte(containerID)) {
		t.Fatalf("missing committed WAL fixture: %v", err)
	}
	out := filepath.Join(t.TempDir(), "recovered.db")
	if err := backupLedger(t, data, out); err != nil {
		t.Fatal(err)
	}
	snapshot, err := os.ReadFile(out)
	if err != nil || !bytes.Contains(snapshot, []byte(containerID)) {
		t.Fatalf("missing WAL row in recovered database: %v", err)
	}
	if _, err := os.Stat(main + "-shm"); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("backup recreated SHM in crashed source directory: %v", err)
	}
	after, err := os.ReadFile(main + "-wal")
	if err != nil || !bytes.Equal(after, before) {
		t.Fatalf("backup modified crashed WAL: %v", err)
	}
}
