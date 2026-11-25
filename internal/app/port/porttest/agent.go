package porttest

import (
	"context"
	"iter"
	"slices"
	"sync"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/health"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

var (
	errAgentClosed = errs.Unavailable("Tetragon did not answer", "the connection is closed")
	errAgentBroken = errs.Unavailable("Tetragon did not answer", "the event stream broke")
)

// Agent is the fake port.Agent. Like Tetragon's fake on the wire, every
// stream yields the agent's entries, then stays open: Send delivers more
// entries to the open streams and Break ends each with an errs.ErrUnavailable.
// After EndAfterEntries a stream ends instead. It is safe for concurrent use.
type Agent struct {
	mu      sync.Mutex
	es      []ledger.Entry
	ending  bool
	info    health.AgentInfo
	infoErr error
	stream  health.Stream
	closed  bool
	streams map[*fakeStream]struct{}
}

// fakeStream is one open Events call; items carries what Send and Break
// give it, in order, until gone is closed.
type fakeStream struct {
	items chan fakeItem
	gone  chan struct{}
}

type fakeItem struct {
	e   ledger.Entry
	err error
}

// NewAgent returns a fake agent that sends es on every stream, and answers
// Info with Tetragon v1.8.0, running.
func NewAgent(es ...ledger.Entry) *Agent {
	return &Agent{
		es:      es,
		info:    health.AgentInfo{Version: "v1.8.0", Running: true},
		streams: map[*fakeStream]struct{}{},
	}
}

// EndAfterEntries makes every stream end once it yielded the agent's
// entries, as a recording does, and returns a.
func (a *Agent) EndAfterEntries() *Agent {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.ending = true
	return a
}

// SetInfo sets what Info answers: info, or err when it is not nil.
func (a *Agent) SetInfo(info health.AgentInfo, err error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.info, a.infoErr = info, err
}

// SetStream sets the counters Stream reports; entries yielded later add to
// Received.
func (a *Agent) SetStream(s health.Stream) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.stream = s
}

// Send delivers es, in order, to every stream open now.
func (a *Agent) Send(es ...ledger.Entry) {
	for _, s := range a.open(false) {
		for _, e := range es {
			s.put(fakeItem{e: e})
		}
	}
}

// Break ends every stream open now with an errs.ErrUnavailable, after what
// was sent to it before.
func (a *Agent) Break() {
	for _, s := range a.open(true) {
		s.put(fakeItem{err: errAgentBroken})
	}
}

// open returns the open streams; with remove, they are no longer open.
func (a *Agent) open(remove bool) []*fakeStream {
	a.mu.Lock()
	defer a.mu.Unlock()
	out := make([]*fakeStream, 0, len(a.streams))
	for s := range a.streams {
		out = append(out, s)
		if remove {
			delete(a.streams, s)
		}
	}
	return out
}

// put hands it to the stream, or drops it once the stream has ended.
func (s *fakeStream) put(it fakeItem) {
	select {
	case s.items <- it:
	case <-s.gone:
	}
}

// Events yields the agent's entries, then what Send and Break give the
// stream, until the context ends or the consumer stops.
func (a *Agent) Events(ctx context.Context) iter.Seq2[ledger.Entry, error] {
	return func(yield func(ledger.Entry, error) bool) {
		s, es, ending, err := a.subscribe()
		if err != nil {
			yield(ledger.Entry{}, err)
			return
		}
		defer a.unsubscribe(s)
		for _, e := range es {
			if ctx.Err() != nil || !a.yield(yield, e) {
				return
			}
		}
		if ending {
			return
		}
		for {
			select {
			case <-ctx.Done():
				return
			case it := <-s.items:
				if ctx.Err() != nil {
					return
				}
				if it.err != nil {
					yield(ledger.Entry{}, it.err)
					return
				}
				if !a.yield(yield, it.e) {
					return
				}
			}
		}
	}
}

// subscribe opens a stream; it fails once the agent is closed.
func (a *Agent) subscribe() (*fakeStream, []ledger.Entry, bool, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.closed {
		return nil, nil, false, errAgentClosed
	}
	s := &fakeStream{items: make(chan fakeItem, 64), gone: make(chan struct{})}
	a.streams[s] = struct{}{}
	return s, slices.Clone(a.es), a.ending, nil
}

func (a *Agent) unsubscribe(s *fakeStream) {
	a.mu.Lock()
	defer a.mu.Unlock()
	delete(a.streams, s)
	close(s.gone)
}

// yield counts e as received and hands it to the consumer.
func (a *Agent) yield(yield func(ledger.Entry, error) bool, e ledger.Entry) bool {
	a.mu.Lock()
	a.stream.Received++
	a.mu.Unlock()
	return yield(e, nil)
}

// Info answers what SetInfo set; it fails once the agent is closed.
func (a *Agent) Info(context.Context) (health.AgentInfo, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.closed {
		return health.AgentInfo{}, errAgentClosed
	}
	if a.infoErr != nil {
		return health.AgentInfo{}, a.infoErr
	}
	info := a.info
	info.Probes = slices.Clone(info.Probes)
	return info, nil
}

// Stream reports the counters of the connection.
func (a *Agent) Stream() health.Stream {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.stream
}

// Close ends every open stream with an errs.ErrUnavailable; Info and Events
// then fail until a Dialer opens the agent again.
func (a *Agent) Close() error {
	a.mu.Lock()
	a.closed = true
	a.mu.Unlock()
	for _, s := range a.open(true) {
		s.put(fakeItem{err: errAgentClosed})
	}
	return nil
}

// reopen starts a new connection: the agent is open, its counters zero.
func (a *Agent) reopen() {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.closed = false
	a.stream = health.Stream{}
}

// Dialer is the fake port.AgentDialer: every dial that does not fail opens
// Agent again. Dials are counted, and Fail makes the next ones fail.
type Dialer struct {
	Agent *Agent

	mu    sync.Mutex
	dials int
	fails int
	err   error
}

// Fail makes the next n dials fail with err.
func (d *Dialer) Fail(n int, err error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.fails, d.err = n, err
}

// Dials returns how many times Dial was called.
func (d *Dialer) Dials() int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.dials
}

// Dial checks addr as the real dialer does, then fails or opens the agent.
func (d *Dialer) Dial(_ context.Context, addr string) (port.Agent, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.dials++
	if _, err := health.SocketPath(addr); err != nil {
		return nil, err
	}
	if d.fails > 0 {
		d.fails--
		return nil, d.err
	}
	if d.Agent == nil {
		return nil, errs.Unavailable("Tetragon did not answer", "the fake dialer has no agent")
	}
	d.Agent.reopen()
	return d.Agent, nil
}
