//go:build !linux

package e2e

import (
	"testing"
	"time"
)

func labWait(t *testing.T, what string, within time.Duration, ready func() bool) {
	t.Helper()
	end := time.Now().Add(within)
	for !ready() {
		if time.Now().After(end) {
			t.Fatalf("did not observe %s in %s", what, within)
		}
		time.Sleep(70 * time.Millisecond)
	}
}
