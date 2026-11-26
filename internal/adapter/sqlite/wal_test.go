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
	readP99Budget  = 200 * time.Millisecond // a read held at the gate waits for one checkpoint
	walBatch       = 500
	walReaders     = 8
)

// TestWALStaysBoundedUnderReaders ingests walEntries (300,000; 60,000 under
// the race detector, which slows it about tenfold) in batches of 500,
// as ingest does, while 8 viewers read without a pause, and checks that the
// -wal file never passes 64 MB and that 99% of the batches take at most
// 200 ms, checkpoints included, and so do 99% of the reads (the time
// budgets are not checked under the race detector). Without the checkpoints the file grows
// with all that is written (hundreds of MB).
func TestWALStaysBoundedUnderReaders(t *testing.T) {
	if testing.Short() {
		t.Skip("long: ingests up to 300,000 entries")
	}
	path := filepath.Join(t.TempDir(), "ometsuke.db")
	s, err := Open(path, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()
	evaluation, stopEvaluation := walEvaluator(t, s)
	defer stopEvaluation()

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
	var mu sync.Mutex
	var reads []time.Duration
	for range walReaders {
		wg.Go(func() {
			var mine []time.Duration
			defer func() { mu.Lock(); reads = append(reads, mine...); mu.Unlock() }()
			for !stop.Load() {
				t0 := time.Now()
				page, err := v.Entries(ctx, ledger.Query{})
				if err == nil && len(page.Entries) > 0 {
					_, err = v.Entry(ctx, page.Entries[0].ID)
				}
				if err != nil {
					t.Errorf("read: %v", err)
					return
				}
				mine = append(mine, time.Since(t0))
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
		for _, e := range es {
			evaluation.Publish(e)
		}
		stalls = append(stalls, time.Since(t0))
	}
	elapsed := time.Since(start)
	stop.Store(true)
	wg.Wait()

	slices.Sort(stalls)
	slices.Sort(reads)
	p99, readP99 := stalls[len(stalls)*99/100], reads[len(reads)*99/100]
	t.Logf("%.0f entries/s; -wal at most %.1f MB; batch p50 %v, p99 %v, max %v; %d reads, p99 %v, max %v; %d checkpoints, the longest %v",
		walEntries/elapsed.Seconds(), float64(maxWAL.Load())/(1<<20),
		stalls[len(stalls)/2], p99, stalls[len(stalls)-1], len(reads), readP99, reads[len(reads)-1],
		s.wal.checkpoints.Load(), time.Duration(s.wal.longest.Load()))
	if readP99 > readP99Budget && !raceEnabled {
		t.Errorf("read p99 %v, over %v", readP99, readP99Budget)
	}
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
