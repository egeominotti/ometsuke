// Package ingest reads events from a source, stores them in batches and
// publishes each stored entry to live viewers.
package ingest

import (
	"context"
	"log/slog"
	"sync/atomic"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

// DefaultBatchSize is the batch size of a zero Config: the most entries one
// flush stores and then publishes in a row.
const DefaultBatchSize = 500

const (
	defaultFlushEvery = 100 * time.Millisecond
	// cancelFlushTimeout bounds the last flush after the context ended.
	cancelFlushTimeout = 2 * time.Second
	// lookupWarnEvery is the shortest time between two warnings of a
	// failed container lookup.
	lookupWarnEvery = time.Minute
	// maxSettledContainers bounds the in-memory set of settled container IDs
	// across ephemeral container churn on long-running hosts.
	maxSettledContainers = 4096
)

// Config tunes batching. Zero values mean DefaultBatchSize entries and 100 ms.
type Config struct {
	BatchSize  int
	FlushEvery time.Duration
}

// Service stores the events of a source and publishes them.
type Service struct {
	src     port.EventSource
	dir     port.ContainerDirectory
	uow     port.UnitOfWork
	pub     port.Publisher
	cfg     Config
	log     *slog.Logger
	settled map[ledger.ContainerID]struct{}
	stored  atomic.Int64

	// The warnings of failed lookups: when the last was logged and how many
	// were held back since. Only the run's own goroutine uses them.
	now    func() time.Time
	warned time.Time
	held   int
}

// New returns a Service. A nil log means slog.Default().
func New(src port.EventSource, dir port.ContainerDirectory, uow port.UnitOfWork, pub port.Publisher, cfg Config, log *slog.Logger) *Service {
	if cfg.BatchSize <= 0 {
		cfg.BatchSize = DefaultBatchSize
	}
	if cfg.FlushEvery <= 0 {
		cfg.FlushEvery = defaultFlushEvery
	}
	if log == nil {
		log = slog.Default()
	}
	return &Service{
		src: src, dir: dir, uow: uow, pub: pub, cfg: cfg, log: log,
		settled: map[ledger.ContainerID]struct{}{},
		now:     time.Now,
	}
}

// Stored counts the entries this Service stored for the first time, over
// all its runs. It is safe for concurrent use.
func (s *Service) Stored() int { return int(s.stored.Load()) }

// item is one result of the source: an entry or the error that ended it.
type item struct {
	entry ledger.Entry
	err   error
}

// Run ingests until the source ends or fails, the context ends, or a flush
// fails. It flushes what it holds before returning in every case but a store
// error, and it leaves no goroutine behind.
func (s *Service) Run(ctx context.Context) error {
	rctx, cancel := context.WithCancel(ctx)
	items := make(chan item, s.cfg.BatchSize)
	finished := make(chan struct{})
	go func() {
		defer close(finished)
		s.read(rctx, items)
	}()
	defer func() {
		cancel()
		<-finished
	}()

	ticker := time.NewTicker(s.cfg.FlushEvery)
	defer ticker.Stop()
	batch := make([]ledger.Entry, 0, s.cfg.BatchSize)
	for {
		select {
		case it, ok := <-items:
			if !ok {
				return s.flushOrFinish(ctx, items, batch, nil)
			}
			if it.err != nil {
				return s.flushOrFinish(ctx, items, batch, sourceFailed(it.err))
			}
			batch = append(batch, it.entry)
			if len(batch) < s.cfg.BatchSize {
				continue
			}
			if err := s.flushOrFinish(ctx, items, batch, nil); err != nil {
				return err
			}
			batch = batch[:0]
		case <-ticker.C:
			if err := s.flushOrFinish(ctx, items, batch, nil); err != nil {
				return err
			}
			batch = batch[:0]
		case <-ctx.Done():
			return s.finish(ctx, drain(items, batch), ctx.Err())
		}
	}
}

// read forwards the source to items and closes items when the source ends.
// It stops when ctx ends.
func (s *Service) read(ctx context.Context, items chan<- item) {
	defer close(items)
	for e, err := range s.src.Events(ctx) {
		select {
		case items <- item{entry: e, err: err}:
		case <-ctx.Done():
			return
		}
		if err != nil {
			return
		}
	}
}

// flushOrFinish flushes the batch and returns end (nil to go on). If ctx has
// ended, before the flush or while it ran, the cancel path replaces all of
// that: it flushes with a fresh context and returns ctx.Err(), so a cancelled
// context never costs the held batch. A store error with a live ctx is
// returned as is.
func (s *Service) flushOrFinish(ctx context.Context, items <-chan item, batch []ledger.Entry, end error) error {
	if ctx.Err() == nil {
		err := s.flush(ctx, batch)
		if err == nil {
			return end
		}
		if ctx.Err() == nil {
			return err
		}
	}
	return s.finish(ctx, drain(items, batch), ctx.Err())
}

// finish flushes the held batch after ctx ended, using a fresh context, and
// returns cause unless the flush fails.
func (s *Service) finish(ctx context.Context, batch []ledger.Entry, cause error) error {
	fctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), cancelFlushTimeout)
	defer cancel()
	if err := s.flush(fctx, batch); err != nil {
		return err
	}
	return cause
}

// drain appends the entries already waiting in items to batch without
// blocking, so a cancelled run does not lose what the reader had queued.
func drain(items <-chan item, batch []ledger.Entry) []ledger.Entry {
	for {
		select {
		case it, ok := <-items:
			if !ok || it.err != nil {
				return batch
			}
			batch = append(batch, it.entry)
		default:
			return batch
		}
	}
}
