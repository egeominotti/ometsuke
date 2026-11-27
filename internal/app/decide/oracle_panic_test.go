package decide

import (
	"context"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/decision"
)

func TestJudgmentCachePanicUnblocksCoalescedWaiters(t *testing.T) {
	var c judgmentCache
	pin := decision.JudgePin{Name: "jev", Version: "v1"}
	key := cacheKey{pin: pin, proposition: "q"}
	entered := make(chan struct{})
	release := make(chan struct{})
	panicked := make(chan any, 1)

	go func() {
		defer func() { panicked <- recover() }()
		c.answer(t.Context(), key, time.Now, func() decision.Judgment {
			close(entered)
			<-release
			panic("judge blew up")
		})
	}()

	<-entered
	waiterDone := make(chan decision.Judgment, 1)
	go func() {
		waiterDone <- c.answer(t.Context(), key, time.Now, func() decision.Judgment {
			return decision.Judgment{Judged: true, Pin: pin}
		})
	}()

	time.Sleep(10 * time.Millisecond)
	close(release)

	if r := <-panicked; r == nil {
		t.Fatal("expected panic from first caller")
	}
	select {
	case got := <-waiterDone:
		if got.Judged || got.Why != "no-answer" {
			t.Fatalf("waiter got %+v, want unjudged no-answer", got)
		}
	case <-time.After(time.Second):
		t.Fatal("coalesced waiter deadlocked after ask panic")
	}

	got := c.answer(context.Background(), key, time.Now, func() decision.Judgment {
		return decision.Judgment{Judged: true, Pin: pin, Probability: 0.9}
	})
	if !got.Judged {
		t.Fatalf("cache stayed poisoned after panic: %+v", got)
	}
}
