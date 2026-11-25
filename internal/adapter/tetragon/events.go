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

// Events opens a GetEvents stream and yields each event the ledger records,
// from now on. A stream that fails is yielded once as an errs.Unavailable and
// ends the sequence; a stream the agent ends cleanly, or a context that ends,
// ends it without an error.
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
		for err == nil {
			var ev *tetragon.GetEventsResponse
			if ev, err = st.Recv(); err != nil {
				break
			}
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
		yield(ledger.Entry{}, c.streamError(err))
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
// what it is: dropped process events, a throttle, or unmapped. An entry the
// domain refuses is unmapped too, and logged without its text.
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
			c.unmapped.Add(1)
		}
	default:
		c.unmapped.Add(1)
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

// streamError words a stream that failed: the agent went away, or it refused
// the stream, as Tetragon v1.8.0 refuses a filter it cannot compile, with
// UNKNOWN (pkg/server/server.go GetEventsListener).
func (c *Client) streamError(err error) error {
	if c.closed.Load() {
		return closedError()
	}
	st := status.Convert(err)
	if st.Code() == codes.Unavailable {
		return errs.Unavailable(title, "the event stream broke: "+st.Message())
	}
	return errs.Unavailable(title, "Tetragon refused the event stream: "+st.Message())
}
