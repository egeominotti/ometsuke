package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/forensics"
)

// CountWatchlist returns the total count of persistent IOC watchlist items without loading rows.
func (s *Store) CountWatchlist(ctx context.Context) (int, error) {
	var n int
	err := s.readConn(ctx, func(conn *sql.Conn) error {
		return conn.QueryRowContext(ctx, `SELECT COUNT(*) FROM ioc_watchlist`).Scan(&n)
	})
	return n, err
}

// ListWatchlist returns all operator-managed persistent IOC indicators.
func (s *Store) ListWatchlist(ctx context.Context) ([]forensics.WatchlistItem, error) {
	out := []forensics.WatchlistItem{}
	err := s.readConn(ctx, func(conn *sql.Conn) error {
		rows, err := conn.QueryContext(ctx,
			`SELECT id, kind, value, label, severity, mitre, source, created_at
			 FROM ioc_watchlist ORDER BY id DESC LIMIT 1000`)
		if err != nil {
			return fmt.Errorf("list ioc watchlist: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			var it forensics.WatchlistItem
			var at int64
			if err := rows.Scan(&it.ID, &it.Kind, &it.Value, &it.Label, &it.Severity, &it.MITRE, &it.Source, &at); err != nil {
				return err
			}
			it.CreatedAt = time.Unix(0, at).UTC()
			out = append(out, it)
		}
		return rows.Err()
	})
	return out, err
}

// UpsertWatchlist validates and stores one or more persistent IOC indicators.
func (s *Store) UpsertWatchlist(ctx context.Context, items []forensics.WatchlistItem) ([]forensics.WatchlistItem, error) {
	now := time.Now().UTC()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback() //nolint:errcheck
	saved := make([]forensics.WatchlistItem, 0, len(items))
	for _, raw := range items {
		it, err := forensics.ValidateWatchlistItem(raw)
		if err != nil {
			return nil, err
		}
		at := now
		if !it.CreatedAt.IsZero() {
			at = it.CreatedAt.UTC()
		}
		var createdNs int64
		err = tx.QueryRowContext(ctx,
			`INSERT INTO ioc_watchlist (kind, value, label, severity, mitre, source, created_at)
			 VALUES (?, ?, ?, ?, ?, ?, ?)
			 ON CONFLICT(kind, value) DO UPDATE SET
			   label=excluded.label, severity=excluded.severity, mitre=excluded.mitre, source=excluded.source
			 RETURNING id, created_at`,
			it.Kind, it.Value, it.Label, it.Severity, it.MITRE, it.Source, at.UnixNano(),
		).Scan(&it.ID, &createdNs)
		if err != nil {
			return nil, fmt.Errorf("upsert ioc %s=%s: %w", it.Kind, it.Value, err)
		}
		it.CreatedAt = time.Unix(0, createdNs).UTC()
		saved = append(saved, it)
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	s.wal.committed()
	return saved, nil
}

// DeleteWatchlistItem removes one indicator by ID and reports whether a row was deleted.
func (s *Store) DeleteWatchlistItem(ctx context.Context, id int64) (bool, error) {
	res, err := s.db.ExecContext(ctx, `DELETE FROM ioc_watchlist WHERE id = ?`, id)
	if err != nil {
		return false, fmt.Errorf("delete watchlist item: %w", err)
	}
	n, _ := res.RowsAffected()
	if n > 0 {
		s.wal.committed()
	}
	return n > 0, nil
}
