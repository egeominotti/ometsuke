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
			cluster = excluded.cluster,
			labels_json = excluded.labels_json,
			tetragon_version = excluded.tetragon_version,
			kernel_version = excluded.kernel_version,
			caps_json = excluded.caps_json,
			loss_count = excluded.loss_count,
			last_seen_ns = excluded.last_seen_ns
	`, string(node.ID), node.Hostname, node.Cluster, string(labels), node.TetragonVersion, node.KernelVersion, string(caps), int64(node.LossCount), node.LastSeen.UTC().UnixNano())
	return err
}

// ListNodes returns all known fleet nodes ordered by ID.
func (s *Store) ListNodes(ctx context.Context) ([]domainfleet.Node, error) {
	rows, err := s.reads.QueryContext(ctx, `
		SELECT id, hostname, cluster, labels_json, tetragon_version, kernel_version, caps_json, loss_count, last_seen_ns
		FROM fleet_nodes ORDER BY id ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domainfleet.Node
	for rows.Next() {
		n, err := scanFleetNode(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, rows.Err()
}

// GetNode returns a single fleet node by ID.
func (s *Store) GetNode(ctx context.Context, id domainfleet.NodeID) (domainfleet.Node, error) {
	row := s.reads.QueryRowContext(ctx, `
		SELECT id, hostname, cluster, labels_json, tetragon_version, kernel_version, caps_json, loss_count, last_seen_ns
		FROM fleet_nodes WHERE id = ?
	`, string(id))
	n, err := scanFleetNode(row)
	if errors.Is(err, sql.ErrNoRows) {
		return domainfleet.Node{}, fmt.Errorf("node %q: %w", id, errs.ErrNotFound)
	}
	return n, err
}

// PutDesiredPolicy saves or increments the revision of a hub-managed policy assignment.
func (s *Store) PutDesiredPolicy(ctx context.Context, p domainfleet.DesiredPolicy) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO fleet_policies (name, node_id, yaml_text, mode, revision, sealed_by, reason, updated_ns)
		VALUES (?, ?, ?, ?, 1, ?, ?, ?)
		ON CONFLICT(name, node_id) DO UPDATE SET
			yaml_text = excluded.yaml_text,
			mode = excluded.mode,
			revision = fleet_policies.revision + 1,
			sealed_by = excluded.sealed_by,
			reason = excluded.reason,
			updated_ns = excluded.updated_ns
	`, p.Name, string(p.NodeID), p.YAML, p.Mode, p.SealedBy, p.Reason, p.Updated.UTC().UnixNano())
	return err
}

// ListDesiredPolicies returns policies targeted at nodeID as well as cluster-wide policies (node_id = ”).
func (s *Store) ListDesiredPolicies(ctx context.Context, nodeID domainfleet.NodeID) ([]domainfleet.DesiredPolicy, error) {
	rows, err := s.reads.QueryContext(ctx, `
		SELECT name, node_id, yaml_text, mode, revision, sealed_by, reason, updated_ns
		FROM fleet_policies
		WHERE node_id = '' OR node_id = ?
		ORDER BY name ASC, node_id ASC
	`, string(nodeID))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domainfleet.DesiredPolicy
	for rows.Next() {
		var p domainfleet.DesiredPolicy
		var nid string
		var updatedNs int64
		if err := rows.Scan(&p.Name, &nid, &p.YAML, &p.Mode, &p.Revision, &p.SealedBy, &p.Reason, &updatedNs); err != nil {
			return nil, err
		}
		p.NodeID = domainfleet.NodeID(nid)
		p.Updated = time.Unix(0, updatedNs).UTC()
		out = append(out, p)
	}
	return out, rows.Err()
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
