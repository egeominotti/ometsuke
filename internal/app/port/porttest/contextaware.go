package porttest

import (
	"context"

	"github.com/egeominotti/ometsuke/internal/app/port"
)

// contextAware is a UnitOfWork that, like a real transaction, refuses to start
// on a context that is already done.
type contextAware struct{ port.UnitOfWork }

// ContextAware wraps u so that Do fails with ctx.Err() when ctx is already
// done, as a database transaction does. Otherwise it behaves like u.
func ContextAware(u port.UnitOfWork) port.UnitOfWork {
	return contextAware{u}
}

func (c contextAware) Do(ctx context.Context, fn func(port.Repos) error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return c.UnitOfWork.Do(ctx, fn)
}
