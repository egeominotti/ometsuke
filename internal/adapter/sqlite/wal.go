package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"sync"
	"sync/atomic"
	"time"
)

// The write-ahead log only starts again from its beginning when a writer
// finds no reader using it. Reads that overlap without a pause, as several
// viewers do during a burst, never leave such a moment, so on its own the
// -wal file grows with everything ingest writes (measured: 8 readers made
// it 507 MB over 75,000 entries). The store bounds it: when the file has
// grown past walCheckpointAt after a commit, a goroutine closes the read
// gate, waits for the reads in flight to end, takes the writer between two
// units of work, checkpoints the whole log into the database, truncates it,
// and opens the gate again. Reads take milliseconds and a checkpoint of a
// short log about as long, so the gate is closed briefly.
//
// Both waits of the checkpoint are bounded, so none of the nestings of
// units of work that port.UnitOfWork allows can deadlock with it: a Do
// inside a Read keeps the reads from draining (the Do waits for the writer
// the checkpoint will want), and a Read inside a Do keeps the writer busy
// while the Read waits at the closed gate. In
// either case the checkpoint gives up after its bound, opens the gate and
// tries again later, and the nested call goes on.
const (
	// walCheckpointAt is the -wal size that asks for a checkpoint.
	walCheckpointAt = 16 << 20
	// walSizeLimit is journal_size_limit: when SQLite starts the log again
	// on its own, it truncates the file to this size, so a file that once
	// grew does not keep asking for checkpoints.
	walSizeLimit = 8 << 20
	// drainWait bounds the wait for the reads in flight: longer than the
	// slowest read (a 24-hour density, about 100 ms on 300,000 entries).
	drainWait = time.Second
	// writerWait bounds the wait for the writer: longer than one batch.
	writerWait = 250 * time.Millisecond
	// The pause after a failed checkpoint doubles from firstBackoff up to
	// maxBackoff; a checkpoint that succeeds resets it.
	firstBackoff = time.Second
	maxBackoff   = time.Minute
	// giveUpsBeforeWarn is how many checkpoints in a row may give up on a
	// bounded wait before a warning: one alone is expected now and then.
	giveUpsBeforeWarn = 5
)

// walKeeper bounds the -wal file of a store, as above.
type walKeeper struct {
	wal     string  // the -wal file's path
	db      *sql.DB // the writer
	log     *slog.Logger
	gate    gate
	request chan struct{}
	stop    chan struct{}
	done    chan struct{}
	closing sync.Once

	// The limits above, fields so that tests can change them.
	atSize        int64
	drain, writer time.Duration
	warnAfter     int

	mu       sync.Mutex // guards the backoff state
	retryAt  time.Time  // no checkpoint runs before it
	backoff  time.Duration
	failures int  // checkpoints failed in a row
	warned   bool // a warning was logged since the last success
	attempts atomic.Int64

	checkpoints atomic.Int64 // completed, for tests and benchmarks
	longest     atomic.Int64 // the longest checkpoint, in nanoseconds
}

func newWALKeeper(db *sql.DB, path string, log *slog.Logger) *walKeeper {
	k := &walKeeper{
		wal: path + "-wal", db: db, log: log,
		request: make(chan struct{}, 1), stop: make(chan struct{}), done: make(chan struct{}),
		atSize: walCheckpointAt, drain: drainWait, writer: writerWait, warnAfter: giveUpsBeforeWarn, backoff: firstBackoff,
	}
	go k.run()
	return k
}

// committed is called after each commit. It asks for a checkpoint, without
// waiting, when the log has grown past the limit and no failure asks it to
// wait.
func (k *walKeeper) committed() {
	fi, err := os.Stat(k.wal)
	if err != nil || fi.Size() < k.atSize || k.backingOff() {
		return
	}
	select {
	case k.request <- struct{}{}:
	default: // one is already asked for
	}
}

// backingOff reports whether a failed checkpoint asks the next to wait.
func (k *walKeeper) backingOff() bool {
	k.mu.Lock()
	defer k.mu.Unlock()
	return time.Now().Before(k.retryAt)
}

// run serves the requests. A request asked for while a checkpoint ran is
// dropped when that checkpoint failed and its backoff has not ended: the
// next commit after the backoff asks again.
func (k *walKeeper) run() {
	defer close(k.done)
	for {
		select {
		case <-k.stop:
			return
		case <-k.request:
			if k.backingOff() {
				continue
			}
			k.attempts.Add(1)
			start := time.Now()
			k.settle(k.checkpoint())
			if d := int64(time.Since(start)); d > k.longest.Load() {
				k.longest.Store(d)
			}
		}
	}
}

