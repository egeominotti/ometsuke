package bootstrap

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/fleetagent"
	"github.com/egeominotti/ometsuke/internal/adapter/tetragon"
	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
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
			if errors.Is(err, tetragon.ErrRefused) || errors.Is(err, errs.ErrInvalid) {
				log.Error("tetragon connection permanently refused; stopping reconnect loop", "err", err)
				return
			}
			log.Warn("tetragon connect failed; retrying", "err", err, "retry_in", backoff)
			if !waitBackoff(ctx, backoff) {
				return
			}
			backoff = min(backoff*2, 30*time.Second)
			continue
		}
		connectedAt := time.Now()
		setLive(a)
		streamErr := forwardEventStream(ctx, a, pq, legacy, ring, log)
		setLive(nil)
		if ctx.Err() != nil {
			return
		}
		if errors.Is(streamErr, tetragon.ErrRefused) || errors.Is(streamErr, errs.ErrInvalid) {
			log.Error("tetragon event stream refused; stopping reconnect loop", "err", streamErr)
			return
		}
		if time.Since(connectedAt) >= time.Minute {
			backoff = 2 * time.Second
		}
		log.Warn("fleet event stream disconnected; reconnecting", "err", streamErr, "retry_in", backoff)
		if !waitBackoff(ctx, backoff) {
			return
		}
		backoff = min(backoff*2, 30*time.Second)
	}
}

func waitBackoff(ctx context.Context, d time.Duration) bool {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-t.C:
		return true
	}
}

func forwardEventStream(ctx context.Context, src port.EventSource, pq *fleetagent.PQClient, legacy *fleetagent.Client, ring *recentRing, log *slog.Logger) error {
	const (
		batchLimit    = 50
		maxRetryQueue = 250
	)
	type item struct {
		entry ledger.Entry
		err   error
	}
	streamCtx, cancelStream := context.WithCancel(ctx)
	ch := make(chan item, batchLimit)
	done := make(chan struct{})
	go func() {
		defer close(done)
		defer close(ch)
		for entry, err := range src.Events(streamCtx) {
			select {
			case ch <- item{entry: entry, err: err}:
			case <-streamCtx.Done():
				return
			}
			if err != nil {
				return
			}
		}
	}()
	defer func() {
		cancelStream()
		<-done
	}()
	batch := make([]ledger.Entry, 0, batchLimit)
	var retryAfter time.Time
	retryBackoff := time.Second
	flush := func(flushCtx context.Context, force bool) {
		if len(batch) == 0 {
			return
		}
		if !force && !retryAfter.IsZero() && time.Now().Before(retryAfter) {
			return
		}
		var err error
		if pq != nil {
			err = pq.ForwardEntries(flushCtx, batch, nil)
		} else if legacy != nil {
			err = legacy.ForwardEntries(flushCtx, batch)
		}
		if err != nil {
			log.Warn("fleet forward failed; retaining bounded batch for retry", "count", len(batch), "retry_in", retryBackoff, "err", err)
			retryAfter = time.Now().Add(retryBackoff)
			retryBackoff = min(retryBackoff*2, 30*time.Second)
			if len(batch) > maxRetryQueue {
				batch = append(batch[:0], batch[len(batch)-maxRetryQueue:]...)
			}
			return
		}
		retryAfter = time.Time{}
		retryBackoff = time.Second
		batch = batch[:0]
	}
	shutdownFlush := func() {
		fctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Second)
		defer cancel()
		flush(fctx, true)
	}
	tick := time.NewTicker(2 * time.Second)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			shutdownFlush()
			return nil
		case <-tick.C:
			flush(ctx, false)
		case it, ok := <-ch:
			if !ok {
				flush(ctx, true)
				return nil
			}
			if it.err != nil {
				flush(ctx, true)
				return it.err
			}
			ring.add([]ledger.Entry{it.entry})
			batch = append(batch, it.entry)
			if len(batch) >= batchLimit {
				flush(ctx, false)
			}
		}
	}
}
