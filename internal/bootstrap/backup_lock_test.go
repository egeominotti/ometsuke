//go:build linux || darwin

package bootstrap

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func TestBackupLockExcludesDaemonStartupDuringColdRead(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, lockName), nil, 0600); err != nil {
		t.Fatal(err)
	}
	cold, release, err := guardBackupSource(t.Context(), dir)
	if err != nil || !cold {
		t.Fatalf("guard stopped data directory: cold=%t err=%v", cold, err)
	}
	if unlock, err := lockDataDir(dir); err == nil {
		unlock()
		t.Fatal("daemon could start during cold backup")
	}
	if err := release(); err != nil {
		t.Fatal(err)
	}
	unlock, err := lockDataDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer unlock()
	ctx, cancel := context.WithTimeout(t.Context(), 25*time.Millisecond)
	defer cancel()
	if _, release, err := guardBackupSource(ctx, dir); !errors.Is(err, context.DeadlineExceeded) {
		if err == nil {
			release()
		}
		t.Fatalf("backup opened incomplete startup as cold: %v", err)
	}
}

func TestBackupHandoffHoldsWALUntilSQLiteOpens(t *testing.T) {
	dir := t.TempDir()
	r := start(t, dir)
	r.entries(t, 11)
	cold, release, err := guardBackupSource(t.Context(), dir)
	if err != nil || cold {
		t.Fatalf("expected live backup: cold=%t err=%v", cold, err)
	}
	defer release()
	r.cancel()
	select {
	case err := <-r.done:
		r.done <- err
		t.Fatal("daemon closed SQLite before the backup could open its read transaction")
	case <-time.After(100 * time.Millisecond):
	}
	if _, err := os.Stat(filepath.Join(dir, ledgerName+"-wal")); err != nil {
		t.Fatal(err)
	}
	release()
	if err := r.stop(t); err != nil {
		t.Fatal(err)
	}
}

func TestBackupHandoffRejectsUncoordinatedWriter(t *testing.T) {
	dir := t.TempDir()
	// A new version has run here before. An older daemon only locks the
	// historical file, even when a stale protocol marker is present.
	r := start(t, dir)
	r.entries(t, 11)
	if err := r.stop(t); err != nil {
		t.Fatal(err)
	}
	legacy, err := os.Open(filepath.Join(dir, lockName))
	if err != nil {
		t.Fatal(err)
	}
	defer legacy.Close()
	if err := flock(legacy, syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		t.Fatal(err)
	}
	for _, suffix := range []string{"-wal", "-shm"} {
		if err := os.WriteFile(filepath.Join(dir, ledgerName+suffix), nil, 0600); err != nil {
			t.Fatal(err)
		}
	}
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	if _, release, err := guardBackupSource(ctx, dir); err == nil {
		release()
		t.Fatal("opened a ledger while an uncoordinated writer owned it")
	}
}

func TestBackupHandoffSurvivesWriterCrashBeforeSQLiteOpens(t *testing.T) {
	dir := t.TempDir()
	lock := func(name string, mode int) *os.File {
		f, err := os.OpenFile(filepath.Join(dir, name), os.O_CREATE|os.O_RDONLY, 0600)
		if err != nil {
			t.Fatal(err)
		}
		if err := flock(f, mode|syscall.LOCK_NB); err != nil {
			t.Fatal(err)
		}
		return f
	}
	writer := lock(lockName, syscall.LOCK_SH)
	protocol := lock(ledgerProtocol, syscall.LOCK_EX)
	for _, suffix := range []string{"-wal", "-shm"} {
		if err := os.WriteFile(filepath.Join(dir, ledgerName+suffix), nil, 0600); err != nil {
			t.Fatal(err)
		}
	}
	cold, release, err := guardBackupSource(t.Context(), dir)
	if err != nil {
		t.Fatal(err)
	}
	defer release()
	if cold {
		t.Fatal("live writer classified as cold")
	}
	// A hard exit releases the writer's two flocks without running shutdown.
	writer.Close()
	protocol.Close()
	legacy, err := os.Open(filepath.Join(dir, lockName))
	if err != nil {
		t.Fatal(err)
	}
	defer legacy.Close()
	if err := flock(legacy, syscall.LOCK_EX|syscall.LOCK_NB); !errors.Is(err, syscall.EWOULDBLOCK) {
		t.Fatalf("legacy writer could race the backup after a crash: %v", err)
	}
}
