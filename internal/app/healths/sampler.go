package healths

import (
	"context"
	"maps"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/health"
)

// counter is one counter the sampler follows: a stage's lost counter in
// Tetragon's metrics, or one of the connection's own counts.
type counter int

const (
	ringLost    counter = iota // metrics: ring buffer lost and missed
	queueLost                  // metrics: agent queue lost
	overflowed                 // metrics: listener queues overflowed
	rateLimited                // the stream: process events Tetragon's rate limit dropped
	refused                    // the stream: process events the ledger could not map
)

// counterStage is the stage each counter's rise is lost at.
var counterStage = map[counter]health.Stage{
	ringLost:    health.StageRingBuffer,
	queueLost:   health.StageAgentQueue,
	overflowed:  health.StageStream,
	rateLimited: health.StageStream,
	refused:     health.StageLedger,
}

// baseline is the counters of the last sample of one connection.
type baseline struct {
	conn   connected
	counts map[counter]uint64
}

// Run samples the loss counters until ctx ends, and returns ctx's error:
// at once, then every Interval on a ticker, and at once again when Wake
// says a connection opened, which sets that connection's baseline and
// starts the Interval again from it. A sample that fails is logged and
// skipped; nothing stops Run but ctx.
func (s *Service) Run(ctx context.Context) error {
	t := time.NewTicker(s.o.Interval)
	defer t.Stop()
	s.Sample(ctx)
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-t.C:
		case <-s.wake:
			t.Reset(s.o.Interval)
		}
		s.Sample(ctx)
	}
}

// Wake tells Run that a connection opened, so that it samples at once; the
// supervisor calls it from OnConnect. It never blocks.
func (s *Service) Wake() {
	select {
	case s.wake <- struct{}{}:
	default:
	}
}

// Sample reads the meter and the connection's counts once, while connected,
// and stores one health.LossEvent per stage whose lost count rose since the
// last sample of the same connection, at the time of this one. The first
// sample of a connection sets the baseline for Tetragon's metrics. The
// stream's own counters start at zero when Ometsuke opens it. A counter
// the meter could not read is left as it was, and read again next time.
func (s *Service) Sample(ctx context.Context) {
	if err := s.sampling.Acquire(ctx); err != nil {
		return
	}
	defer s.sampling.Release()
	conn := s.agents.State()
	if conn.State != health.ConnConnected {
		return
	}
	a, err := s.agents.Agent()
	if err != nil {
		return
	}
	session := connected{socket: conn.Socket, since: conn.Since}
	counts, at := s.counts(ctx, a, session)
	if counts == nil {
		return
	}
	s.observe(conn)
	s.prune(ctx, conn.Since, at)

	base := s.base
	if base == nil || !base.conn.of(conn) {
		before := maps.Clone(counts)
		before[rateLimited], before[refused] = 0, 0
		base = &baseline{conn: session, counts: before}
		s.base = base
	}
	rose := map[health.Stage]uint64{}
	for c, n := range counts {
		if before, ok := base.counts[c]; ok {
			if d := health.Delta(before, n); d > 0 {
				stage := counterStage[c]
				rose[stage] = health.AddLossCounts(rose[stage], d)
			}
		}
	}

	if len(rose) > 0 {
		if err := s.store(ctx, at, rose); err != nil {
			// The baseline is kept, so the next sample claims the rise again.
			s.log.Warn("health: could not keep a loss", "err", err)
			return
		}
	}
	maps.Copy(base.counts, counts)
}

// counts dates the stream counters before scraping the separate metrics
// endpoint. A scrape spanning a reconnect cannot identify its source. Keep
// only the stream counters sampled while their connection was still current.
func (s *Service) counts(ctx context.Context, a port.Agent, session connected) (map[counter]uint64, time.Time) {
	st := a.Stream()
	at := s.o.Clock()
	if !session.of(s.agents.State()) {
		return nil, at
	}
	counts := map[counter]uint64{rateLimited: st.RateLimited, refused: st.Refused}
	if s.o.Meter == nil {
		return counts, at
	}
	loss, err := s.o.Meter.Loss(ctx)
	sampledAt := s.o.Clock()
	if !session.of(s.agents.State()) {
		return counts, at
	}
	was := s.meterDown
	s.meterDown = err != nil
	if err != nil {
		if !was {
			s.log.Warn("health: Tetragon's metrics did not answer; loss inside Tetragon is not sampled until they do", "url", s.o.MetricsURL, "err", err)
		}
		return counts, at
	}
	if was {
		s.log.Info("health: Tetragon's metrics answer again", "url", s.o.MetricsURL)
	}
	ring, _ := loss.Reading(health.StageRingBuffer)
	queue, _ := loss.Reading(health.StageAgentQueue)
	stream, _ := loss.Reading(health.StageStream)
	counts[ringLost], counts[queueLost], counts[overflowed] = ring.Lost, queue.Lost, stream.Lost
	return counts, sampledAt
}

// store keeps one event per stage that lost any, in one unit of work.
func (s *Service) store(ctx context.Context, at time.Time, rose map[health.Stage]uint64) error {
	return s.uow.Do(ctx, func(r port.Repos) error {
		for _, st := range append(health.MeteredStages(), health.StageLedger) {
			if n := rose[st]; n > 0 {
				if err := r.Loss().Add(ctx, health.LossEvent{At: at, Stage: st, Lost: n}); err != nil {
					return err
				}
			}
		}
		return nil
	})
}
