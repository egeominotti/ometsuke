package httpapi

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/audit"
)

// WORMPusher uploads signed WORM audit archives to immutable S3 Object Lock storage.
type WORMPusher interface {
	Configured() bool
	Push(ctx context.Context, archiveBytes []byte, now time.Time) (any, error)
	StatusSnapshot() any
}

// HotSnapshotStore optionally produces an online, integrity-verified SQLite ledger
// snapshot for active-passive HA standby failover.
type HotSnapshotStore interface {
	HotSnapshot(ctx context.Context, w io.Writer) (sha256Hex string, size int64, err error)
}

func (s *server) handleWORMStatus(w http.ResponseWriter, _ *http.Request) {
	if s.wormPusher == nil {
		writeEnterpriseJSON(w, http.StatusOK, map[string]any{"configured": false})
		return
	}
	writeEnterpriseJSON(w, http.StatusOK, s.wormPusher.StatusSnapshot())
}

func (s *server) handleWORMPush(w http.ResponseWriter, r *http.Request) {
	if s.wormPusher == nil || !s.wormPusher.Configured() {
		writeEnterpriseErr(w, http.StatusServiceUnavailable, "S3 Object Lock WORM uploader is not configured (-worm-s3-endpoint, -worm-s3-bucket, OMETSUKE_WORM_S3_ACCESS_KEY/SECRET_KEY).")
		return
	}
	now := time.Now().UTC()
	archiveBytes, _, _ := s.buildWORMArchiveBytes(r.Context(), now)
	res, err := s.wormPusher.Push(r.Context(), archiveBytes, now)
	if err != nil {
		writeEnterpriseErr(w, http.StatusBadGateway, err.Error())
		return
	}
	if s.fleetAudit != nil {
		s.fleetAudit(r.Context(), audit.ByOmetsuke(
			now, audit.ActWORMPush, "s3-object-lock",
			fmt.Sprintf("bytes=%d mode=COMPLIANCE", len(archiveBytes)),
			"Uploaded signed WORM audit archive to S3 Object Lock",
		))
	}
	writeEnterpriseJSON(w, http.StatusOK, res)
}

func (s *server) handleAdminLedgerSnapshot(w http.ResponseWriter, r *http.Request) {
	hs, ok := s.enterprise.(HotSnapshotStore)
	if !ok {
		writeEnterpriseErr(w, http.StatusServiceUnavailable, "Hot ledger snapshot store unavailable.")
		return
	}
	var buf bytes.Buffer
	sumHex, _, err := hs.HotSnapshot(r.Context(), &buf)
	if err != nil {
		writeEnterpriseErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	pubHex, sigHex := s.signArtifact(buf.Bytes())
	w.Header().Set("Content-Type", "application/vnd.sqlite3")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Ometsuke-Snapshot-SHA256", sumHex)
	if sigHex != "" {
		w.Header().Set("X-Ometsuke-Signature", "ed25519:"+sigHex)
		w.Header().Set("X-Ometsuke-Public-Key", pubHex)
	}
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="ometsuke-ledger-%s.db"`, time.Now().UTC().Format("20060102-150405")))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(buf.Bytes())
}
