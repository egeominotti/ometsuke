package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/seal"
)

// CreateFourEyesApproval persists a newly created pending Four-Eyes approval request.
func (s *Store) CreateFourEyesApproval(ctx context.Context, a seal.Approval) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO four_eyes_seals (
			id, kind, subject, node_id, payload_sha256, reason, status,
			requested_by, requested_at, expires_at, challenge_hex,
			cosigned_by, cosigned_at, cosign_reason,
			signature_alg, public_key_hex, signature_hex, verified_crypto,
			consumed_at, consumed_by
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		a.ID, a.Kind, a.Subject, a.NodeID, a.PayloadSHA256, a.Reason, string(a.Status),
		a.RequestedBy, a.RequestedAt.UTC().UnixNano(), a.ExpiresAt.UTC().UnixNano(), a.ChallengeHex,
		a.CosignedBy, timeToUnixNano(a.CosignedAt), a.CosignReason,
		a.SignatureAlg, a.PublicKeyHex, a.SignatureHex, boolInt(a.VerifiedCrypto),
		timeToUnixNano(a.ConsumedAt), a.ConsumedBy,
	)
	if err == nil {
		s.wal.committed()
	}
	return err
}

// GetFourEyesApproval loads one Four-Eyes approval by ID from the concurrent WAL read pool.
func (s *Store) GetFourEyesApproval(ctx context.Context, id string) (seal.Approval, error) {
	var a seal.Approval
	err := s.readConn(ctx, func(conn *sql.Conn) error {
		row := conn.QueryRowContext(ctx, `
			SELECT id, kind, subject, node_id, payload_sha256, reason, status,
			       requested_by, requested_at, expires_at, challenge_hex,
			       cosigned_by, cosigned_at, cosign_reason,
			       signature_alg, public_key_hex, signature_hex, verified_crypto,
			       consumed_at, consumed_by
			FROM four_eyes_seals WHERE id = ?`, id)
		var scanErr error
		a, scanErr = scanFourEyes(row)
		return scanErr
	})
	if errors.Is(err, sql.ErrNoRows) {
		return seal.Approval{}, errs.ErrNotFound
	}
	return a, err
}

// ListFourEyesApprovals returns recent Four-Eyes approvals from the concurrent WAL read pool.
func (s *Store) ListFourEyesApprovals(ctx context.Context, status string, limit int) ([]seal.Approval, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	const cols = `id, kind, subject, node_id, payload_sha256, reason, status,
		       requested_by, requested_at, expires_at, challenge_hex,
		       cosigned_by, cosigned_at, cosign_reason,
		       signature_alg, public_key_hex, signature_hex, verified_crypto,
		       consumed_at, consumed_by`
	nowNS := time.Now().UTC().UnixNano()
	var out []seal.Approval
	err := s.readConn(ctx, func(conn *sql.Conn) error {
		var rows *sql.Rows
		var err error
		switch status {
		case "":
			rows, err = conn.QueryContext(ctx, `SELECT `+cols+` FROM four_eyes_seals ORDER BY requested_at DESC LIMIT ?`, limit)
		case string(seal.StatusExpired):
			rows, err = conn.QueryContext(ctx, `SELECT `+cols+` FROM four_eyes_seals WHERE status = ? OR (status IN (?, ?) AND expires_at <= ?) ORDER BY requested_at DESC LIMIT ?`,
				string(seal.StatusExpired), string(seal.StatusPending), string(seal.StatusSealed), nowNS, limit)
		default:
			rows, err = conn.QueryContext(ctx, `SELECT `+cols+` FROM four_eyes_seals WHERE status = ? ORDER BY requested_at DESC LIMIT ?`, status, limit)
		}
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			a, err := scanFourEyes(rows)
			if err != nil {
				return err
			}
			out = append(out, a)
		}
		return rows.Err()
	})
	return out, err
}

