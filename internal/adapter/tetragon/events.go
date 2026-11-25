package tetragon

import (
	"context"
	"errors"
	"io"
	"iter"

	"github.com/cilium/tetragon/api/v1/tetragon"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/egeominotti/ometsuke/internal/adapter/shared/tetragonmap"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

// ErrRefused reports a stream Tetragon refused before sending anything, as
// it refuses a filter it cannot compile. Asking again is refused again, so
// it is not worth a reconnect. The error yielded matches both ErrRefused and
// errs.ErrInvalid, the kind code outside the adapters tests for; it never
// matches errs.ErrUnavailable.
var ErrRefused = errors.New("Tetragon refused the event stream")

// refusal is ErrRefused with Tetragon's words.
type refusal struct{ msg string }

func (r *refusal) Error() string { return ErrRefused.Error() + ": " + r.msg }

func (r *refusal) Is(target error) bool { return target == ErrRefused || target == errs.ErrInvalid }

// Events opens a GetEvents stream and yields each event the ledger records,
// from now on. A stream Tetragon refuses before sending anything yields one
// error matching ErrRefused and errs.ErrInvalid. Any other failure, a
// restart included, yields one errs.Unavailable. A stream the agent ends
// cleanly, or a context that ends, ends the sequence without an error; on a
// live agent a clean end means the agent stopped, so whoever reads it
// reconnects all the same.
func (c *Client) Events(ctx context.Context) iter.Seq2[ledger.Entry, error] {
	return func(yield func(ledger.Entry, error) bool) {
		if c.closed.Load() {
			yield(ledger.Entry{}, closedError())
			return
		}
		// Ending the stream's context when the consumer stops ends the
		// stream on the agent too.
		sctx, cancel := context.WithCancel(ctx)
		defer cancel()
		st, err := c.api.GetEvents(sctx, c.request())
		received := false
		for err == nil {
			var ev *tetragon.GetEventsResponse
			if ev, err = st.Recv(); err != nil {
				break
			}
			received = true
			e, ok := c.entry(ev)
			if !ok {
				continue
			}
			if ctx.Err() != nil || !yield(e, nil) {
				return
			}
		}
		if errors.Is(err, io.EOF) || ctx.Err() != nil {
			return
		}
		yield(ledger.Entry{}, c.streamError(err, received))
	}
}

// request asks for every event, or for those Filter matches.
func (c *Client) request() *tetragon.GetEventsRequest {
	req := &tetragon.GetEventsRequest{}
	if c.filter != "" {
		req.AllowList = []*tetragon.Filter{{CelExpression: []string{c.filter}}}
	}
	return req
}

// entry counts ev and maps it. An event that is not an entry is counted by
// what it is: dropped process events, a throttle, or a type the ledger skips
// by design. A process event the domain refuses is counted as refused, a
// loss at the ledger, and logged without its text.
func (c *Client) entry(ev *tetragon.GetEventsResponse) (ledger.Entry, bool) {
	c.received.Add(1)
	e, err := tetragonmap.Entry(ev)
	switch {
	case err == nil:
		return e, true
	case errors.Is(err, tetragonmap.ErrNotProcessEvent):
		switch body := ev.GetEvent().(type) {
		case *tetragon.GetEventsResponse_RateLimitInfo:
			c.rateLimited.Add(body.RateLimitInfo.GetNumberOfDroppedProcessEvents())
		case *tetragon.GetEventsResponse_ProcessThrottle:
			c.throttled.Add(1)
		default:
			c.skipped.Add(1)
		}
	default:
		c.refused.Add(1)
		c.log.Debug("tetragon: the ledger refused an event", "event", eventName(ev), "error", err)
	}
	return ledger.Entry{}, false
}

// eventName is the name of the event's field in GetEventsResponse, such as
// "process_exec".
func eventName(ev *tetragon.GetEventsResponse) string {
	m := ev.ProtoReflect()
	if f := m.WhichOneof(m.Descriptor().Oneofs().ByName("event")); f != nil {
		return string(f.Name())
	}
	return "none"
}

// streamError words a stream that failed. Only UNKNOWN or INVALID_ARGUMENT
// before any event is a refusal: Tetragon v1.8.0 answers a filter it cannot
// compile with a plain error, which gRPC sends as UNKNOWN
// (pkg/server/server.go GetEventsListener). Everything else broke the
// stream: CANCELED from an agent shutting down (its handler returns its own
// context's error while cmd/tetragon stops the server), RESOURCE_EXHAUSTED
// from a message over maxMessage, UNAVAILABLE from a socket gone.
func (c *Client) streamError(err error, received bool) error {
	if c.closed.Load() {
		return closedError()
	}
	st := status.Convert(err)
	if !received && (st.Code() == codes.Unknown || st.Code() == codes.InvalidArgument) {
		return &refusal{msg: st.Message()}
	}
	return errs.Unavailable(title, "the event stream broke: "+st.Code().String()+": "+st.Message())
}
