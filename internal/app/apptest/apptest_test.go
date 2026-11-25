package apptest_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/app"
	"github.com/egeominotti/ometsuke/internal/app/apptest"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

var (
	_ app.Viewer = (*apptest.Viewer)(nil)
	_ app.Feed   = (*apptest.Feed)(nil)
)

func TestSubscriptionSendThenDrop(t *testing.T) {
	s := apptest.NewSubscription()
	e := ledger.Entry{ID: "a"}
	s.Send(e)
	s.Drop()
	got, ok := <-s.C()
	if !ok || got.ID != "a" {
		t.Fatalf("first receive = %v, %v", got.ID, ok)
	}
	if _, ok := <-s.C(); ok {
		t.Fatal("channel should be closed after Drop")
	}
	if !s.Dropped() {
		t.Fatal("Dropped = false after Drop")
	}
	s.Close() // after Drop: must not panic
	s.Send(e) // after the end: ignored
}

func TestSubscriptionCloseIsIdempotent(t *testing.T) {
	s := apptest.NewSubscription()
	s.Close()
	s.Close()
	s.Drop()
	if !s.Closed() || s.Dropped() {
		t.Fatalf("Closed=%v Dropped=%v, want true false", s.Closed(), s.Dropped())
	}
	select {
	case _, ok := <-s.C():
		if ok {
			t.Fatal("unexpected entry")
		}
	case <-time.After(time.Second):
		t.Fatal("channel not closed")
	}
}

func TestViewerRecordsLastQueryConcurrently(t *testing.T) {
	v := &apptest.Viewer{}
	var wg sync.WaitGroup
	for i := range 8 {
		wg.Go(func() {
			_, _ = v.Entries(context.Background(), ledger.Query{Limit: i})
			_ = v.LastQuery()
		})
	}
	wg.Wait()
}
