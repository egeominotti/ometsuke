package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

type containerRepo struct{ tx querier }

func (r containerRepo) Put(ctx context.Context, c ledger.Container) error {
	_, err := r.tx.ExecContext(ctx,
		`INSERT OR REPLACE INTO containers (id, name, image) VALUES (?, ?, ?)`,
		string(c.ID), c.Name, c.Image)
	if err != nil {
		return fmt.Errorf("put container %q: %w", c.ID, err)
	}
	return nil
}

func (r containerRepo) Get(ctx context.Context, id ledger.ContainerID) (ledger.Container, error) {
	c := ledger.Container{ID: id}
	err := r.tx.QueryRowContext(ctx, `SELECT name, image FROM containers WHERE id = ?`, string(id)).
		Scan(&c.Name, &c.Image)
	if errors.Is(err, sql.ErrNoRows) {
		return ledger.Container{}, fmt.Errorf("container %q: %w", id, errs.ErrNotFound)
	}
	if err != nil {
		return ledger.Container{}, fmt.Errorf("get container %q: %w", id, err)
	}
	return c, nil
}

// List joins the container IDs of processes and of stored containers with
// their descriptions: named ones first by name, then the unnamed by ID.
func (r containerRepo) List(ctx context.Context) ([]ledger.Container, error) {
	rows, err := r.tx.QueryContext(ctx, `
SELECT ids.id, COALESCE(c.name, ''), COALESCE(c.image, '')
FROM (SELECT container_id AS id FROM processes WHERE container_id <> ''
      UNION
      SELECT id FROM containers WHERE id <> '') AS ids
LEFT JOIN containers c ON c.id = ids.id
ORDER BY COALESCE(c.name, '') = '', c.name, ids.id`)
	if err != nil {
		return nil, fmt.Errorf("list containers: %w", err)
	}
	defer rows.Close()
	var out []ledger.Container
	for rows.Next() {
		var id string
		var c ledger.Container
		if err := rows.Scan(&id, &c.Name, &c.Image); err != nil {
			return nil, fmt.Errorf("list containers: %w", err)
		}
		c.ID = ledger.ContainerID(id)
		out = append(out, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list containers: %w", err)
	}
	return out, nil
}
