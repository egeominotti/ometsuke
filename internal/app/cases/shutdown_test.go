package cases

import (
	"context"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
)

func TestRunShutdownClosesUnprocessedCaseProgress(t *testing.T) {
	s := New(porttest.NewStore(), time.Now, "Ada", nil)
	s.mu.Lock()
	if !s.admitCase(42) {
		s.mu.Unlock()
		t.Fatal("could not admit case")
	}
	s.mu.Unlock()

	done, _ := s.caseProgress(42)
	if done == nil {
		t.Fatal("expected writing channel for admitted case")
	}

	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	_ = s.Run(ctx)

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("unprocessed case progress channel remained open after Run exited")
	}
	if after, _ := s.caseProgress(42); after != nil {
		t.Fatal("stale writing entry remained after Run exited")
	}
}
