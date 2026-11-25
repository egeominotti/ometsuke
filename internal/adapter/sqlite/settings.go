package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

type settingsRepo struct{ tx querier }

func (r settingsRepo) Get(ctx context.Context, key string) (string, error) {
	var v string
	err := r.tx.QueryRowContext(ctx, `SELECT value FROM settings WHERE key = ?`, key).Scan(&v)
	if errors.Is(err, sql.ErrNoRows) {
		return "", fmt.Errorf("setting %q: %w", key, errs.ErrNotFound)
	}
	if err != nil {
		return "", fmt.Errorf("get setting %q: %w", key, err)
	}
	return v, nil
}

func (r settingsRepo) Put(ctx context.Context, key, value string) error {
	if _, err := r.tx.ExecContext(ctx, `INSERT OR REPLACE INTO settings (key, value) VALUES (?, ?)`, key, value); err != nil {
		return fmt.Errorf("put setting %q: %w", key, err)
	}
	return nil
}
