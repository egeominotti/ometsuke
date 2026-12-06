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
)

// UpsertNode stores or updates a managed fleet node's latest heartbeat.
func (s *Store) UpsertNode(ctx context.Context, node domainfleet.Node) error {
	labels, err := json.Marshal(node.Labels)
	if err != nil {
		return err
	}
	caps, err := json.Marshal(node.Capabilities)
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, `
		INSERT INTO fleet_nodes (id, hostname, cluster, labels_json, tetragon_version, kernel_version, caps_json, loss_count, last_seen_ns)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			hostname = excluded.hostname,
			cluster = CASE WHEN fleet_nodes.cluster != '' THEN fleet_nodes.cluster ELSE excluded.cluster END,
			labels_json = CASE WHEN excluded.labels_json IN ('', '{}', 'null') AND fleet_nodes.labels_json NOT IN ('', '{}', 'null') THEN fleet_nodes.labels_json ELSE excluded.labels_json END,
			tetragon_version = excluded.tetragon_version,
			kernel_version = excluded.kernel_version,
			caps_json = excluded.caps_json,
			loss_count = excluded.loss_count,
			last_seen_ns = excluded.last_seen_ns
	`, string(node.ID), node.Hostname, node.Cluster, string(labels), node.TetragonVersion, node.KernelVersion, string(caps), int64(node.LossCount), node.LastSeen.UTC().UnixNano())
	if err == nil {
		s.wal.committed()
	}
	return err
}

// ListNodes returns all known fleet nodes ordered by ID.
func (s *Store) ListNodes(ctx context.Context) ([]domainfleet.Node, error) {
	var out []domainfleet.Node
	err := s.readConn(ctx, func(conn *sql.Conn) error {
		rows, err := conn.QueryContext(ctx, `
			SELECT id, hostname, cluster, labels_json, tetragon_version, kernel_version, caps_json, loss_count, last_seen_ns
			FROM fleet_nodes ORDER BY id ASC
		`)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			n, err := scanFleetNode(rows)
			if err != nil {
				return err
			}
			out = append(out, n)
		}
		return rows.Err()
	})
	return out, err
}

// GetNode returns a single fleet node by ID.
func (s *Store) GetNode(ctx context.Context, id domainfleet.NodeID) (domainfleet.Node, error) {
	var n domainfleet.Node
	err := s.readConn(ctx, func(conn *sql.Conn) error {
		row := conn.QueryRowContext(ctx, `
			SELECT id, hostname, cluster, labels_json, tetragon_version, kernel_version, caps_json, loss_count, last_seen_ns
			FROM fleet_nodes WHERE id = ?
		`, string(id))
		var scanErr error
		n, scanErr = scanFleetNode(row)
		return scanErr
	})
	if errors.Is(err, sql.ErrNoRows) {
		return domainfleet.Node{}, fmt.Errorf("node %q: %w", id, errs.ErrNotFound)
	}
	return n, err
}

// HasPQCredForNode reports whether nodeID has ever been enrolled with PQ credentials
// (including revoked tombstones) so legacy shared tokens cannot impersonate revoked PQ nodes.
func (s *Store) HasPQCredForNode(ctx context.Context, nodeID domainfleet.NodeID) (bool, error) {
	var exists int
	err := s.readConn(ctx, func(conn *sql.Conn) error {
		return conn.QueryRowContext(ctx, `SELECT 1 FROM fleet_node_credentials WHERE node_id = ? LIMIT 1`, string(nodeID)).Scan(&exists)
	})
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

// PutDesiredPolicy saves or increments the revision of a hub-managed policy assignment.
func (s *Store) PutDesiredPolicy(ctx context.Context, p domainfleet.DesiredPolicy) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO fleet_policies (name, node_id, cluster, yaml_text, mode, revision, sealed_by, reason, updated_ns)
		VALUES (?, ?, ?, ?, ?, 1, ?, ?, ?)
		ON CONFLICT(name, node_id, cluster) DO UPDATE SET
			yaml_text = excluded.yaml_text,
			mode = excluded.mode,
			revision = fleet_policies.revision + 1,
			sealed_by = excluded.sealed_by,
			reason = excluded.reason,
			updated_ns = excluded.updated_ns
	`, p.Name, string(p.NodeID), p.Cluster, p.YAML, p.Mode, p.SealedBy, p.Reason, p.Updated.UTC().UnixNano())
	if err == nil {
		s.wal.committed()
	}
	return err
}

// ListDesiredPolicies returns policies targeted at nodeID as well as cluster-wide policies.
func (s *Store) ListDesiredPolicies(ctx context.Context, nodeID domainfleet.NodeID) ([]domainfleet.DesiredPolicy, error) {
	cluster := ""
	if n, err := s.GetNode(ctx, nodeID); err == nil {
		cluster = n.Cluster
	}
	return s.ListDesiredPoliciesForNode(ctx, nodeID, cluster)
}

type fleetScanner interface {
	Scan(dest ...any) error
}

func scanFleetNode(sc fleetScanner) (domainfleet.Node, error) {
	var n domainfleet.Node
	var id, labelsJSON, capsJSON string
	var loss, lastSeenNs int64
	if err := sc.Scan(&id, &n.Hostname, &n.Cluster, &labelsJSON, &n.TetragonVersion, &n.KernelVersion, &capsJSON, &loss, &lastSeenNs); err != nil {
		return domainfleet.Node{}, err
	}
	n.ID = domainfleet.NodeID(id)
	n.LossCount = uint64(max(loss, 0))
	n.LastSeen = time.Unix(0, lastSeenNs).UTC()
	_ = json.Unmarshal([]byte(labelsJSON), &n.Labels)
	_ = json.Unmarshal([]byte(capsJSON), &n.Capabilities)
	return n, nil
}
