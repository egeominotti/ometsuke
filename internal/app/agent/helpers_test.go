package agent_test

import (
	"context"
	"io"
	"log/slog"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/agent"
	"github.com/egeominotti/ometsuke/internal/app/ingest"
	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/domain/health"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

const (
	socket = "unix:///var/run/tetragon/tetragon.sock"
	other  = "unix:///run/other/tetragon.sock"
)

var quiet = slog.New(slog.NewTextHandler(io.Discard, nil))

// entries are exec entries of the given exec IDs, one second apart.
func entries(t *testing.T, execs ...ledger.ExecID) []ledger.Entry {
	t.Helper()
	at := time.Date(2026, 11, 25, 10, 0, 0, 0, time.UTC)
	var es []ledger.Entry
	for i, exec := range execs {
		es = append(es, porttest.MakeEntry(t, porttest.Spec{Kind: ledger.KindExec, Exec: exec, At: at.Add(time.Duration(i) * time.Second)}))
	}
	return es
}

// clock is a clock the test moves by hand.
type clock struct {
	mu  sync.Mutex
	now time.Time
}

func newClock() *clock { return &clock{now: time.Date(2026, 11, 25, 12, 0, 0, 0, time.UTC)} }

func (c *clock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *clock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}

// sleeper records the pauses asked for. A pause returns at once while the
// gate is open; once hold pauses were recorded, or while the gate is shut,
// it waits for its context.
type sleeper struct {
	mu   sync.Mutex
	got  []time.Duration
	hold int
	gate chan struct{} // closed: open
}

func newSleeper() *sleeper {
	g := make(chan struct{})
	close(g)
	return &sleeper{gate: g}
}

// shut makes the next pauses wait until open.
func (s *sleeper) shut() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.gate = make(chan struct{})
}

func (s *sleeper) open() {
	s.mu.Lock()
	defer s.mu.Unlock()
	close(s.gate)
}

func (s *sleeper) Sleep(ctx context.Context, d time.Duration) error {
	s.mu.Lock()
	s.got = append(s.got, d)
	held := s.hold > 0 && len(s.got) >= s.hold
	gate := s.gate
	s.mu.Unlock()
	if held {
		<-ctx.Done()
		return ctx.Err()
	}
	select {
	case <-gate:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (s *sleeper) pauses() []time.Duration {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.got)
}

// running is a supervisor whose Run goes on in the background.
type running struct {
	*agent.Supervisor
	store port.UnitOfWork
	stop  context.CancelFunc
	done  chan error
	// streams is told each time a run of ingest ends.
	streams chan struct{}
}

// start runs a supervisor on store (a new one when nil) until the test ends.
func start(t *testing.T, d port.AgentDialer, store port.UnitOfWork, clk *clock, o agent.Options) *running {
	t.Helper()
	return startFlushing(t, d, store, clk, o, 5*time.Millisecond)
}

// startFlushing is start with ingest flushing every flush.
func startFlushing(t *testing.T, d port.AgentDialer, store port.UnitOfWork, clk *clock, o agent.Options, flush time.Duration) *running {
	t.Helper()
	if store == nil {
		store = porttest.NewStore()
	}
	r := &running{store: store, done: make(chan error, 1), streams: make(chan struct{}, 64)}
	run := func(ctx context.Context, a port.Agent) error {
		defer func() { r.streams <- struct{}{} }()
		return ingest.New(a, &porttest.Containers{}, store, &porttest.Recorder{}, ingest.Config{FlushEvery: flush}, quiet).Run(ctx)
	}
	read := &firstRead{UnitOfWork: store, done: make(chan struct{})}
	r.Supervisor = agent.New(d, read, run, clk.Now, o, quiet)
	ctx, cancel := context.WithCancel(context.Background())
	r.stop = cancel
	go func() { r.done <- r.Run(ctx) }()
	if o.Socket == "" && !o.Replaying {
		// Run reads the saved socket first; a Connect before that read
		// would race with it.
		select {
		case <-read.done:
		case <-time.After(5 * time.Second):
			t.Fatal("Run did not read the saved socket within 5 s")
		}
	}
	t.Cleanup(func() {
		cancel()
		select {
		case <-r.done:
		case <-time.After(5 * time.Second):
			t.Error("Run did not return within 5 s of its context ending")
		}
	})
	return r
}

// eventually polls cond for up to 5 s.
func eventually(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatalf("not within 5 s: %s", what)
		}
		time.Sleep(2 * time.Millisecond)
	}
}

// stored counts the entries in store.
func stored(t *testing.T, store port.UnitOfWork) int {
	t.Helper()
	ctx := context.Background()
	var n int
	if err := store.Read(ctx, func(r port.Repos) error {
		page, err := r.Entries().List(ctx, ledger.Query{Limit: 500})
		n = len(page.Entries)
		return err
	}); err != nil {
		t.Fatalf("list: %v", err)
	}
	return n
}

// in reports whether the supervisor's state is want.
func (r *running) in(want health.ConnState) func() bool {
	return func() bool { return r.State().State == want }
}

// firstRead is a store that says when the supervisor first reads it.
type firstRead struct {
	port.UnitOfWork
	once sync.Once
	done chan struct{}
}

func (f *firstRead) Read(ctx context.Context, fn func(port.Repos) error) error {
	defer f.once.Do(func() { close(f.done) })
	return f.UnitOfWork.Read(ctx, fn)
}
