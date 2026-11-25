package porttest

import (
	"context"
	"fmt"

	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

type settingsRepo repos

func (r settingsRepo) Get(_ context.Context, key string) (string, error) {
	v, ok := r.d.settings[key]
	if !ok {
		return "", fmt.Errorf("setting %q: %w", key, errs.ErrNotFound)
	}
	return v, nil
}

func (r settingsRepo) Put(_ context.Context, key, value string) error {
	if r.readOnly {
		return errReadOnly
	}
	r.d.settings[key] = value
	return nil
}
