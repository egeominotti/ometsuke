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

// Agent is the fake Tetragon agent, and the fake port.Agent of its first
// connection; Connect, which Dialer calls, opens others. Like Tetragon's
// fake on the wire, every stream yields the agent's entries, then stays
// open: Send delivers more entries to the open streams of every connection,
// and Break ends each with an errs.ErrUnavailable. After EndAfterEntries a
// stream ends instead. It is safe for concurrent use.
type Agent struct {
	*Conn

	mu       sync.Mutex
	es       []ledger.Entry
	ending   bool
	refusal  error
	info     health.AgentInfo
	infoErr  error
	policies policyStore
	conns    []*Conn
	streams  map[*fakeStream]struct{}
}

// Conn is one connection to the fake agent. Closing it ends only its own
// streams.
type Conn struct {
	a      *Agent
	closed bool          // guarded by a.mu
	stream health.Stream // guarded by a.mu
}

// fakeStream is one open Events call; items carries what Send and Break
// give it, in order, until gone is closed.
type fakeStream struct {
	conn  *Conn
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
	a := &Agent{
		es:      es,
		info:    health.AgentInfo{Version: "v1.8.0", Running: true},
		streams: map[*fakeStream]struct{}{},
	}
	a.Conn = a.Connect()
	return a
}

// Connect opens a new connection, with zero counters.
func (a *Agent) Connect() *Conn {
	a.mu.Lock()
	defer a.mu.Unlock()
	c := &Conn{a: a}
	a.conns = append(a.conns, c)
	return c
}

// EndAfterEntries makes every stream end once it yielded the agent's
// entries, as a recording does, and returns a.
func (a *Agent) EndAfterEntries() *Agent {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.ending = true
	return a
}

// RefuseStreams makes every stream opened from now on yield err before any
// entry, and end, as Tetragon refuses a filter it cannot compile; nil
// serves streams again.
func (a *Agent) RefuseStreams(err error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.refusal = err
}

// SetInfo sets what Info answers: info, or err when it is not nil.
func (a *Agent) SetInfo(info health.AgentInfo, err error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.info, a.infoErr = info, err
}

// SetStream sets the counters every connection open now reports; entries
// yielded later add to Received.
func (a *Agent) SetStream(s health.Stream) {
	a.mu.Lock()
	defer a.mu.Unlock()
	for _, c := range a.conns {
		if !c.closed {
			c.stream = s
		}
	}
}

// Send delivers es, in order, to every stream open now.
func (a *Agent) Send(es ...ledger.Entry) {
	for _, s := range a.open(every, false) {
		for _, e := range es {
			s.put(fakeItem{e: e})
		}
	}
}

// Break ends every stream open now with an errs.ErrUnavailable, after what
// was sent to it before.
func (a *Agent) Break() { a.BreakWith(errAgentBroken) }

// BreakWith ends every stream open now with err, after what was sent to it
// before.
func (a *Agent) BreakWith(err error) {
	for _, s := range a.open(every, true) {
		s.put(fakeItem{err: err})
	}
}

// open returns the open streams match accepts; with remove, they are no
// longer open.
func (a *Agent) open(match func(*fakeStream) bool, remove bool) []*fakeStream {
	a.mu.Lock()
	defer a.mu.Unlock()
	var out []*fakeStream
	for s := range a.streams {
		if !match(s) {
			continue
		}
		out = append(out, s)
		if remove {
			delete(a.streams, s)
		}
	}
	return out
}

func every(*fakeStream) bool { return true }

// put hands it to the stream, or drops it once the stream has ended.
func (s *fakeStream) put(it fakeItem) {
	select {
	case s.items <- it:
	case <-s.gone:
	}
}

// Events yields the agent's entries, then what Send and Break give the
// stream, until the context ends or the consumer stops.
func (c *Conn) Events(ctx context.Context) iter.Seq2[ledger.Entry, error] {
	return func(yield func(ledger.Entry, error) bool) {
		s, es, ending, err := c.subscribe()
		if err != nil {
			yield(ledger.Entry{}, err)
			return
		}
		defer c.a.unsubscribe(s)
		for _, e := range es {
			if ctx.Err() != nil || !c.yield(yield, e) {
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
				if !c.yield(yield, it.e) {
					return
				}
			}
		}
	}
}

// subscribe opens a stream; it fails once the connection is closed, or
// while the agent refuses streams.
func (c *Conn) subscribe() (*fakeStream, []ledger.Entry, bool, error) {
	a := c.a
	a.mu.Lock()
	defer a.mu.Unlock()
	switch {
	case c.closed:
		return nil, nil, false, errAgentClosed
	case a.refusal != nil:
		return nil, nil, false, a.refusal
	}
	s := &fakeStream{conn: c, items: make(chan fakeItem, 64), gone: make(chan struct{})}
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
func (c *Conn) yield(yield func(ledger.Entry, error) bool, e ledger.Entry) bool {
	c.a.mu.Lock()
	c.stream.Received++
	c.a.mu.Unlock()
	return yield(e, nil)
}

// Info answers what SetInfo set; it fails once the connection is closed.
func (c *Conn) Info(context.Context) (health.AgentInfo, error) {
	a := c.a
	a.mu.Lock()
	defer a.mu.Unlock()
	if c.closed {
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
func (c *Conn) Stream() health.Stream {
	c.a.mu.Lock()
	defer c.a.mu.Unlock()
	return c.stream
}

// Close ends the connection's open streams with an errs.ErrUnavailable;
// its Info and Events then fail. Closing twice is harmless.
func (c *Conn) Close() error {
	c.a.mu.Lock()
	c.closed = true
	c.a.mu.Unlock()
	for _, s := range c.a.open(func(s *fakeStream) bool { return s.conn == c }, true) {
		s.put(fakeItem{err: errAgentClosed})
	}
	return nil
}

var _ port.Agent = (*Conn)(nil)
