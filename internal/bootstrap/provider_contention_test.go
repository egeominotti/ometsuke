package bootstrap

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestCanceledProviderEditLeavesTheWriterQueue(t *testing.T) {
	p, edit := providerFixture(t)
	preparing, release := make(chan struct{}), make(chan struct{})
	p.prepare = func(a, b Config) (func(), error) {
		close(preparing)
		<-release
		return func() {}, nil
	}
	saved := make(chan error, 1)
	go func() {
		_, err := p.SaveProviders(t.Context(), edit)
		saved <- err
	}()
	<-preparing
	defer func() {
		close(release)
		if err := <-saved; err != nil {
			t.Error(err)
		}
	}()
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() {
		_, err := p.SaveProviders(ctx, edit)
		done <- err
	}()
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("queued edit returned %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("canceled provider edit remained queued behind a slow save")
	}
}
