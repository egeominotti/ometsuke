package sqlite

import (
	"context"
	"database/sql"
	"errors"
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
			signature_alg, public_key_hex, signature_hex, verified_crypto
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		a.ID, a.Kind, a.Subject, a.NodeID, a.PayloadSHA256, a.Reason, string(a.Status),
		a.RequestedBy, a.RequestedAt.UTC().UnixNano(), a.ExpiresAt.UTC().UnixNano(), a.ChallengeHex,
		a.CosignedBy, timeToUnixNano(a.CosignedAt), a.CosignReason,
		a.SignatureAlg, a.PublicKeyHex, a.SignatureHex, boolInt(a.VerifiedCrypto),
	)
	return err
}

// GetFourEyesApproval loads one Four-Eyes approval by ID from the concurrent WAL read pool.
func (s *Store) GetFourEyesApproval(ctx context.Context, id string) (seal.Approval, error) {
	row := s.reads.QueryRowContext(ctx, `
		SELECT id, kind, subject, node_id, payload_sha256, reason, status,
		       requested_by, requested_at, expires_at, challenge_hex,
		       cosigned_by, cosigned_at, cosign_reason,
		       signature_alg, public_key_hex, signature_hex, verified_crypto
		FROM four_eyes_seals WHERE id = ?`, id)
	a, err := scanFourEyes(row)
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
	var rows *sql.Rows
	var err error
	if status != "" {
		rows, err = s.reads.QueryContext(ctx, `
			SELECT id, kind, subject, node_id, payload_sha256, reason, status,
			       requested_by, requested_at, expires_at, challenge_hex,
			       cosigned_by, cosigned_at, cosign_reason,
			       signature_alg, public_key_hex, signature_hex, verified_crypto
			FROM four_eyes_seals WHERE status = ? ORDER BY requested_at DESC LIMIT ?`, status, limit)
	} else {
		rows, err = s.reads.QueryContext(ctx, `
			SELECT id, kind, subject, node_id, payload_sha256, reason, status,
			       requested_by, requested_at, expires_at, challenge_hex,
			       cosigned_by, cosigned_at, cosign_reason,
			       signature_alg, public_key_hex, signature_hex, verified_crypto
			FROM four_eyes_seals ORDER BY requested_at DESC LIMIT ?`, limit)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []seal.Approval
	for rows.Next() {
		a, err := scanFourEyes(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// UpdateFourEyesApproval atomically persists a cosigned or rejected Four-Eyes transition
// only while the stored row is still pending_second_seal (preventing TOCTOU overwrites
// proven by specs/tla/FourEyesSeal.tla).
func (s *Store) UpdateFourEyesApproval(ctx context.Context, a seal.Approval) error {
	res, err := s.db.ExecContext(ctx, `
		UPDATE four_eyes_seals
		SET status = ?, cosigned_by = ?, cosigned_at = ?, cosign_reason = ?,
		    signature_alg = ?, public_key_hex = ?, signature_hex = ?, verified_crypto = ?
		WHERE id = ? AND status = ?`,
		string(a.Status), a.CosignedBy, timeToUnixNano(a.CosignedAt), a.CosignReason,
		a.SignatureAlg, a.PublicKeyHex, a.SignatureHex, boolInt(a.VerifiedCrypto),
		a.ID, string(seal.StatusPending),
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
	return nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanFourEyes(r rowScanner) (seal.Approval, error) {
	var a seal.Approval
	var st string
	var reqNS, expNS, cosignNS int64
	var verified int
	if err := r.Scan(
		&a.ID, &a.Kind, &a.Subject, &a.NodeID, &a.PayloadSHA256, &a.Reason, &st,
		&a.RequestedBy, &reqNS, &expNS, &a.ChallengeHex,
		&a.CosignedBy, &cosignNS, &a.CosignReason,
		&a.SignatureAlg, &a.PublicKeyHex, &a.SignatureHex, &verified,
	); err != nil {
		return seal.Approval{}, err
	}
	a.Status = seal.Status(st)
	a.RequestedAt = time.Unix(0, reqNS).UTC()
	a.ExpiresAt = time.Unix(0, expNS).UTC()
	if cosignNS > 0 {
		a.CosignedAt = time.Unix(0, cosignNS).UTC()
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
