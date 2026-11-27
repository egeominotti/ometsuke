package sqlite

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

func TestNestedSnapshotsReturnWhenEveryReaderIsInUse(t *testing.T) {
	s := openInternal(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	inside := make(chan struct{}, readConns)
	nest := make(chan struct{})
	unhold := make(chan struct{})
	outer := make(chan error, readConns)
	inner := make(chan error, readConns)
	var workers sync.WaitGroup
	release := sync.OnceFunc(func() { close(unhold) })
	defer func() { cancel(); release(); workers.Wait() }()
	for range readConns {
		workers.Go(func() {
			outer <- s.Read(ctx, func(r port.Repos) error {
				if err := listContainersOf(r); err != nil {
					return err
				}
				inside <- struct{}{}
				select {
				case <-nest:
				case <-ctx.Done():
					return ctx.Err()
				}
				inner <- s.Read(ctx, listContainersOf)
				<-unhold
				return listContainersOf(r)
			})
		})
	}
	for range readConns {
		select {
		case <-inside:
		case err := <-outer:
			t.Fatalf("starting outer read: %v", err)
		}
	}
	// A caller with its own deadline can still wait for an outer snapshot
	// to finish. All outer transactions must remain readable meanwhile.
	patient, stop := context.WithTimeout(ctx, 15*time.Second)
	defer stop()
	next := make(chan error, 1)
	workers.Go(func() { next <- s.Read(patient, listContainersOf) })
	waitFor(t, func() bool { return s.reads.Stats().WaitCount > 0 })
	close(nest)
	timeout := time.NewTimer(8 * time.Second)
	defer timeout.Stop()
	for range readConns {
		select {
		case err := <-inner:
			if !errors.Is(err, errs.ErrUnavailable) {
				t.Fatalf("acquiring another reader from the occupied pool: %v", err)
			}
		case <-timeout.C:
			t.Fatal("nested snapshots still waiting for their own reader slots")
		}
	}
	release()
	for range readConns {
		if err := <-outer; err != nil {
			t.Fatalf("active snapshot expired while a nested read waited: %v", err)
		}
	}
	if err := <-next; err != nil {
		t.Fatalf("reader with time left on its deadline failed: %v", err)
	}
}
