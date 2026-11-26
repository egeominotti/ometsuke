package port

import (
	"context"
	"sync"

	"github.com/egeominotti/ometsuke/internal/domain/disclosure"
)

type attemptsKey struct{}

type attemptCounter struct {
	mu      sync.Mutex
	count   int64
	changed func(int64)
}

// CountProviderAttempts scopes the transport count to one call, across SDK and judge retries.
func CountProviderAttempts(ctx context.Context, changed func(int64)) (context.Context, func() int64) {
	counter := &attemptCounter{changed: changed}
	read := func() int64 {
		counter.mu.Lock()
		defer counter.mu.Unlock()
		return counter.count
	}
	return context.WithValue(ctx, attemptsKey{}, counter), read
}

func ProviderHTTPAttempt(ctx context.Context) {
	if counter, ok := ctx.Value(attemptsKey{}).(*attemptCounter); ok {
		counter.mu.Lock()
		defer counter.mu.Unlock()
		counter.count++
		if counter.changed != nil {
			counter.changed(counter.count)
		}
	}
}

// UsageModel lets a configured provider suppress credential collisions in its local label.
func UsageModel(provider any, name string) string {
	if labeled, ok := provider.(interface{ UsageModel(string) string }); ok {
		name = labeled.UsageModel(name)
	}
	return disclosure.ModelLabel(name)
}
