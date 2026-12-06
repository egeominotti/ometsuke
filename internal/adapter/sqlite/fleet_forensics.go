package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/forensics"
)

// FleetNodeForensics aliases the domain fleet forensics snapshot.
type FleetNodeForensics = forensics.FleetNodeForensics

// UpsertFleetForensics records one fleet node's latest DFIR & hardening summary.
func (s *Store) UpsertFleetForensics(ctx context.Context, f FleetNodeForensics) error {
	if f.NodeID == "" {
		return fmt.Errorf("node_id is required")
	}
	at := f.UpdatedAt.UTC()
	if at.IsZero() {
		at = time.Now().UTC()
	}
	payload, err := json.Marshal(f.Sweep)
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx,
		`INSERT INTO fleet_forensics (node_id, hostname, updated_at, dfir_risk_score, kernel_taint, dfir_findings, hardening_score, chain_sha256, payload_json)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
		 ON CONFLICT(node_id) DO UPDATE SET
		   hostname=excluded.hostname, updated_at=excluded.updated_at, dfir_risk_score=excluded.dfir_risk_score,
		   kernel_taint=excluded.kernel_taint, dfir_findings=excluded.dfir_findings,
		   hardening_score=excluded.hardening_score, chain_sha256=excluded.chain_sha256, payload_json=excluded.payload_json`,
		f.NodeID, f.Hostname, at.UnixNano(), f.DFIRRiskScore, int64(f.KernelTaint),
		f.DFIRFindings, f.HardeningScore, f.ChainSHA256, string(payload),
	)
	if err != nil {
		return fmt.Errorf("upsert fleet forensics: %w", err)
	}
	s.wal.committed()
	return nil
}

// CountFleetForensics returns the number of fleet nodes reporting DFIR posture without decoding payloads.
func (s *Store) CountFleetForensics(ctx context.Context) (int, error) {
	var n int
	err := s.readConn(ctx, func(conn *sql.Conn) error {
		return conn.QueryRowContext(ctx, `SELECT COUNT(*) FROM fleet_forensics`).Scan(&n)
	})
	return n, err
}

// ListFleetForensics returns the latest DFIR & hardening state of all fleet nodes.
func (s *Store) ListFleetForensics(ctx context.Context) ([]FleetNodeForensics, error) {
	out := []FleetNodeForensics{}
	err := s.readConn(ctx, func(conn *sql.Conn) error {
		rows, err := conn.QueryContext(ctx,
			`SELECT node_id, hostname, updated_at, dfir_risk_score, kernel_taint, dfir_findings, hardening_score, chain_sha256, payload_json
			 FROM fleet_forensics ORDER BY dfir_risk_score DESC, updated_at DESC`)
		if err != nil {
			return fmt.Errorf("list fleet forensics: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			var f FleetNodeForensics
			var at, taint int64
			var payload string
			if err := rows.Scan(&f.NodeID, &f.Hostname, &at, &f.DFIRRiskScore, &taint, &f.DFIRFindings, &f.HardeningScore, &f.ChainSHA256, &payload); err != nil {
				return err
			}
			f.UpdatedAt = time.Unix(0, at).UTC()
			f.KernelTaint = uint64(taint)
			_ = json.Unmarshal([]byte(payload), &f.Sweep)
			out = append(out, f)
		}
		return rows.Err()
	})
	return out, err
}
