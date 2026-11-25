// Package healths answers how the connection to Tetragon is doing: the
// Health screen, the top bar's readings and the overview's clause. It
// samples Tetragon's loss counters while connected and keeps each rise, so
// that what was lost, and when, can be told. It never imports package app:
// it declares the narrow readers it needs.
package healths

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/health"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

// DefaultInterval is the pause between two samples of the loss counters.
// The console polls the top bar as often (INSTRUMENTS_EVERY in
// web/src/app/shell/useInstruments.ts).
const DefaultInterval = 15 * time.Second

// Retention is how long a loss is kept: older ones are pruned once an hour,
// so a connection older than that counts only its last 30 days of loss.
const Retention = 30 * 24 * time.Hour

// pruneEvery is how often the sampler prunes.
const pruneEvery = time.Hour

// Agents is the connection to the agent, as agent.Supervisor holds it.
type Agents interface {
	// State returns where the connection stands.
	State() health.Connection
	// Agent returns the live connection while connected, else an error.
	Agent() (port.Agent, error)
}

// Ledger is what Health reads of the ledger, as view.Service answers it.
type Ledger interface {
	Entries(ctx context.Context, q ledger.Query) (ledger.Page, error)
	Density(ctx context.Context, window time.Duration, buckets int) (ledger.Density, error)
}

// Options configure a Service.
type Options struct {
	// Meter reads Tetragon's metrics at MetricsURL; nil when no metrics
	// address was given.
	Meter      port.LossMeter
	MetricsURL string
	// Host reads the kernel; nil means not known.
	Host port.HostProbe
	// Interval is the pause between samples; 0 means DefaultInterval.
	Interval time.Duration
	// Enforcing answers the top bar's "{k} of {n} policies"; nil until the
	// policies exist (Task 10), and then the reading is absent.
	Enforcing func(ctx context.Context) (string, bool)
	// Desk answers the budget and the cases waiting; nil until the desk
	// exists (Task 16), and then both are absent.
	Desk func(ctx context.Context) (budget string, waiting int, ok bool)
	// Clock is the time of a sample; nil means time.Now.
	Clock func() time.Time
	// Log is where failures go; nil means slog.Default().
	Log *slog.Logger
}

// Service answers Health and samples the loss counters. It is safe for
// concurrent use.
type Service struct {
	agents Agents
	uow    port.UnitOfWork
	ledger Ledger
	o      Options
	log    *slog.Logger

	mu        sync.Mutex
	last      connected  // the last connection seen connected
	base      *baseline  // the counters of the last sample, nil before any
	info      cachedInfo // what the agent said of itself, per connection
	meterDown bool       // the last scrape failed, so its failure was logged
	pruned    time.Time  // when the losses were last pruned
	wake      chan struct{}
}

// connected is a connection by its socket and since when it is connected.
type connected struct {
	socket string
	since  time.Time
}

func (c connected) of(conn health.Connection) bool {
	return conn.State == health.ConnConnected && conn.Socket == c.socket && conn.Since.Equal(c.since)
}

// cachedInfo is the agent's information as one connection answered it.
type cachedInfo struct {
	conn connected
	info health.AgentInfo
	ok   bool
}

// New returns a Service that reads agents, keeps the losses in uow and
// reads the ledger through led.
func New(agents Agents, uow port.UnitOfWork, led Ledger, o Options) *Service {
	if o.Interval <= 0 {
		o.Interval = DefaultInterval
	}
	if o.Clock == nil {
		o.Clock = time.Now
	}
	log := o.Log
	if log == nil {
		log = slog.Default()
	}
	return &Service{agents: agents, uow: uow, ledger: led, o: o, log: log, wake: make(chan struct{}, 1)}
}

// observe notes conn when it is connected, and returns since when losses
// count: since conn connected, else since the last connection seen;
// connectedOnce is false before any.
func (s *Service) observe(conn health.Connection) (from time.Time, connectedOnce bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if conn.State == health.ConnConnected {
		s.last = connected{socket: conn.Socket, since: conn.Since}
	}
	return s.last.since, !s.last.since.IsZero()
}

// losses returns what each stage lost since from, and in all: one row per
// stage from the store, whatever the number of losses.
func (s *Service) losses(ctx context.Context, from time.Time) (map[health.Stage]lossOf, lossOf, error) {
	var ts []health.LossTotal
	err := s.uow.Read(ctx, func(r port.Repos) (err error) {
		ts, err = r.Loss().Totals(ctx, from)
		return err
	})
	if err != nil {
		return nil, lossOf{}, err
	}
	by := make(map[health.Stage]lossOf, len(ts))
	var all lossOf
	for _, t := range ts {
		by[t.Stage] = lossOf{lost: t.Lost, at: t.Last}
		all.lost += t.Lost
		if t.Last.After(all.at) {
			all.at = t.Last
		}
	}
	return by, all, nil
}

// agentInfo asks a for its information once per connection; a failure is
// answered with what an earlier read of the same socket said, if any.
func (s *Service) agentInfo(ctx context.Context, conn health.Connection, a port.Agent) (health.AgentInfo, error) {
	s.mu.Lock()
	c := s.info
	s.mu.Unlock()
	if c.ok && c.conn.of(conn) {
		return c.info, nil
	}
	info, err := a.Info(ctx)
	if err != nil {
		if c.ok && c.conn.socket == conn.Socket {
			return c.info, nil
		}
		return health.AgentInfo{}, err
	}
	s.mu.Lock()
	s.info = cachedInfo{conn: connected{socket: conn.Socket, since: conn.Since}, info: info, ok: true}
	s.mu.Unlock()
	return info, nil
}

// knownInfo is what the agent last said of itself at socket, if anything.
func (s *Service) knownInfo(socket string) health.AgentInfo {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.info.ok && s.info.conn.socket == socket {
		return s.info.info
	}
	return health.AgentInfo{}
}
