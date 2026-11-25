package systemone

import (
	"math/rand/v2"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// maxAttempts is the most requests one Ask sends.
const maxAttempts = 3

// backoffs are the waits before the second and later attempts, as the MCP
// package the maintainer uses waits (external-apis section 3). With three
// attempts the last is never reached; it is kept so that the schedule
// reads as the package's does.
var backoffs = [...]time.Duration{500 * time.Millisecond, time.Second, 2 * time.Second}

// retryable reports whether a status is worth another attempt: a timeout,
// a conflict, a rate limit or the server's own failure.
func retryable(status int) bool {
	switch status {
	case http.StatusRequestTimeout, http.StatusConflict, http.StatusTooManyRequests:
		return true
	}
	return status >= 500 && status <= 599
}

// backoff is the wait after attempt fails: its step of backoffs plus up to
// a quarter of it at random, so that many waiting callers do not return in
// step, and at least what the judge asked with Retry-After.
func backoff(attempt int, asked time.Duration) time.Duration {
	d := backoffs[min(max(attempt, 1), len(backoffs))-1]
	return max(d+rand.N(d/4), asked)
}

// retryAfter reads a Retry-After header: whole seconds or an HTTP date.
// Anything else, a date passed and no header are no wait.
func retryAfter(h string, now time.Time) time.Duration {
	h = strings.TrimSpace(h)
	if h == "" {
		return 0
	}
	if s, err := strconv.ParseInt(h, 10, 64); err == nil {
		if s <= 0 {
			return 0
		}
		return time.Duration(min(s, int64(time.Hour/time.Second))) * time.Second
	}
	if t, err := http.ParseTime(h); err == nil {
		return max(min(t.Sub(now), time.Hour), 0)
	}
	return 0
}
