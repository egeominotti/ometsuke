package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/shared/apitypes"
	"github.com/egeominotti/ometsuke/internal/domain/audit"
	domainauth "github.com/egeominotti/ometsuke/internal/domain/auth"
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

// HotSnapshotFileStore stages an online, integrity-verified SQLite snapshot on disk
// so HTTP handlers can stream it directly with constant memory.
type HotSnapshotFileStore interface {
	CreateHotSnapshotFile(ctx context.Context) (path string, sha256Hex string, size int64, cleanup func(), err error)
}

func (s *server) handleWORMStatus(w http.ResponseWriter, _ *http.Request) {
	if s.wormPusher == nil {
		writeEnterpriseJSON(w, http.StatusOK, map[string]any{"configured": false})
		return
	}
	writeEnterpriseJSON(w, http.StatusOK, s.wormPusher.StatusSnapshot())
}

func (s *server) handleWORMPush(w http.ResponseWriter, r *http.Request) {
	if s.auth != nil {
		id, ok := domainauth.FromContext(r.Context())
		if !ok || !id.Role.Allows(domainauth.PermAdmin) || id.ClusterScoped() {
			writeEnterpriseErr(w, http.StatusForbidden, "Global admin access is required to push WORM audit archives.")
			return
		}
	}
	if s.wormPusher == nil || !s.wormPusher.Configured() {
		writeEnterpriseErr(w, http.StatusServiceUnavailable, "S3 Object Lock WORM uploader is not configured (-worm-s3-endpoint, -worm-s3-bucket, OMETSUKE_WORM_S3_ACCESS_KEY/SECRET_KEY).")
		return
	}
	now := time.Now().UTC()
	archiveBytes, _, sigHex, err := s.buildWORMArchiveBytes(r.Context(), now)
	if err != nil {
		writeEnterpriseErr(w, http.StatusInternalServerError, fmt.Sprintf("build WORM archive: %v", err))
		return
	}
	if len(archiveBytes) == 0 || sigHex == "" {
		writeEnterpriseErr(w, http.StatusInternalServerError, "Refusing to push empty or unsigned WORM audit archive.")
		return
	}
	res, err := s.wormPusher.Push(r.Context(), archiveBytes, now)
	if err != nil {
		writeEnterpriseErr(w, http.StatusBadGateway, err.Error())
		return
	}
	if s.fleetAudit != nil {
		mode, retentionDays := wormPushAuditMeta(res)
		s.fleetAudit(r.Context(), audit.ByOmetsuke(
			now, audit.ActWORMPush, "s3-object-lock",
			fmt.Sprintf("bytes=%d mode=%s retention_days=%d", len(archiveBytes), mode, retentionDays),
			"Uploaded signed WORM audit archive to S3 Object Lock",
		))
	}
	writeEnterpriseJSON(w, http.StatusOK, res)
}

func (s *server) handleAdminLedgerSnapshot(w http.ResponseWriter, r *http.Request) {
	if s.auth != nil {
		id, ok := domainauth.FromContext(r.Context())
		if !ok || !id.Role.Allows(domainauth.PermAdmin) || id.ClusterScoped() {
			writeEnterpriseErr(w, http.StatusForbidden, "Global admin access is required to download the full ledger snapshot.")
			return
		}
	} else if !s.tokenMatches(r.Header.Values(TokenHeader)) {
		s.refuse(w, r, http.StatusForbidden, apitypes.ProblemCodeForbiddenToken, "Console token refused",
			"Downloading the ledger snapshot in loopback mode requires the run's Ometsuke-Token header.")
		return
	}
	if hsf, ok := s.enterprise.(HotSnapshotFileStore); ok {
		snapPath, sumHex, size, cleanup, err := hsf.CreateHotSnapshotFile(r.Context())
		if err != nil {
			writeEnterpriseErr(w, http.StatusInternalServerError, err.Error())
			return
		}
		if cleanup != nil {
			defer cleanup()
		}
		f, err := os.Open(snapPath)
		if err != nil {
			writeEnterpriseErr(w, http.StatusInternalServerError, err.Error())
			return
		}
		defer f.Close()
		s.writeSnapshotHeaders(w, sumHex, size)
		w.WriteHeader(http.StatusOK)
		_, _ = io.Copy(w, f)
		return
	}
	hs, ok := s.enterprise.(HotSnapshotStore)
	if !ok {
		writeEnterpriseErr(w, http.StatusServiceUnavailable, "Hot ledger snapshot store unavailable.")
		return
	}
	var buf bytes.Buffer
	sumHex, size, err := hs.HotSnapshot(r.Context(), &buf)
	if err != nil {
		writeEnterpriseErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	if size == 0 {
		size = int64(buf.Len())
	}
	s.writeSnapshotHeaders(w, sumHex, size)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(buf.Bytes())
}

func (s *server) writeSnapshotHeaders(w http.ResponseWriter, sumHex string, size int64) {
	pubHex, sigHex := s.signArtifact([]byte("ometsuke-snapshot-v1:" + sumHex))
	w.Header().Set("Content-Type", "application/vnd.sqlite3")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Length", strconv.FormatInt(size, 10))
	w.Header().Set("X-Ometsuke-Snapshot-SHA256", sumHex)
	if sigHex != "" {
		w.Header().Set("X-Ometsuke-Signature", "ed25519:"+sigHex)
		w.Header().Set("X-Ometsuke-Public-Key", pubHex)
	}
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="ometsuke-ledger-%s.db"`, time.Now().UTC().Format("20060102-150405")))
}

func wormPushAuditMeta(res any) (mode string, retentionDays int) {
	var meta struct {
		LockMode      string `json:"lock_mode"`
		RetentionDays int    `json:"retention_days"`
	}
	if raw, err := json.Marshal(res); err == nil {
		_ = json.Unmarshal(raw, &meta)
	}
	if meta.LockMode == "" {
		meta.LockMode = "unknown"
	}
	return meta.LockMode, meta.RetentionDays
}
