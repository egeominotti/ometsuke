package httpapi

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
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

func (s *server) handleWORMStatus(w http.ResponseWriter, r *http.Request) {
	if !s.requireGlobalScope(w, r, "tenant cluster scope forbids inspecting global WORM status") {
		return
	}
	if s.wormPusher == nil {
		writeEnterpriseJSON(w, http.StatusOK, map[string]any{"configured": false})
		return
	}
	writeEnterpriseJSON(w, http.StatusOK, s.wormPusher.StatusSnapshot())
}

type atomicAuditExporter interface {
	ExportAndVerifyAuditJSONL(ctx context.Context, w io.Writer) (audit.ChainReport, int, error)
}

func (s *server) buildWORMArchiveBytes(ctx context.Context, now time.Time) (archive []byte, pubHex, sigHex string, err error) {
	var jsonl bytes.Buffer
	recordCount := 0
	chain := audit.ChainReport{Valid: true, HeadHash: audit.GenesisHash}
	if ae, ok := s.enterprise.(atomicAuditExporter); ok {
		c, n, aerr := ae.ExportAndVerifyAuditJSONL(ctx, &jsonl)
		if aerr != nil {
			return nil, "", "", fmt.Errorf("export and verify audit chain: %w", aerr)
		}
		if !c.Valid {
			return nil, "", "", fmt.Errorf("audit chain verification failed: %s", c.Reason)
		}
		chain, recordCount = c, n
	} else {
		if s.audit != nil {
			if err := s.audit.Export(ctx, &jsonl); err != nil {
				return nil, "", "", fmt.Errorf("export audit records: %w", err)
			}
			recordCount = bytes.Count(jsonl.Bytes(), []byte{'\n'})
		}
		if s.enterprise != nil {
			c, err := s.enterprise.VerifyAuditChain(ctx)
			if err != nil {
				return nil, "", "", fmt.Errorf("verify audit chain: %w", err)
			}
			if !c.Valid {
				return nil, "", "", fmt.Errorf("audit chain verification failed: %s", c.Reason)
			}
			chain = c
		}
	}
	lockMode, retentionDays := "COMPLIANCE", 365
	if s.wormPusher != nil {
		if m, ret := wormPushAuditMeta(s.wormPusher.StatusSnapshot()); m != "" && m != "unknown" {
			lockMode = m
			if ret > 0 {
				retentionDays = ret
			}
		} else if ret > 0 {
			retentionDays = ret
		}
	}
	chainJSON, err := json.MarshalIndent(chain, "", "  ")
	if err != nil {
		return nil, "", "", fmt.Errorf("marshal chain proof: %w", err)
	}
	manifestJSON, err := json.MarshalIndent(map[string]any{
		"schema":              "ometsuke.worm-audit.v1",
		"generated_at":        now.Format(time.RFC3339),
		"s3_object_lock_mode": lockMode,
		"retention_days":      retentionDays,
		"record_count":        recordCount,
		"audit_chain_valid":   chain.Valid,
		"audit_head_hash":     chain.HeadHash,
		"files": map[string]string{
			"audit-records.jsonl": sha256Hex(jsonl.Bytes()),
			"chain-proof.json":    sha256Hex(chainJSON),
		},
	}, "", "  ")
	if err != nil {
		return nil, "", "", fmt.Errorf("marshal worm manifest: %w", err)
	}
	pubHex, sigHex = s.signArtifact(manifestJSON)
	sigDoc, err := json.MarshalIndent(map[string]string{
		"algorithm": "ed25519", "public_key": pubHex, "signature": sigHex,
	}, "", "  ")
	if err != nil {
		return nil, "", "", fmt.Errorf("marshal manifest signature: %w", err)
	}
	var out bytes.Buffer
	gz := gzip.NewWriter(&out)
	tw := tar.NewWriter(gz)
	for _, f := range [4]struct {
		name string
		data []byte
	}{
		{"audit-records.jsonl", jsonl.Bytes()}, {"chain-proof.json", chainJSON},
		{"worm-manifest.json", manifestJSON}, {"manifest.sig.json", sigDoc},
	} {
		if err := addTarFile(tw, f.name, f.data, now); err != nil {
			return nil, "", "", fmt.Errorf("write %s: %w", f.name, err)
		}
	}
	if err := tw.Close(); err != nil {
		return nil, "", "", fmt.Errorf("close worm tar: %w", err)
	}
	if err := gz.Close(); err != nil {
		return nil, "", "", fmt.Errorf("close worm gzip: %w", err)
	}
	return out.Bytes(), pubHex, sigHex, nil
}

func (s *server) handleWORMArchive(w http.ResponseWriter, r *http.Request) {
	if !s.requireGlobalScope(w, r, "tenant cluster scope forbids exporting global WORM audit archives") {
		return
	}
	now := time.Now().UTC()
	archive, _, sigHex, err := s.buildWORMArchiveBytes(r.Context(), now)
	if err != nil {
		s.log.ErrorContext(r.Context(), "build WORM archive failed", "err", err)
		writeEnterpriseErr(w, http.StatusInternalServerError, "Failed to build signed WORM audit archive.")
		return
	}
	if sigHex != "" {
		w.Header().Set("X-Ometsuke-Signature", "ed25519:"+sigHex)
	}
	w.Header().Set("Content-Type", "application/gzip")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="ometsuke-worm-audit-%s.tar.gz"`, now.Format("20060102-150405")))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(archive)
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
		s.log.ErrorContext(r.Context(), "build WORM push archive failed", "err", err)
		writeEnterpriseErr(w, http.StatusInternalServerError, "Failed to build signed WORM audit archive.")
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
			s.log.ErrorContext(r.Context(), "create hot ledger snapshot failed", "err", err)
			writeEnterpriseErr(w, http.StatusInternalServerError, "Failed to create hot ledger snapshot.")
			return
		}
		if cleanup != nil {
			defer cleanup()
		}
		f, err := os.Open(snapPath)
		if err != nil {
			s.log.ErrorContext(r.Context(), "open hot ledger snapshot failed", "err", err)
			writeEnterpriseErr(w, http.StatusInternalServerError, "Failed to open hot ledger snapshot.")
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
		s.log.ErrorContext(r.Context(), "hot ledger snapshot failed", "err", err)
		writeEnterpriseErr(w, http.StatusInternalServerError, "Failed to create hot ledger snapshot.")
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

func sha256Hex(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func addTarFile(tw *tar.Writer, name string, data []byte, mod time.Time) error {
	if err := tw.WriteHeader(&tar.Header{Name: name, Mode: 0o600, Size: int64(len(data)), ModTime: mod}); err != nil {
		return err
	}
	_, err := tw.Write(data)
	return err
}
