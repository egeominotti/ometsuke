package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/forensics"
	"github.com/egeominotti/ometsuke/internal/domain/hardening"
)

// SaveDFIRSnapshot persists one local HostSweepReport for historical drift diffing.
func (s *Store) SaveDFIRSnapshot(ctx context.Context, rep forensics.HostSweepReport) (forensics.SnapshotMeta, error) {
	return s.SaveDFIRSnapshotForNode(ctx, "", rep)
}

// SaveDFIRSnapshotForNode persists one HostSweepReport scoped to nodeID (empty for local hub).
func (s *Store) SaveDFIRSnapshotForNode(ctx context.Context, nodeID string, rep forensics.HostSweepReport) (forensics.SnapshotMeta, error) {
	raw, err := json.Marshal(rep)
	if err != nil {
		return forensics.SnapshotMeta{}, fmt.Errorf("marshal dfir snapshot: %w", err)
	}
	at := rep.CapturedAt.UTC()
	if at.IsZero() {
		at = time.Now().UTC()
	}
	var id int64
	err = s.db.QueryRowContext(ctx,
		`INSERT INTO dfir_snapshots (node_id, captured_at, hostname, risk_score, kernel_taint, findings_count, chain_sha256, payload_json)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?) RETURNING id`,
		nodeID, at.UnixNano(), rep.Hostname, rep.RiskScore, int64(rep.Taint.RawMask), rep.TotalFindings, rep.ChainHashSHA256, string(raw),
	).Scan(&id)
	if err != nil {
		return forensics.SnapshotMeta{}, fmt.Errorf("save dfir snapshot: %w", err)
	}
	// Cap stored DFIR snapshots per node to prevent unbounded hub disk growth.
	_, _ = s.db.ExecContext(ctx,
		`DELETE FROM dfir_snapshots WHERE node_id = ? AND id NOT IN (SELECT id FROM dfir_snapshots WHERE node_id = ? ORDER BY captured_at DESC, id DESC LIMIT 200)`,
		nodeID, nodeID)
	s.wal.committed()
	return forensics.SnapshotMeta{
		ID:            id,
		CapturedAt:    at,
		Hostname:      rep.Hostname,
		RiskScore:     rep.RiskScore,
		KernelTaint:   rep.Taint.RawMask,
		FindingsCount: rep.TotalFindings,
		ChainSHA256:   rep.ChainHashSHA256,
	}, nil
}

// ListDFIRSnapshots returns newest stored local DFIR snapshot metadata.
func (s *Store) ListDFIRSnapshots(ctx context.Context, limit int) ([]forensics.SnapshotMeta, error) {
	return s.ListDFIRSnapshotsForNode(ctx, "", limit)
}

