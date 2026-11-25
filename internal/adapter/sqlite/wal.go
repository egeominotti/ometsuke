package sqlite

import (
	"context"
	"database/sql"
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
// gate, waits for the reads in flight to end, checkpoints the whole log
// into the database and truncates it, and opens the gate again. Reads are
// sub-millisecond to a few milliseconds, so the gate closes briefly; new
// reads wait for it, and the writer waits for the checkpoint, never for
// the reads.
const (
	// walCheckpointAt is the -wal size that asks for a checkpoint.
	walCheckpointAt = 16 << 20
	// walSizeLimit is journal_size_limit: when SQLite starts the log again
	// on its own, it truncates the file to this size, so a file that once
	// grew does not keep asking for checkpoints.
	walSizeLimit = 8 << 20
)

// walKeeper bounds the -wal file of a store, as above.
type walKeeper struct {
	wal     string  // the -wal file's path
	db      *sql.DB // the writer
	gate    sync.RWMutex
	request chan struct{}
	stop    chan struct{}
	done    chan struct{}
	closing sync.Once

	checkpoints atomic.Int64 // completed, for tests and benchmarks
	longest     atomic.Int64 // the longest checkpoint, in nanoseconds
}

func newWALKeeper(db *sql.DB, path string) *walKeeper {
	k := &walKeeper{
		wal: path + "-wal", db: db,
		request: make(chan struct{}, 1), stop: make(chan struct{}), done: make(chan struct{}),
	}
	go k.run()
	return k
}

// committed is called after each commit. It asks for a checkpoint, without
// waiting, when the log has grown past walCheckpointAt.
func (k *walKeeper) committed() {
	if fi, err := os.Stat(k.wal); err == nil && fi.Size() >= walCheckpointAt {
		select {
		case k.request <- struct{}{}:
		default: // one is already asked for
		}
	}
}

func (k *walKeeper) run() {
	defer close(k.done)
	for {
		select {
		case <-k.stop:
			return
		case <-k.request:
			k.checkpoint()
		}
	}
}

// checkpoint takes the gate before the writer: a Read that runs a Do inside
// it then still gets the writer, ends, and lets the gate close, so the
// two never wait on each other.
func (k *walKeeper) checkpoint() {
	start := time.Now()
	k.gate.Lock()
	defer k.gate.Unlock()
	var busy, frames, moved int
	err := k.db.QueryRowContext(context.Background(), `PRAGMA wal_checkpoint(TRUNCATE)`).Scan(&busy, &frames, &moved)
	switch {
	case err != nil:
		slog.Default().Warn("sqlite: checkpoint of the write-ahead log failed", "err", err)
	case busy != 0:
		slog.Default().Warn("sqlite: checkpoint of the write-ahead log could not finish", "frames", frames, "moved", moved)
	default:
		k.checkpoints.Add(1)
	}
	if d := int64(time.Since(start)); d > k.longest.Load() {
		k.longest.Store(d)
	}
}

// read runs fn with the gate open, so no checkpoint runs while it reads.
func (k *walKeeper) read(fn func() error) error {
	k.gate.RLock()
	defer k.gate.RUnlock()
	return fn()
}

// close stops the goroutine, after the checkpoint it may be running. It
// may be called more than once, as Store.Close may.
func (k *walKeeper) close() {
	k.closing.Do(func() { close(k.stop) })
	<-k.done
}
