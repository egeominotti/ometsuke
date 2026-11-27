// Package coordination serializes application operations that may wait for I/O.
package coordination

import "context"

// Gate admits one operation at a time. Construct it with NewGate.
type Gate struct {
	held chan struct{}
}

func NewGate() Gate { return Gate{held: make(chan struct{}, 1)} }

// Acquire waits for the current holder or the caller's cancellation.
func (g Gate) Acquire(ctx context.Context) error {
	select {
	case g.held <- struct{}{}:
		if err := ctx.Err(); err != nil {
			g.Release()
			return err
		}
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (g Gate) Release() { <-g.held }
