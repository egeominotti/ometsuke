package sqlite

import (
	"context"
	"fmt"
	"strings"

	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

// containerColumns are the tables that carry a container ID, and its column:
// entries too, so a ledger written before every event recorded its process
// still finds a container seen only in entries.
var containerColumns = [][2]string{{"entries", "container_id"}, {"processes", "container_id"}, {"containers", "id"}}

// Match finds the IDs ref names (ledger.NamesContainer) with work bounded by
// limit, whatever the size of the ledger. The IDs that start with ref lie in
// [ref, prefixEnd(ref)); each table gives its first limit distinct ones by a
// loose index scan, one index step per ID. The stored IDs that ref starts
// with are its prefixes of at least ledger.MinContainerIDLength characters,
// each probed by index.
func (r containerRepo) Match(ctx context.Context, ref ledger.ContainerID, limit int) ([]ledger.ContainerID, error) {
	if limit <= 0 {
		return nil, fmt.Errorf("container match limit %d: %w", limit, errs.ErrInvalid)
	}
	if _, err := ledger.ParseContainerRef(string(ref)); err != nil || ledger.ContainerID(strings.ToLower(string(ref))) != ref {
		return nil, fmt.Errorf("container match of %q, which is not a parsed reference: %w", ref, errs.ErrInvalid)
	}
	query, args := matchQuery(ref, limit)
	rows, err := r.tx.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("match container %q: %w", ref, err)
	}
	defer rows.Close()
	var out []ledger.ContainerID
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("match container %q: %w", ref, err)
		}
		out = append(out, ledger.ContainerID(id))
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("match container %q: %w", ref, err)
	}
	return out, nil
}

// matchQuery builds Match's statement. ?1 and ?2 bound the range, ?3 is the
// limit and the prefixes follow.
func matchQuery(ref ledger.ContainerID, limit int) (string, []any) {
	args := []any{string(ref), prefixEnd(string(ref)), limit}
	var values []string
	for n := ledger.MinContainerIDLength; n <= len(ref); n++ {
		args = append(args, string(ref[:n]))
		values = append(values, fmt.Sprintf("(?%d)", len(args)))
	}
	var ctes, selects, exists []string
	for i, tc := range containerColumns {
		table, col := tc[0], tc[1]
		ctes = append(ctes, fmt.Sprintf(`r%d(id) AS (
  SELECT MIN(%[2]s) FROM %[3]s WHERE %[2]s >= ?1 AND %[2]s < ?2
  UNION ALL
  SELECT (SELECT MIN(%[2]s) FROM %[3]s WHERE %[2]s > r%[1]d.id AND %[2]s < ?2) FROM r%[1]d WHERE r%[1]d.id IS NOT NULL
  LIMIT ?3)`, i, col, table))
		selects = append(selects, fmt.Sprintf("SELECT id FROM r%d", i))
		exists = append(exists, fmt.Sprintf("EXISTS (SELECT 1 FROM %s WHERE %s = p.column1)", table, col))
	}
	selects = append(selects, "SELECT p.column1 FROM (VALUES "+strings.Join(values, ", ")+") AS p WHERE "+strings.Join(exists, " OR "))
	return "WITH RECURSIVE " + strings.Join(ctes, ",\n") + "\nSELECT id FROM (" + strings.Join(selects, "\nUNION ") +
		") WHERE id IS NOT NULL AND id <> '' ORDER BY id LIMIT ?3", args
}

// prefixEnd is the least string greater than every string that starts with
// p, in SQLite's byte order: p with its last byte raised by one. p holds hex
// digits only (ledger.ParseContainerRef), so that byte cannot overflow.
func prefixEnd(p string) string {
	return p[:len(p)-1] + string(rune(p[len(p)-1]+1))
}
