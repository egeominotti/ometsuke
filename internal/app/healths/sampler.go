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
	unmapped                   // the stream: events the ledger could not record
)

// counterStage is the stage each counter's rise is lost at.
var counterStage = map[counter]health.Stage{
	ringLost:    health.StageRingBuffer,
	queueLost:   health.StageAgentQueue,
	overflowed:  health.StageStream,
	rateLimited: health.StageStream,
	unmapped:    health.StageLedger,
}

// baseline is the counters of the last sample of one connection.
type baseline struct {
	conn   connected
	counts map[counter]uint64
}

// Run samples the loss counters until ctx ends, and returns ctx's error.
// It looks at the connection every second, or every Interval when that is
// shorter: a new connection is sampled at once, which sets its baseline,
// and then every Interval. A sample that fails is logged and skipped;
// nothing stops Run but ctx.
func (s *Service) Run(ctx context.Context) error {
	t := time.NewTicker(min(time.Second, s.o.Interval))
	defer t.Stop()
	var last time.Time
	for {
		conn := s.agents.State()
		now := s.o.Clock()
		if conn.State == health.ConnConnected && (s.isNew(conn) || now.Sub(last) >= s.o.Interval) {
			s.Sample(ctx)
			last = now
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-t.C:
		}
	}
}

// isNew reports whether conn is not the connection of the baseline.
func (s *Service) isNew(conn health.Connection) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.base == nil || !s.base.conn.of(conn)
}

// Sample reads the meter and the connection's counts once, while connected,
// and stores one health.LossEvent per stage whose lost count rose since the
// last sample of the same connection, at the time of this one. The first
// sample of a connection only sets the baseline, so what was lost before
// Ometsuke connected is not claimed. A counter the meter could not read is
// left as it was, and read again next time.
func (s *Service) Sample(ctx context.Context) {
	conn := s.agents.State()
	if conn.State != health.ConnConnected {
		return
	}
	a, err := s.agents.Agent()
	if err != nil {
		return
	}
	s.observe(conn)
	counts := s.counts(ctx, a)
	at := s.o.Clock()

	s.mu.Lock()
	base := s.base
	if base == nil || !base.conn.of(conn) {
		s.base = &baseline{conn: connected{socket: conn.Socket, since: conn.Since}, counts: counts}
		s.mu.Unlock()
		return
	}
	rose := map[health.Stage]uint64{}
	next := maps.Clone(base.counts)
	for c, n := range counts {
		if before, ok := base.counts[c]; ok {
			if d := health.Delta(before, n); d > 0 {
				rose[counterStage[c]] += d
			}
		}
		next[c] = n
	}
	s.mu.Unlock()

	if len(rose) > 0 {
		if err := s.store(ctx, at, rose); err != nil {
			// The baseline is kept, so the next sample claims the rise again.
			s.log.Warn("health: could not keep a loss", "err", err)
			return
		}
	}
	s.mu.Lock()
	if s.base == base {
		base.counts = next
	}
	s.mu.Unlock()
}

// counts reads every counter it can: the connection's always, the meter's
// when it answers.
func (s *Service) counts(ctx context.Context, a port.Agent) map[counter]uint64 {
	st := a.Stream()
	counts := map[counter]uint64{rateLimited: st.RateLimited, unmapped: st.Unmapped}
	if s.o.Meter == nil {
		return counts
	}
	loss, err := s.o.Meter.Loss(ctx)
	s.mu.Lock()
	was := s.meterDown
	s.meterDown = err != nil
	s.mu.Unlock()
	if err != nil {
		if !was {
			s.log.Warn("health: Tetragon's metrics did not answer; loss inside Tetragon is not sampled until they do", "url", s.o.MetricsURL, "err", err)
		}
		return counts
	}
	if was {
		s.log.Info("health: Tetragon's metrics answer again", "url", s.o.MetricsURL)
	}
	ring, _ := loss.Reading(health.StageRingBuffer)
	queue, _ := loss.Reading(health.StageAgentQueue)
	stream, _ := loss.Reading(health.StageStream)
	counts[ringLost], counts[queueLost], counts[overflowed] = ring.Lost, queue.Lost, stream.Lost
	return counts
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