// UpdateFourEyesApproval atomically persists a cosigned or rejected Four-Eyes transition
// only while the stored row is still pending_second_seal and unexpired (preventing TOCTOU
// overwrites and post-expiry cosigns proven by specs/tla/FourEyesSeal.tla).
func (s *Store) UpdateFourEyesApproval(ctx context.Context, a seal.Approval) error {
	cosignedNS := timeToUnixNano(a.CosignedAt)
	if cosignedNS == 0 {
		cosignedNS = time.Now().UTC().UnixNano()
	}
	res, err := s.db.ExecContext(ctx, `
		UPDATE four_eyes_seals
		SET status = ?, cosigned_by = ?, cosigned_at = ?, cosign_reason = ?,
		    signature_alg = ?, public_key_hex = ?, signature_hex = ?, verified_crypto = ?
		WHERE id = ? AND status = ? AND expires_at >= ?`,
		string(a.Status), a.CosignedBy, timeToUnixNano(a.CosignedAt), a.CosignReason,
		a.SignatureAlg, a.PublicKeyHex, a.SignatureHex, boolInt(a.VerifiedCrypto),
		a.ID, string(seal.StatusPending), cosignedNS,
	)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		var exists int
		if err := s.db.QueryRowContext(ctx, `SELECT 1 FROM four_eyes_seals WHERE id = ?`, a.ID).Scan(&exists); err == nil {
			return errs.ErrConflict
		}
		return errs.ErrNotFound
	}
	s.wal.committed()
	return nil
}

// ConsumeFourEyesApproval atomically marks one sealed, unexpired approval as consumed
// for an exact (kind, subject, node_id) enforcement or containment action. Concurrent callers
// racing with the same approval ID are serialized by the SQLite CAS guard (proven by
// NoApprovalReplay in specs/tla/FourEyesSeal.tla).
func (s *Store) ConsumeFourEyesApproval(ctx context.Context, id, kind, subject, nodeID, actor string, now time.Time) (seal.Approval, error) {
	nowUTC := now.UTC()
	nowNS := nowUTC.UnixNano()
	kind = strings.TrimSpace(kind)
	subject = strings.TrimSpace(subject)
	nodeID = strings.TrimSpace(nodeID)
	res, err := s.db.ExecContext(ctx, `
		UPDATE four_eyes_seals
		SET status = ?, consumed_at = ?, consumed_by = ?
		WHERE id = ?
		  AND status = ?
		  AND consumed_at = 0
		  AND LOWER(kind) = LOWER(?)
		  AND subject = ?
		  AND node_id = ?
		  AND expires_at > ?
		  AND LOWER(TRIM(requested_by)) != LOWER(TRIM(cosigned_by))
		  AND TRIM(cosigned_by) != ''`,
		string(seal.StatusConsumed), nowNS, actor,
		id, string(seal.StatusSealed), kind, subject, nodeID, nowNS,
	)
	if err != nil {
		return seal.Approval{}, err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		cur, gerr := s.GetFourEyesApproval(ctx, id)
		if gerr != nil {
			return seal.Approval{}, gerr
		}
		if verr := cur.ValidateForExecution(nowUTC, kind, subject, nodeID); verr != nil {
			return seal.Approval{}, verr
		}
		return seal.Approval{}, errs.ErrConflict
	}
	s.wal.committed()
	return s.GetFourEyesApproval(ctx, id)
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanFourEyes(r rowScanner) (seal.Approval, error) {
	var a seal.Approval
	var st string
	var reqNS, expNS, cosignNS, consumedNS int64
	var verified int
	if err := r.Scan(
		&a.ID, &a.Kind, &a.Subject, &a.NodeID, &a.PayloadSHA256, &a.Reason, &st,
		&a.RequestedBy, &reqNS, &expNS, &a.ChallengeHex,
		&a.CosignedBy, &cosignNS, &a.CosignReason,
		&a.SignatureAlg, &a.PublicKeyHex, &a.SignatureHex, &verified,
		&consumedNS, &a.ConsumedBy,
	); err != nil {
		return seal.Approval{}, err
	}
	a.Status = seal.Status(st)
	a.RequestedAt = time.Unix(0, reqNS).UTC()
	a.ExpiresAt = time.Unix(0, expNS).UTC()
	if cosignNS > 0 {
		a.CosignedAt = time.Unix(0, cosignNS).UTC()
	}
	if consumedNS > 0 {
		a.ConsumedAt = time.Unix(0, consumedNS).UTC()
	}
	a.VerifiedCrypto = verified != 0
	return a, nil
}

func timeToUnixNano(t time.Time) int64 {
	if t.IsZero() {
		return 0
	}
	return t.UTC().UnixNano()
}

func boolInt(v bool) int {
	if v {
		return 1
	}
	return 0
}
