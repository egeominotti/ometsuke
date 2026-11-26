package view_test

import (
	"context"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/app/view"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

// TestReadsDoNotWaitForAWrite holds a unit of work that writes open, as
// ingest does while it stores a batch, and asks every read question
// meanwhile: none may wait for the write to end.
func TestReadsDoNotWaitForAWrite(t *testing.T) {
	uow := porttest.NewStore()
	kprobe := seed(t, uow)
	v := view.New(uow)

	writing, release := make(chan struct{}), make(chan struct{})
	done := make(chan error, 1)
	go func() {
		done <- uow.Do(context.Background(), func(port.Repos) error {
			close(writing)
			<-release
			return nil
		})
	}()
	<-writing
	defer func() {
		close(release)
		if err := <-done; err != nil {
			t.Errorf("Do: %v", err)
		}
	}()

	ctx := context.Background()
	for name, read := range map[string]func() error{
		"Entries":    func() error { _, err := v.Entries(ctx, ledger.Query{}); return err },
		"Entry":      func() error { _, err := v.Entry(ctx, kprobe.ID); return err },
		"Tree":       func() error { _, err := v.Tree(ctx, cid); return err },
		"Containers": func() error { _, err := v.Containers(ctx); return err },
		"Density":    func() error { _, err := v.Density(ctx, 0, 0); return err },
		"DensityNow": func() error { _, err := v.DensityNow(ctx, 0, 0); return err },
	} {
		got := make(chan error, 1)
		go func() { got <- read() }()
		select {
		case err := <-got:
			if err != nil {
				t.Errorf("%s: %v", name, err)
			}
		case <-time.After(2 * time.Second):
			t.Fatalf("%s waited for the write to end", name)
		}
	}
}
