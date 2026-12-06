package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"slices"
	"strings"
	"time"

	domainfleet "github.com/egeominotti/ometsuke/internal/domain/fleet"
)

// QueryNodesPage returns a cursor-paginated slice of fleet nodes plus global aggregate counts
// suitable for infinite-scale fleets (100..100,000+ nodes).
func (s *Store) QueryNodesPage(ctx context.Context, q domainfleet.NodeQuery, now time.Time) (domainfleet.NodePage, error) {
	limit := q.Limit
	if limit <= 0 {
		limit = 100
	} else if limit > 500 {
		limit = 500
	}
	staleCutoff := now.UTC().Add(-domainfleet.StaleAfter).UnixNano()

	summary, err := s.fleetSummary(ctx, staleCutoff, q.AllowedClusters)
	if err != nil {
		return domainfleet.NodePage{}, err
	}

	var where []string
	var args []any
	if len(q.AllowedClusters) > 0 {
		ph := make([]string, 0, len(q.AllowedClusters))
		for _, ac := range q.AllowedClusters {
			if c := strings.TrimSpace(ac); c != "" {
				ph = append(ph, "?")
				args = append(args, c)
			}
		}
		if len(ph) > 0 {
			where = append(where, "n.cluster IN ("+strings.Join(ph, ",")+")")
		} else {
			where = append(where, "1 = 0")
		}
	}
	if needle := strings.TrimSpace(q.Q); needle != "" {
		like := "%" + strings.ToLower(needle) + "%"
		where = append(where, "(LOWER(n.id) LIKE ? OR LOWER(n.hostname) LIKE ? OR LOWER(n.cluster) LIKE ? OR LOWER(n.kernel_version) LIKE ?)")
		args = append(args, like, like, like, like)
	}
	if cl := strings.TrimSpace(q.Cluster); cl != "" {
		where = append(where, "n.cluster = ?")
		args = append(args, cl)
	}
	switch strings.ToLower(strings.TrimSpace(q.Status)) {
	case "online":
		where = append(where, "n.last_seen_ns >= ? AND n.loss_count = 0")
		args = append(args, staleCutoff)
	case "degraded":
		where = append(where, "n.last_seen_ns >= ? AND n.loss_count > 0")
		args = append(args, staleCutoff)
	case "offline":
		where = append(where, "n.last_seen_ns < ?")
		args = append(args, staleCutoff)
	}
	if q.Cursor != "" {
		where = append(where, "n.id > ?")
		args = append(args, q.Cursor)
	}

	sqlQuery := `
		SELECT n.id, n.hostname, n.cluster, n.labels_json, n.tetragon_version, n.kernel_version, n.caps_json, n.loss_count, n.last_seen_ns,
		       COALESCE(c.crypto_suite, ''), COALESCE(c.tls_kex, ''), COALESCE(c.agent_version, ''), COALESCE(c.allow_remote_actions, 0),
		       COALESCE(f.dfir_risk_score, 0), COALESCE(f.hardening_score, 0)
		FROM fleet_nodes n
		LEFT JOIN fleet_node_credentials c ON c.node_id = n.id AND c.revoked_at IS NULL
		LEFT JOIN fleet_forensics f ON f.node_id = n.id`
	if len(where) > 0 {
		sqlQuery += " WHERE " + strings.Join(where, " AND ")
	}
	sqlQuery += " ORDER BY n.id ASC LIMIT ?"
	args = append(args, limit+1)

	nodes := make([]domainfleet.Node, 0, min(limit, 64))
	err = s.readConn(ctx, func(conn *sql.Conn) error {
		rows, err := conn.QueryContext(ctx, sqlQuery, args...)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var n domainfleet.Node
			var id, labelsJSON, capsJSON string
			var loss, lastSeenNs int64
			var allowInt int
			if err := rows.Scan(&id, &n.Hostname, &n.Cluster, &labelsJSON, &n.TetragonVersion, &n.KernelVersion, &capsJSON, &loss, &lastSeenNs,
				&n.CryptoSuite, &n.TLSKex, &n.AgentVersion, &allowInt, &n.DFIRRiskScore, &n.HardeningScore); err != nil {
				return err
			}
			n.ID = domainfleet.NodeID(id)
			n.LossCount = uint64(max(loss, 0))
			n.LastSeen = time.Unix(0, lastSeenNs).UTC()
			n.Status = domainfleet.ComputeStatus(n.LastSeen, now.UTC(), n.LossCount)
			n.AllowRemoteActions = allowInt != 0
			_ = json.Unmarshal([]byte(labelsJSON), &n.Labels)
			_ = json.Unmarshal([]byte(capsJSON), &n.Capabilities)
			nodes = append(nodes, n)
		}
		return rows.Err()
	})
	if err != nil {
		return domainfleet.NodePage{}, err
	}

	nextCursor := ""
	if len(nodes) > limit {
		nodes = nodes[:limit]
		nextCursor = string(nodes[len(nodes)-1].ID)
	}
	return domainfleet.NodePage{Nodes: nodes, NextCursor: nextCursor, Summary: summary}, nil
}

