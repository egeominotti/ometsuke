package fleet

import (
	"sync"
	"time"
)

const maxRateBuckets = 10_000

// RateLimiter enforces a sliding fixed-window request budget per key (IP or node_id).
type RateLimiter struct {
	mu        sync.Mutex
	limit     int
	window    time.Duration
	lastSweep time.Time
	buckets   map[string]*rateBucket
}

type rateBucket struct {
	count   int
	resetAt time.Time
}

// NewRateLimiter creates a thread-safe per-key rate limiter.
func NewRateLimiter(limit int, window time.Duration) *RateLimiter {
	if limit <= 0 {
		limit = 60
	}
	if window <= 0 {
		window = time.Minute
	}
	return &RateLimiter{
		limit:   limit,
		window:  window,
		buckets: make(map[string]*rateBucket, 128),
	}
}

// Allow reports whether key may perform one more operation at now.
func (r *RateLimiter) Allow(key string, now time.Time) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if b, ok := r.buckets[key]; ok {
		if !now.Before(b.resetAt) {
			b.count = 1
			b.resetAt = now.Add(r.window)
			return true
		}
		if b.count >= r.limit {
			return false
		}
		b.count++
		return true
	}
	if len(r.buckets) >= maxRateBuckets {
		if r.lastSweep.IsZero() || now.Sub(r.lastSweep) >= r.window/2 {
			r.lastSweep = now
			for k, b := range r.buckets {
				if !now.Before(b.resetAt) {
					delete(r.buckets, k)
				}
			}
		}
		if len(r.buckets) >= maxRateBuckets {
			return false
		}
	}
	r.buckets[key] = &rateBucket{count: 1, resetAt: now.Add(r.window)}
	return true
}
