package sqlite

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/app/view"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

// The budget of TestWALStaysBoundedUnderReaders.
const (
	walBound       = 64 << 20
	writerStallP99 = 200 * time.Millisecond
	walBatch       = 500
	walReaders     = 8
)

// TestWALStaysBoundedUnderReaders ingests walEntries (300,000; 60,000 under
// the race detector, which slows it about tenfold) in batches of 500,
// as ingest does, while 8 viewers read without a pause, and checks that the
// -wal file never passes 64 MB and that 99% of the batches take at most
// 200 ms, checkpoints included (not under the race detector). Without the checkpoints the file grows
// with all that is written (hundreds of MB).
func TestWALStaysBoundedUnderReaders(t *testing.T) {
	if testing.Short() {
		t.Skip("long: ingests up to 300,000 entries")
	}
	path := filepath.Join(t.TempDir(), "ometsuke.db")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()

	var stop atomic.Bool
	var wg sync.WaitGroup
	var maxWAL atomic.Int64
	wg.Go(func() {
		for !stop.Load() {
			if fi, err := os.Stat(path + "-wal"); err == nil && fi.Size() > maxWAL.Load() {
				maxWAL.Store(fi.Size())
			}
			time.Sleep(time.Millisecond)
		}
	})
	v := view.New(s)
	var reads atomic.Int64
	for range walReaders {
		wg.Go(func() {
			for !stop.Load() {
				page, err := v.Entries(ctx, ledger.Query{})
				if err == nil && len(page.Entries) > 0 {
					_, err = v.Entry(ctx, page.Entries[0].ID)
				}
				if err != nil {
					t.Errorf("read: %v", err)
					return
				}
				reads.Add(1)
			}
		})
	}

	start := time.Now()
	var stalls []time.Duration
	for b := range walEntries / walBatch {
		es := walBatchOf(t, b)
		t0 := time.Now()
		err := s.Do(ctx, func(r port.Repos) error {
			if err := porttest.AddEntries(ctx, r.Entries(), es...); err != nil {
				return err
			}
			return r.Processes().Upsert(ctx, ledger.ProcessUpdates(es))
		})
		if err != nil {
			t.Fatalf("batch %d: %v", b, err)
		}
		stalls = append(stalls, time.Since(t0))
	}
	elapsed := time.Since(start)
	stop.Store(true)
	wg.Wait()

	slices.Sort(stalls)
	p99 := stalls[len(stalls)*99/100]
	t.Logf("%.0f entries/s, %d reads; -wal at most %.1f MB; batch p50 %v, p99 %v, max %v; %d checkpoints, the longest %v",
		walEntries/elapsed.Seconds(), reads.Load(), float64(maxWAL.Load())/(1<<20),
		stalls[len(stalls)/2], p99, stalls[len(stalls)-1], s.wal.checkpoints.Load(), time.Duration(s.wal.longest.Load()))
	if maxWAL.Load() > walBound {
		t.Errorf("-wal reached %d bytes, over %d", maxWAL.Load(), walBound)
	}
	if p99 > writerStallP99 && !raceEnabled {
		t.Errorf("batch p99 %v, over %v", p99, writerStallP99)
	}
}

// walBatchOf makes batch b: exec entries of distinct processes, each the
// child of the one before, in 20 containers.
func walBatchOf(t *testing.T, b int) []ledger.Entry {
	base := time.Date(2026, 11, 25, 0, 0, 0, 0, time.UTC)
	out := make([]ledger.Entry, 0, walBatch)
	for i := range walBatch {
		n := b*walBatch + i
		out = append(out, porttest.MakeEntry(t, porttest.Spec{
			Kind: ledger.KindExec, Exec: ledger.ExecID(fmt.Sprintf("exec-%d", n)),
			Parent: ledger.ExecID(fmt.Sprintf("exec-%d", max(n-1, 0))), PID: uint32(n + 1),
			Binary: "/usr/bin/bash", Container: ledger.ContainerID(fmt.Sprintf("%012x", 0xabc000+n%20)),
			At: base.Add(time.Duration(n) * time.Millisecond),
		}))
	}
	return out
}
