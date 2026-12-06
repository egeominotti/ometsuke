package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/errs"
	domainfleet "github.com/egeominotti/ometsuke/internal/domain/fleet"
	"github.com/egeominotti/ometsuke/internal/domain/pqc"
)

// CreateEnrollmentToken stores a new SHA3-256 hashed enrollment token.
func (s *Store) CreateEnrollmentToken(ctx context.Context, tok domainfleet.EnrollmentToken) (domainfleet.EnrollmentToken, error) {
	labelsJSON, err := json.Marshal(tok.Labels)
	if err != nil {
		return domainfleet.EnrollmentToken{}, err
	}
	if tok.CreatedAt.IsZero() {
		tok.CreatedAt = time.Now().UTC()
	}
	err = s.db.QueryRowContext(ctx, `
		INSERT INTO fleet_enrollment_tokens (token_hash, label, cluster, labels_json, max_uses, uses_count, expires_at, created_by, created_at)
		VALUES (?, ?, ?, ?, ?, 0, ?, ?, ?) RETURNING id
	`, tok.TokenHash, tok.Label, tok.Cluster, string(labelsJSON), tok.MaxUses, tok.ExpiresAt.UTC().UnixNano(), tok.CreatedBy, tok.CreatedAt.UTC().UnixNano()).Scan(&tok.ID)
	if err != nil {
		return domainfleet.EnrollmentToken{}, fmt.Errorf("create enrollment token: %w", err)
	}
	s.wal.committed()
	return tok, nil
}

// ListEnrollmentTokens returns enrollment token metadata (never secrets).
func (s *Store) ListEnrollmentTokens(ctx context.Context) ([]domainfleet.EnrollmentToken, error) {
	out := []domainfleet.EnrollmentToken{}
	err := s.readConn(ctx, func(conn *sql.Conn) error {
		rows, err := conn.QueryContext(ctx, `
			SELECT id, token_hash, label, cluster, labels_json, max_uses, uses_count, expires_at, created_by, created_at, revoked_at
			FROM fleet_enrollment_tokens ORDER BY created_at DESC, id DESC LIMIT 200
		`)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			tok, err := scanEnrollmentToken(rows)
			if err != nil {
				return err
			}
			out = append(out, tok)
		}
		return rows.Err()
	})
	return out, err
}

// LookupActiveEnrollmentToken checks whether tokenHash matches an active, unexpired token.
func (s *Store) LookupActiveEnrollmentToken(ctx context.Context, tokenHash string, now time.Time) (domainfleet.EnrollmentToken, bool, error) {
	var tok domainfleet.EnrollmentToken
	err := s.readConn(ctx, func(conn *sql.Conn) error {
		var scanErr error
		tok, scanErr = scanEnrollmentToken(conn.QueryRowContext(ctx, `
			SELECT id, token_hash, label, cluster, labels_json, max_uses, uses_count, expires_at, created_by, created_at, revoked_at
			FROM fleet_enrollment_tokens WHERE token_hash = ?
		`, tokenHash))
		return scanErr
	})
	if errors.Is(err, sql.ErrNoRows) {
		return domainfleet.EnrollmentToken{}, false, nil
	}
	if err != nil {
		return domainfleet.EnrollmentToken{}, false, err
	}
	if !tok.Active(now) {
		return domainfleet.EnrollmentToken{}, false, nil
	}
	return tok, true, nil
}

// RevokeEnrollmentToken marks an enrollment token revoked so it can no longer enroll nodes.
func (s *Store) RevokeEnrollmentToken(ctx context.Context, id int64, now time.Time) error {
	res, err := s.db.ExecContext(ctx, `UPDATE fleet_enrollment_tokens SET revoked_at = ? WHERE id = ? AND revoked_at IS NULL`, now.UTC().UnixNano(), id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return errs.ErrNotFound
	}
	s.wal.committed()
	return nil
}