func (s *Store) fleetSummary(ctx context.Context, staleCutoff int64, allowedClusters []string) (domainfleet.FleetSummary, error) {
	sum := domainfleet.FleetSummary{Clusters: []string{}}
	args := []any{staleCutoff, staleCutoff, staleCutoff}
	whereClause := ""
	clusterWhere := "WHERE cluster != ''"
	var clusterArgs []any
	if len(allowedClusters) > 0 {
		ph := make([]string, 0, len(allowedClusters))
		for _, ac := range allowedClusters {
			if c := strings.TrimSpace(ac); c != "" {
				ph = append(ph, "?")
				args = append(args, c)
				clusterArgs = append(clusterArgs, c)
			}
		}
		if len(ph) > 0 {
			inExpr := strings.Join(ph, ",")
			whereClause = " WHERE n.cluster IN (" + inExpr + ")"
			clusterWhere = "WHERE cluster != '' AND cluster IN (" + inExpr + ")"
		} else {
			whereClause = " WHERE 1 = 0"
			clusterWhere = "WHERE 1 = 0"
		}
	}
	err := s.readConn(ctx, func(conn *sql.Conn) error {
		err := conn.QueryRowContext(ctx, `
			SELECT
				COUNT(*),
				COALESCE(SUM(CASE WHEN n.last_seen_ns >= ? AND n.loss_count = 0 THEN 1 ELSE 0 END), 0),
				COALESCE(SUM(CASE WHEN n.last_seen_ns >= ? AND n.loss_count > 0 THEN 1 ELSE 0 END), 0),
				COALESCE(SUM(CASE WHEN n.last_seen_ns < ? THEN 1 ELSE 0 END), 0),
				COALESCE(SUM(CASE WHEN c.crypto_suite LIKE '%mldsa65%' THEN 1 ELSE 0 END), 0)
			FROM fleet_nodes n
			LEFT JOIN fleet_node_credentials c ON c.node_id = n.id AND c.revoked_at IS NULL`+whereClause, args...).Scan(&sum.Total, &sum.Online, &sum.Degraded, &sum.Offline, &sum.PQHybrid)
		if err != nil && err != sql.ErrNoRows {
			return err
		}
		rows, err := conn.QueryContext(ctx, `SELECT DISTINCT cluster FROM fleet_nodes `+clusterWhere+` ORDER BY cluster ASC LIMIT 500`, clusterArgs...)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var c string
			if err := rows.Scan(&c); err == nil && c != "" {
				sum.Clusters = append(sum.Clusters, c)
			}
		}
		return rows.Err()
	})
	if err != nil {
		return sum, err
	}
	slices.Sort(sum.Clusters)
	return sum, nil
}

// ListDesiredPoliciesForNode returns global, cluster-matched, and node-specific desired policies.
func (s *Store) ListDesiredPoliciesForNode(ctx context.Context, nodeID domainfleet.NodeID, cluster string) ([]domainfleet.DesiredPolicy, error) {
	out := []domainfleet.DesiredPolicy{}
	err := s.readConn(ctx, func(conn *sql.Conn) error {
		rows, err := conn.QueryContext(ctx, `
			SELECT name, node_id, cluster, yaml_text, mode, revision, sealed_by, reason, updated_ns
			FROM fleet_policies
			WHERE (node_id = '' AND cluster = '') OR (node_id = '' AND cluster != '' AND cluster = ?) OR node_id = ?
			ORDER BY name ASC, cluster ASC, node_id ASC
		`, cluster, string(nodeID))
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var p domainfleet.DesiredPolicy
			var nid string
			var updatedNs int64
			if err := rows.Scan(&p.Name, &nid, &p.Cluster, &p.YAML, &p.Mode, &p.Revision, &p.SealedBy, &p.Reason, &updatedNs); err != nil {
				return err
			}
			p.NodeID = domainfleet.NodeID(nid)
			p.Updated = time.Unix(0, updatedNs).UTC()
			out = append(out, p)
		}
		return rows.Err()
	})
	return out, err
}

// UpsertRemoteContainer records container metadata forwarded by a remote node agent.
func (s *Store) UpsertRemoteContainer(ctx context.Context, nodeID string, meta domainfleet.ContainerMeta) error {
	if meta.ID == "" {
		return nil
	}
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO containers (id, name, image, node) VALUES (?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET name = excluded.name, image = excluded.image, node = excluded.node
	`, meta.ID, meta.Name, meta.Image, nodeID)
	if err == nil {
		s.wal.committed()
	}
	return err
}
