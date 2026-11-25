package systemone

import (
	"context"
	"time"
)

// WithClock returns c reading the time from now and waiting with sleep, so
// that tests of the retries do not wait for real.
func WithClock(c Client, now func() time.Time, sleep func(context.Context, time.Duration) error) Client {
	c.now, c.sleep = now, sleep
	return c
}