// ListDFIRSnapshotsForNode returns newest stored DFIR snapshots scoped to nodeID.
func (s *Store) ListDFIRSnapshotsForNode(ctx context.Context, nodeID string, limit int) ([]forensics.SnapshotMeta, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	out := []forensics.SnapshotMeta{}
	err := s.readConn(ctx, func(conn *sql.Conn) error {
		rows, err := conn.QueryContext(ctx,
			`SELECT id, captured_at, hostname, risk_score, kernel_taint, findings_count, chain_sha256
			 FROM dfir_snapshots WHERE node_id = ? ORDER BY captured_at DESC, id DESC LIMIT ?`, nodeID, limit)
		if err != nil {
			return fmt.Errorf("list dfir snapshots: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			var m forensics.SnapshotMeta
			var at, taint int64
			if err := rows.Scan(&m.ID, &at, &m.Hostname, &m.RiskScore, &taint, &m.FindingsCount, &m.ChainSHA256); err != nil {
				return err
			}
			m.CapturedAt = time.Unix(0, at).UTC()
			m.KernelTaint = uint64(taint)
			out = append(out, m)
		}
		return rows.Err()
	})
	return out, err
}

// LoadDFIRSnapshot returns one full HostSweepReport by snapshot ID.
func (s *Store) LoadDFIRSnapshot(ctx context.Context, id int64) (forensics.HostSweepReport, bool, error) {
	var payload string
	err := s.readConn(ctx, func(conn *sql.Conn) error {
		return conn.QueryRowContext(ctx, `SELECT payload_json FROM dfir_snapshots WHERE id = ?`, id).Scan(&payload)
	})
	if err == sql.ErrNoRows {
		return forensics.HostSweepReport{}, false, nil
	}
	if err != nil {
		return forensics.HostSweepReport{}, false, err
	}
	var rep forensics.HostSweepReport
	if err := json.Unmarshal([]byte(payload), &rep); err != nil {
		return forensics.HostSweepReport{}, false, err
	}
	return rep, true, nil
}

// DFIRSnapshotNode returns the owning node_id for one DFIR snapshot ID without a row-limit scan.
func (s *Store) DFIRSnapshotNode(ctx context.Context, id int64) (string, bool, error) {
	var nodeID string
	err := s.readConn(ctx, func(conn *sql.Conn) error {
		return conn.QueryRowContext(ctx, `SELECT node_id FROM dfir_snapshots WHERE id = ?`, id).Scan(&nodeID)
	})
	if err == sql.ErrNoRows {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return nodeID, true, nil
}

// LatestDFIRMeta returns only the scalar risk score and finding count of the newest local DFIR snapshot.
func (s *Store) LatestDFIRMeta(ctx context.Context) (riskScore, findingsCount int, ok bool, err error) {
	err = s.readConn(ctx, func(conn *sql.Conn) error {
		return conn.QueryRowContext(ctx, `SELECT risk_score, findings_count FROM dfir_snapshots WHERE node_id = '' ORDER BY captured_at DESC, id DESC LIMIT 1`).Scan(&riskScore, &findingsCount)
	})
	if err == sql.ErrNoRows {
		return 0, 0, false, nil
	}
	if err != nil {
		return 0, 0, false, err
	}
	return riskScore, findingsCount, true, nil
}

// LatestDFIRSnapshot returns the most recently stored local DFIR HostSweepReport.
func (s *Store) LatestDFIRSnapshot(ctx context.Context) (*forensics.HostSweepReport, error) {
	return s.LatestDFIRSnapshotForNode(ctx, "")
}

// LatestDFIRSnapshotForNode returns the newest DFIR HostSweepReport for nodeID.
func (s *Store) LatestDFIRSnapshotForNode(ctx context.Context, nodeID string) (*forensics.HostSweepReport, error) {
	var payload string
	err := s.readConn(ctx, func(conn *sql.Conn) error {
		return conn.QueryRowContext(ctx, `SELECT payload_json FROM dfir_snapshots WHERE node_id = ? ORDER BY captured_at DESC, id DESC LIMIT 1`, nodeID).Scan(&payload)
	})
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var rep forensics.HostSweepReport
	if err := json.Unmarshal([]byte(payload), &rep); err != nil {
		return nil, err
	}
	return &rep, nil
}

// SaveHardeningSnapshot persists one local CIS/KSPP hardening posture evaluation.
func (s *Store) SaveHardeningSnapshot(ctx context.Context, now time.Time, hostname string, rep hardening.Report) (forensics.HardeningSnapshotMeta, error) {
	return s.SaveHardeningSnapshotForNode(ctx, "", now, hostname, rep)
}

// SaveHardeningSnapshotForNode persists one CIS/KSPP hardening posture evaluation scoped to nodeID.
func (s *Store) SaveHardeningSnapshotForNode(ctx context.Context, nodeID string, now time.Time, hostname string, rep hardening.Report) (forensics.HardeningSnapshotMeta, error) {
	raw, err := json.Marshal(rep)
	if err != nil {
		return forensics.HardeningSnapshotMeta{}, err
	}
	at := now.UTC()
	var id int64
	err = s.db.QueryRowContext(ctx,
		`INSERT INTO hardening_snapshots (node_id, captured_at, hostname, score_percent, hardened, exposed, payload_json)
		 VALUES (?, ?, ?, ?, ?, ?, ?) RETURNING id`,
		nodeID, at.UnixNano(), hostname, rep.Score, rep.Hardened, rep.Exposed, string(raw),
	).Scan(&id)
	if err != nil {
		return forensics.HardeningSnapshotMeta{}, err
	}
	s.wal.committed()
	return forensics.HardeningSnapshotMeta{
		ID:           id,
		CapturedAt:   at,
		Hostname:     hostname,
		ScorePercent: rep.Score,
		Hardened:     rep.Hardened,
		Exposed:      rep.Exposed,
	}, nil
}

// ListHardeningSnapshots returns newest stored local hardening posture summaries.
func (s *Store) ListHardeningSnapshots(ctx context.Context, limit int) ([]forensics.HardeningSnapshotMeta, error) {
	return s.ListHardeningSnapshotsForNode(ctx, "", limit)
}

// ListHardeningSnapshotsForNode returns newest stored hardening summaries scoped to nodeID.
func (s *Store) ListHardeningSnapshotsForNode(ctx context.Context, nodeID string, limit int) ([]forensics.HardeningSnapshotMeta, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	out := []forensics.HardeningSnapshotMeta{}
	err := s.readConn(ctx, func(conn *sql.Conn) error {
		rows, err := conn.QueryContext(ctx,
			`SELECT id, captured_at, hostname, score_percent, hardened, exposed
			 FROM hardening_snapshots WHERE node_id = ? ORDER BY captured_at DESC, id DESC LIMIT ?`, nodeID, limit)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var m forensics.HardeningSnapshotMeta
			var at int64
			if err := rows.Scan(&m.ID, &at, &m.Hostname, &m.ScorePercent, &m.Hardened, &m.Exposed); err != nil {
				return err
			}
			m.CapturedAt = time.Unix(0, at).UTC()
			out = append(out, m)
		}
		return rows.Err()
	})
	return out, err
}
