package bootstrap

import (
	"context"
	"log/slog"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/fleetagent"
	"github.com/egeominotti/ometsuke/internal/adapter/tetragon"
	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

func runTetragonReconnectLoop(ctx context.Context, cfg AgentConfig, setLive func(port.Agent), pq *fleetagent.PQClient, legacy *fleetagent.Client, ring *recentRing, log *slog.Logger) {
	backoff := 2 * time.Second
	for ctx.Err() == nil {
		a, err := (tetragon.Dialer{Filter: cfg.Filter, Log: log}).Dial(ctx, cfg.Tetragon)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			log.Warn("tetragon connect failed; retrying", "err", err, "retry_in", backoff)
			select {
			case <-ctx.Done():
				return
			case <-time.After(backoff):
			}
			backoff = min(backoff*2, 30*time.Second)
			continue
		}
		backoff = 2 * time.Second
		setLive(a)
		if err := forwardEventStream(ctx, a, pq, legacy, ring, log); err != nil && ctx.Err() == nil {
			log.Warn("fleet event stream disconnected; reconnecting", "err", err)
		}
		setLive(nil)
	}
}

func forwardEventStream(ctx context.Context, src port.EventSource, pq *fleetagent.PQClient, legacy *fleetagent.Client, ring *recentRing, log *slog.Logger) error {
	const batchLimit = 50
	type item struct {
		entry ledger.Entry
		err   error
	}
	ch := make(chan item, batchLimit)
	go func() {
		defer close(ch)
		for entry, err := range src.Events(ctx) {
			select {
			case ch <- item{entry: entry, err: err}:
			case <-ctx.Done():
				return
			}
			if err != nil {
				return
			}
		}
	}()
	batch := make([]ledger.Entry, 0, batchLimit)
	flush := func() {
		if len(batch) == 0 {
			return
		}
		ring.add(batch)
		var err error
		if pq != nil {
			err = pq.ForwardEntries(ctx, batch, nil)
		} else if legacy != nil {
			err = legacy.ForwardEntries(ctx, batch)
		}
		if err != nil {
			log.Warn("fleet forward failed", "count", len(batch), "err", err)
		}
		batch = batch[:0]
	}
	tick := time.NewTicker(2 * time.Second)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			flush()
			return nil
		case <-tick.C:
			flush()
		case it, ok := <-ch:
			if !ok {
				flush()
				return nil
			}
			if it.err != nil {
				flush()
				return it.err
			}
			batch = append(batch, it.entry)
			if len(batch) >= batchLimit {
				flush()
			}
		}
	}
}
