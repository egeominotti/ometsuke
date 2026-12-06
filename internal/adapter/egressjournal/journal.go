// Package egressjournal carries local recovery receipts into the audit log,
// including commands issued while the console and its SQLite store are down.
package egressjournal

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/egress"
	"golang.org/x/sys/unix"
)

type Journal struct {
	owner, ownerID, runtime string
	uid                     uint32
}

// New accepts the canonical data directory used to identify the kernel owner.
func New(owner string) *Journal {
	hash := sha256.Sum256([]byte(owner))
	return &Journal{owner: owner, ownerID: hex.EncodeToString(hash[:]), runtime: "/run/ometsuke-egress-recovery"}
}

// Begin returns the receipt identity even when both destinations fail, so the
// CLI can still attempt recovery and independently record the result.
func (j *Journal) Begin(key, generation string) (egress.RecoveryReceipt, error) {
	var id [32]byte
	rand.Read(id[:])
	r := egress.RecoveryReceipt{ID: hex.EncodeToString(id[:]), Owner: j.ownerID, Key: key, Generation: generation, At: time.Now().UTC(), Mode: "requested"}
	return r, j.save(r)
}

func (j *Journal) Finish(r egress.RecoveryReceipt, mode string) error {
	if r.Mode != "requested" || mode == "requested" {
		return errors.New("expected a local recovery request and its outcome")
	}
	r.Mode, r.At = mode, time.Now().UTC()
	return j.save(r)
}

func (j *Journal) dir(persistent, create bool) (*os.File, error) {
	if persistent {
		if !filepath.IsAbs(j.owner) || filepath.Clean(j.owner) != j.owner {
			return nil, errors.New("expected canonical owner directory")
		}
		return j.privateDir(j.owner, "egress-recovery", true, create)
	}
	return j.privateDir(filepath.Dir(j.runtime), filepath.Base(j.runtime), false, create)
}

func fileName(r egress.RecoveryReceipt) string {
	return r.Owner + "-" + r.ID + "-" + r.Phase() + ".json"
}

func (j *Journal) save(r egress.RecoveryReceipt) error {
	if r.Owner != j.ownerID {
		return errors.New("foreign recovery owner")
	}
	if err := r.Check(); err != nil {
		return err
	}
	b, err := json.Marshal(r)
	if err != nil {
		return err
	}
	var problems error
	for _, persistent := range []bool{true, false} {
		dir, err := j.dir(persistent, true)
		if err == nil {
			err = errors.Join(publish(dir, fileName(r), b), dir.Close())
		}
		if err == nil {
			if !persistent {
				slog.Warn("local recovery receipt stored in the current boot's journal", "owner", j.ownerID, "persistent_error", problems)
			}
			return nil
		}
		problems = errors.Join(problems, err)
	}
	return problems
}

type acceptReceipt func(context.Context, egress.RecoveryReceipt) error

func (j *Journal) acceptFile(ctx context.Context, dir *os.File, name string, accept acceptReceipt) error {
	dfd := int(dir.Fd())
	fd, err := unix.Openat(dfd, name, unix.O_RDONLY|unix.O_CLOEXEC|unix.O_NONBLOCK|unix.O_NOFOLLOW, 0)
	if err != nil {
		return err
	}
	f := os.NewFile(uintptr(fd), name)
	defer f.Close()
	if err := checkPrivate(fd, j.uid, unix.S_IFREG, 0600); err != nil {
		return err
	}
	const maxReceiptSize = 4096
	b, err := io.ReadAll(io.LimitReader(f, maxReceiptSize+1))
	if err != nil {
		return err
	}
	if len(b) > maxReceiptSize {
		return errors.New("oversized recovery receipt")
	}
	var r egress.RecoveryReceipt
	if err := json.Unmarshal(b, &r); err != nil {
		return err
	}
	if err := r.Check(); err != nil {
		return err
	}
	if r.Owner != j.ownerID || name != fileName(r) {
		return errors.New("local recovery receipt does not match its owner or filename")
	}
	if err := accept(ctx, r); err != nil {
		return err
	}
	// The callback committed both the audit and the deduplication marker.
	if err := unix.Unlinkat(dfd, name, 0); err != nil {
		return err
	}
	return dir.Sync()
}

func (j *Journal) drain(ctx context.Context, dir *os.File, accept acceptReceipt) error {
	var problems error
	for {
		entries, err := dir.ReadDir(64)
		for _, entry := range entries {
			if err := ctx.Err(); err != nil {
				return errors.Join(problems, err)
			}
			name := entry.Name()
			if strings.HasPrefix(name, j.ownerID+"-") && strings.HasSuffix(name, ".json") {
				if err := j.acceptFile(ctx, dir, name, accept); err != nil && !errors.Is(err, os.ErrNotExist) {
					problems = errors.Join(problems, fmt.Errorf("import recovery receipt: %w", err))
				}
			}
		}
		if errors.Is(err, io.EOF) {
			return problems
		}
		if err != nil {
			return errors.Join(problems, err)
		}
	}
}

// Import processes persistent and current-boot receipts independently.
func (j *Journal) Import(ctx context.Context, accept acceptReceipt) error {
	var problems error
	for _, persistent := range []bool{true, false} {
		dir, err := j.dir(persistent, false)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err == nil {
			err = errors.Join(j.drain(ctx, dir, accept), dir.Close())
		}
		problems = errors.Join(problems, err)
	}
	return problems
}

// Run imports offline receipts at startup and handles commands reaching a live daemon.
func (j *Journal) Run(ctx context.Context, accept acceptReceipt) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	var lastErr string
	var lastLog time.Time
	for ctx.Err() == nil {
		if err := j.Import(ctx, accept); err != nil && ctx.Err() == nil {
			msg := err.Error()
			if msg != lastErr || time.Since(lastLog) >= 5*time.Minute {
				slog.Error("importing local egress recovery receipts", "err", err)
				lastErr = msg
				lastLog = time.Now()
			}
		} else {
			lastErr = ""
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
