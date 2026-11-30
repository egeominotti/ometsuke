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

// CreateHotSnapshotFile produces an online, integrity-verified SQLite snapshot
// staged inside the ledger's own directory (never $TMPDIR). Callers must invoke
// cleanup after reading or streaming the file at path.
func (s *Store) CreateHotSnapshotFile(ctx context.Context) (path string, sha256Hex string, size int64, cleanup func(), err error) {
	if s.path == "" {
		return "", "", 0, nil, errors.New("ledger path unknown")
	}
	tmpDir, err := os.MkdirTemp(filepath.Dir(s.path), ".ometsuke-hot-snap-*")
	if err != nil {
		return "", "", 0, nil, fmt.Errorf("create temp snapshot dir: %w", err)
	}
	removeTmp := func() { _ = os.RemoveAll(tmpDir) }
	if err := os.Chmod(tmpDir, 0o700); err != nil {
		removeTmp()
		return "", "", 0, nil, fmt.Errorf("chmod temp snapshot dir: %w", err)
	}

	snapPath := filepath.Join(tmpDir, "ledger-snapshot.db")
	if err := Backup(ctx, s.path, snapPath, false, nil); err != nil {
		removeTmp()
		return "", "", 0, nil, err
	}
	f, err := os.Open(snapPath)
	if err != nil {
		removeTmp()
		return "", "", 0, nil, err
	}
	defer f.Close()

	h := sha256.New()
	n, err := io.Copy(h, f)
	if err != nil {
		removeTmp()
		return "", "", 0, nil, err
	}
	return snapPath, hex.EncodeToString(h.Sum(nil)), n, removeTmp, nil
}

// HotSnapshot produces an online, integrity-verified SQLite snapshot of the live
// ledger and streams its bytes into w, returning the hex SHA-256 digest and size.
// Used by active-passive HA standby nodes pulling GET /api/v1/admin/ledger-snapshot.
func (s *Store) HotSnapshot(ctx context.Context, w io.Writer) (string, int64, error) {
	snapPath, sumHex, _, cleanup, err := s.CreateHotSnapshotFile(ctx)
	if err != nil {
		return "", 0, err
	}
	defer cleanup()

	f, err := os.Open(snapPath)
	if err != nil {
		return "", 0, err
	}
	defer f.Close()

	n, err := io.Copy(w, f)
	if err != nil {
		return "", n, err
	}
	return sumHex, n, nil
}