// settle records how a checkpoint ended. A failure pauses the requests for
// a backoff that doubles up to maxBackoff. A checkpoint that gave up on one
// of its bounded waits is logged at debug level, until warnAfter of them
// in a row warn; any other failure warns at once. Each run of failures
// warns once, and the success that ends a run that warned says so.
func (k *walKeeper) settle(err error) {
	k.mu.Lock()
	defer k.mu.Unlock()
	if err == nil {
		k.checkpoints.Add(1)
		if k.warned {
			k.log.Info("sqlite: checkpoints of the write-ahead log work again", "failures", k.failures)
		}
		k.failures, k.warned, k.backoff, k.retryAt = 0, false, firstBackoff, time.Time{}
		return
	}
	k.failures++
	gaveUp := errors.Is(err, errDrain) || errors.Is(err, errWriter)
	if !k.warned && (!gaveUp || k.failures >= k.warnAfter) {
		k.log.Warn("sqlite: checkpoints of the write-ahead log fail; the log grows until one succeeds",
			"err", err, "failures", k.failures, "retry_in", k.backoff)
		k.warned = true
	} else {
		k.log.Debug("sqlite: checkpoint of the write-ahead log failed; it is tried again later",
			"err", err, "failures", k.failures, "retry_in", k.backoff)
	}
	k.retryAt = time.Now().Add(k.backoff)
	k.backoff = min(2*k.backoff, maxBackoff)
}

var (
	errDrain  = errors.New("reads in flight did not end in time")
	errWriter = errors.New("the writer did not come free in time")
)

// checkpoint closes the gate, then takes the writer, each wait bounded.
func (k *walKeeper) checkpoint() error {
	if !k.gate.close(k.drain) {
		return errDrain
	}
	defer k.gate.open()
	ctx, cancel := context.WithTimeout(context.Background(), k.writer)
	defer cancel()
	conn, err := k.db.Conn(ctx)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			return errWriter
		}
		return err
	}
	defer conn.Close()
	var busy, frames, moved int
	err = conn.QueryRowContext(context.Background(), `PRAGMA wal_checkpoint(TRUNCATE)`).Scan(&busy, &frames, &moved)
	if err == nil && busy != 0 {
		err = fmt.Errorf("checkpoint busy: %d of %d frames moved", moved, frames)
	}
	return err
}

// read runs fn inside the gate. It waits while a checkpoint has the gate
// closed, and gives up when ctx ends first.
func (k *walKeeper) read(ctx context.Context, fn func() error) error {
	if err := k.gate.enter(ctx); err != nil {
		return err
	}
	defer k.gate.leave()
	return fn()
}

// close stops the goroutine, after the checkpoint it may be running. It
// may be called more than once, as Store.Close may.
func (k *walKeeper) close() {
	k.closing.Do(func() { close(k.stop) })
	<-k.done
}

// gate lets reads in while it is open. close shuts it to new reads and
// waits, for a bounded time, for those inside to leave.
type gate struct {
	mu      sync.Mutex
	inside  int
	shut    chan struct{} // non-nil while closed; closed when it opens
	drained chan struct{} // closed when the last read leaves a closing gate
}

func (g *gate) enter(ctx context.Context) error {
	for {
		g.mu.Lock()
		shut := g.shut
		if shut == nil {
			g.inside++
			g.mu.Unlock()
			return nil
		}
		g.mu.Unlock()
		select {
		case <-shut:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}

func (g *gate) leave() {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.inside--
	if g.inside == 0 && g.drained != nil {
		close(g.drained)
		g.drained = nil
	}
}

// close shuts the gate and reports whether the reads inside left within
// wait. If they did not, it opens the gate again.
func (g *gate) close(wait time.Duration) bool {
	g.mu.Lock()
	g.shut = make(chan struct{})
	if g.inside == 0 {
		g.mu.Unlock()
		return true
	}
	drained := make(chan struct{})
	g.drained = drained
	g.mu.Unlock()
	t := time.NewTimer(wait)
	defer t.Stop()
	select {
	case <-drained:
		return true
	case <-t.C:
		g.open()
		return false
	}
}

func (g *gate) open() {
	g.mu.Lock()
	defer g.mu.Unlock()
	close(g.shut)
	g.shut, g.drained = nil, nil
}
