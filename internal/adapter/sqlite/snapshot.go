package sqlite

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// HotSnapshot produces an online, integrity-verified SQLite snapshot of the live
// ledger and streams its bytes into w, returning the hex SHA-256 digest and size.
// Used by active-passive HA standby nodes pulling GET /api/v1/admin/ledger-snapshot.
func (s *Store) HotSnapshot(ctx context.Context, w io.Writer) (string, int64, error) {
	if s.path == "" {
		return "", 0, errors.New("ledger path unknown")
	}
	tmpDir, err := os.MkdirTemp("", "ometsuke-hot-snap-*")
	if err != nil {
		return "", 0, fmt.Errorf("create temp snapshot dir: %w", err)
	}
	defer os.RemoveAll(tmpDir)
	_ = os.Chmod(tmpDir, 0o700)

	snapPath := filepath.Join(tmpDir, "ledger-snapshot.db")
	if err := Backup(ctx, s.path, snapPath, false, nil); err != nil {
		return "", 0, err
	}
	f, err := os.Open(snapPath)
	if err != nil {
		return "", 0, err
	}
	defer f.Close()

	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(w, h), f)
	if err != nil {
		return "", n, err
	}
	return hex.EncodeToString(h.Sum(nil)), n, nil
}
