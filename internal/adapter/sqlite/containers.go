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