// ConsumeEnrollmentAndStoreCred atomically validates & increments the enrollment token,
// rejects duplicate active node_ids with errs.ErrConflict, persists PQ credentials, and upserts fleet_nodes.
func (s *Store) ConsumeEnrollmentAndStoreCred(ctx context.Context, enrollTokenHash string, cred domainfleet.NodeCredential, node domainfleet.Node, now time.Time) error {
	if err := cred.Check(); err != nil {
		return err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	tok, err := scanEnrollmentToken(tx.QueryRowContext(ctx, `
		SELECT id, token_hash, label, cluster, labels_json, max_uses, uses_count, expires_at, created_by, created_at, revoked_at
		FROM fleet_enrollment_tokens WHERE token_hash = ?
	`, enrollTokenHash))
	if errors.Is(err, sql.ErrNoRows) || (err == nil && !tok.Active(now)) {
		return errs.Invalid("Invalid enrollment token", "The enrollment token is unknown, expired, exhausted, or revoked.")
	}
	if err != nil {
		return err
	}

	var existingID int64
	err = tx.QueryRowContext(ctx, `SELECT id FROM fleet_node_credentials WHERE node_id = ? AND revoked_at IS NULL`, string(cred.NodeID)).Scan(&existingID)
	if err == nil {
		return fmt.Errorf("node %q already enrolled: %w", cred.NodeID, errs.ErrConflict)
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return err
	}

	updRes, err := tx.ExecContext(ctx, `
		UPDATE fleet_enrollment_tokens
		SET uses_count = uses_count + 1
		WHERE id = ? AND (max_uses = 0 OR uses_count < max_uses) AND revoked_at IS NULL AND expires_at > ?`,
		tok.ID, now.UTC().UnixNano(),
	)
	if err != nil {
		return err
	}
	if n, _ := updRes.RowsAffected(); n != 1 {
		return errs.Invalid("Invalid enrollment token", "The enrollment token is unknown, expired, exhausted, or revoked.")
	}
	allowInt := 0
	if cred.AllowRemoteActions {
		allowInt = 1
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO fleet_node_credentials (node_id, token_hash, pub_ed25519, pub_mldsa65, pub_hpke, crypto_suite, tls_kex, agent_version, allow_remote_actions, enrolled_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, string(cred.NodeID), cred.TokenHash, cred.Public.Ed25519, cred.Public.MLDSA65, cred.Public.HPKE, cred.CryptoSuite, cred.TLSKex, cred.AgentVersion, allowInt, now.UTC().UnixNano()); err != nil {
		return fmt.Errorf("insert node credentials: %w", err)
	}

	if node.Cluster == "" {
		node.Cluster = tok.Cluster
	}
	if len(node.Labels) == 0 && len(tok.Labels) > 0 {
		node.Labels = tok.Labels
	}
	labelsJSON, _ := json.Marshal(node.Labels)
	capsJSON, _ := json.Marshal(node.Capabilities)
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO fleet_nodes (id, hostname, cluster, labels_json, tetragon_version, kernel_version, caps_json, loss_count, last_seen_ns)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			hostname = excluded.hostname,
			cluster = excluded.cluster,
			labels_json = excluded.labels_json,
			last_seen_ns = excluded.last_seen_ns
	`, string(node.ID), node.Hostname, node.Cluster, string(labelsJSON), node.TetragonVersion, node.KernelVersion, string(capsJSON), int64(node.LossCount), now.UTC().UnixNano()); err != nil {
		return fmt.Errorf("upsert enrolled node: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return err
	}
	s.wal.committed()
	return nil
}

// LookupActiveCredByNode loads the currently active Post-Quantum credentials for nodeID.
func (s *Store) LookupActiveCredByNode(ctx context.Context, nodeID domainfleet.NodeID) (domainfleet.NodeCredential, bool, error) {
	return s.lookupCred(ctx, `SELECT id, node_id, token_hash, pub_ed25519, pub_mldsa65, pub_hpke, crypto_suite, tls_kex, agent_version, allow_remote_actions, enrolled_at, rotated_at, revoked_at FROM fleet_node_credentials WHERE node_id = ? AND revoked_at IS NULL`, string(nodeID))
}

// LookupActiveCredByTokenHash resolves an active node credential from its SHA3-256 bearer token hash.
func (s *Store) LookupActiveCredByTokenHash(ctx context.Context, tokenHash string) (domainfleet.NodeCredential, bool, error) {
	return s.lookupCred(ctx, `SELECT id, node_id, token_hash, pub_ed25519, pub_mldsa65, pub_hpke, crypto_suite, tls_kex, agent_version, allow_remote_actions, enrolled_at, rotated_at, revoked_at FROM fleet_node_credentials WHERE token_hash = ? AND revoked_at IS NULL`, tokenHash)
}

// UpdateNodeTLSKex records the negotiated TLS 1.3 key-exchange curve for an active node.
func (s *Store) UpdateNodeTLSKex(ctx context.Context, nodeID domainfleet.NodeID, tlsKex string) error {
	if tlsKex == "" {
		return nil
	}
	res, err := s.db.ExecContext(ctx, `UPDATE fleet_node_credentials SET tls_kex = ? WHERE node_id = ? AND revoked_at IS NULL AND tls_kex != ?`, tlsKex, string(nodeID), tlsKex)
	if err == nil {
		if n, _ := res.RowsAffected(); n > 0 {
			s.wal.committed()
		}
	}
	return err
}

// RotateNodeCred atomically replaces active credentials using CAS on expectedTokenHash.
func (s *Store) RotateNodeCred(ctx context.Context, nodeID domainfleet.NodeID, expectedTokenHash, newTokenHash string, newPub pqc.PublicIdentity, now time.Time) error {
	if err := newPub.Check(); err != nil {
		return err
	}
	res, err := s.db.ExecContext(ctx, `
		UPDATE fleet_node_credentials SET token_hash = ?, pub_ed25519 = ?, pub_mldsa65 = ?, pub_hpke = ?, rotated_at = ?
		WHERE node_id = ? AND token_hash = ? AND revoked_at IS NULL`,
		newTokenHash, newPub.Ed25519, newPub.MLDSA65, newPub.HPKE, now.UTC().UnixNano(), string(nodeID), expectedTokenHash)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return errs.ErrConflict
	}
	s.wal.committed()
	return nil
}

// RevokeAndDeleteNode revokes active credentials (tombstone) and removes the node's live rows.
func (s *Store) RevokeAndDeleteNode(ctx context.Context, nodeID domainfleet.NodeID, now time.Time) error {
	if err := domainfleet.ValidateNodeID(nodeID); err != nil {
		return err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `UPDATE fleet_node_credentials SET revoked_at = ? WHERE node_id = ? AND revoked_at IS NULL`, now.UTC().UnixNano(), string(nodeID)); err != nil {
		return fmt.Errorf("revoke node credentials: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM fleet_forensics WHERE node_id = ?`, string(nodeID)); err != nil {
		return fmt.Errorf("delete node forensics: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM fleet_policies WHERE node_id = ?`, string(nodeID)); err != nil {
		return fmt.Errorf("delete node policies: %w", err)
	}
	res, err := tx.ExecContext(ctx, `DELETE FROM fleet_nodes WHERE id = ?`, string(nodeID))
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return errs.ErrNotFound
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	s.wal.committed()
	return nil
}

func (s *Store) lookupCred(ctx context.Context, query string, arg any) (domainfleet.NodeCredential, bool, error) {
	var c domainfleet.NodeCredential
	var nid string
	var allowInt int
	var enrolledNs int64
	var rotatedNs, revokedNs sql.NullInt64
	err := s.readConn(ctx, func(conn *sql.Conn) error {
		return conn.QueryRowContext(ctx, query, arg).Scan(&c.ID, &nid, &c.TokenHash, &c.Public.Ed25519, &c.Public.MLDSA65, &c.Public.HPKE, &c.CryptoSuite, &c.TLSKex, &c.AgentVersion, &allowInt, &enrolledNs, &rotatedNs, &revokedNs)
	})
	if errors.Is(err, sql.ErrNoRows) {
		return domainfleet.NodeCredential{}, false, nil
	}
	if err != nil {
		return domainfleet.NodeCredential{}, false, err
	}
	c.NodeID = domainfleet.NodeID(nid)
	c.AllowRemoteActions = allowInt != 0
	c.EnrolledAt = time.Unix(0, enrolledNs).UTC()
	if rotatedNs.Valid {
		t := time.Unix(0, rotatedNs.Int64).UTC()
		c.RotatedAt = &t
	}
	if revokedNs.Valid {
		t := time.Unix(0, revokedNs.Int64).UTC()
		c.RevokedAt = &t
	}
	return c, true, nil
}

func scanEnrollmentToken(sc fleetScanner) (domainfleet.EnrollmentToken, error) {
	var tok domainfleet.EnrollmentToken
	var labelsJSON string
	var expNs, createdNs int64
	var revNs sql.NullInt64
	if err := sc.Scan(&tok.ID, &tok.TokenHash, &tok.Label, &tok.Cluster, &labelsJSON, &tok.MaxUses, &tok.UsesCount, &expNs, &tok.CreatedBy, &createdNs, &revNs); err != nil {
		return domainfleet.EnrollmentToken{}, err
	}
	_ = json.Unmarshal([]byte(labelsJSON), &tok.Labels)
	tok.ExpiresAt = time.Unix(0, expNs).UTC()
	tok.CreatedAt = time.Unix(0, createdNs).UTC()
	if revNs.Valid {
		t := time.Unix(0, revNs.Int64).UTC()
		tok.RevokedAt = &t
	}
	return tok, nil
}
