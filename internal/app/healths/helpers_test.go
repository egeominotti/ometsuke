package healths_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/healths"
	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/app/view"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/health"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

const socket = "unix:///var/run/tetragon/tetragon.sock"

var (
	t0      = time.Date(2026, 11, 25, 13, 0, 0, 0, time.UTC)
	yes, no = true, false
)

// agents is a healths.Agents a test sets by hand.
type agents struct {
	mu   sync.Mutex
	conn health.Connection
	a    port.Agent
}

func (f *agents) State() health.Connection {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.conn
}

func (f *agents) Agent() (port.Agent, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.conn.State == health.ConnConnected && f.a != nil {
		return f.a, nil
	}
	return nil, errs.Unavailable("Tetragon did not answer", "not connected")
}

func (f *agents) set(conn health.Connection, a port.Agent) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.conn, f.a = conn, a
}

// clock is a clock a test moves by hand.
type clock struct {
	mu  sync.Mutex
	now time.Time
}

func (c *clock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *clock) add(d time.Duration) time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
	return c.now
}

// rig is a Service over fakes: a connected agent at socket since t0, the
// fake meter, a store and a known Linux host.
type rig struct {
	svc    *healths.Service
	agents *agents
	fake   *porttest.Agent
	meter  *porttest.LossMeter
	store  port.UnitOfWork
	clock  *clock
}

type rigOptions struct {
	noMeter  bool
	interval time.Duration
}

func newRig(t *testing.T, o rigOptions) *rig {
	t.Helper()
	r := &rig{agents: &agents{}, fake: porttest.NewAgent(), meter: porttest.NewLossMeter(), store: porttest.NewStore(), clock: &clock{now: t0}}
	r.fake.SetInfo(health.AgentInfo{Version: "v1.8.0", Running: true, Probes: []health.Probe{
		{Name: "signal", Enabled: &yes}, {Name: "override_return", Enabled: &no}, {Name: "buildid", Enabled: &yes},
	}}, nil)
	r.agents.set(health.Connection{State: health.ConnConnected, Socket: socket, Since: t0, Filter: ""}, r.fake.Connect())
	opts := healths.Options{
		MetricsURL: "http://127.0.0.1:2112/metrics",
		Host:       porttest.HostProbe{Is: health.Host{Release: "6.12.118+deb13-amd64", Arch: "x86_64", BTF: health.BTFPresent, Known: true}},
		Interval:   o.interval,
		Clock:      r.clock.Now,
	}
	if !o.noMeter {
		opts.Meter = r.meter
	}
	r.svc = healths.New(r.agents, r.store, view.New(r.store), opts)
	return r
}

// losses returns every loss event stored.
func (r *rig) losses(t *testing.T) []health.LossEvent {
	t.Helper()
	ctx := context.Background()
	var es []health.LossEvent
	if err := r.store.Read(ctx, func(rp port.Repos) (err error) {
		es, err = rp.Loss().Since(ctx, time.Time{})
		return err
	}); err != nil {
		t.Fatal(err)
	}
	return es
}

// add stores es as they are.
func (r *rig) add(t *testing.T, es ...health.LossEvent) {
	t.Helper()
	ctx := context.Background()
	if err := r.store.Do(ctx, func(rp port.Repos) error {
		for _, e := range es {
			if err := rp.Loss().Add(ctx, e); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

// ring sets the meter's ring buffer to received and lost.
func (r *rig) ring(received, lost uint64) {
	r.meter.Set(health.Loss{Readings: []health.Reading{{Stage: health.StageRingBuffer, Passed: received, Lost: lost}}})
}

// store adds an entry at at.
func (r *rig) entry(t *testing.T, at time.Time) {
	t.Helper()
	e := porttest.MakeEntry(t, porttest.Spec{Kind: ledger.KindExec, Exec: "x", At: at})
	if err := r.store.Do(context.Background(), func(rp port.Repos) error { _, err := rp.Entries().Add(context.Background(), e); return err }); err != nil {
		t.Fatal(err)
	}
}
