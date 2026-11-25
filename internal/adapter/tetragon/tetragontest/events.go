package tetragontest

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"slices"

	"github.com/cilium/tetragon/api/v1/tetragon"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// maxLine is the longest line of a recording or of Send, in bytes.
const maxLine = 4 << 20

// stream is one open GetEvents call. items carries, in order, what Send and
// Break give it, until gone is closed.
type stream struct {
	items chan item
	gone  chan struct{}
}

// item is an event to send, or the error that ends the stream.
type item struct {
	ev  *tetragon.GetEventsResponse
	err error
}

// put hands it to the stream, or drops it once the stream has ended.
func (st *stream) put(it item) {
	select {
	case st.items <- it:
	case <-st.gone:
	}
}

// GetEvents records the request and refuses it, before any event, when its
// allow list holds Options.RefuseFilter. Otherwise it sends the recording,
// then either ends with OK or sends what Send and Break give it until the
// client goes away. Unlike Tetragon, which sends only what it observes after
// a stream opened, the fake sends the whole recording again on every stream.
func (v service) GetEvents(req *tetragon.GetEventsRequest, out grpc.ServerStreamingServer[tetragon.GetEventsResponse]) error {
	if v.s.refuses(req) {
		v.s.record(req)
		// What Tetragon v1.8.0 answers a filter it cannot compile: a plain
		// error, which gRPC sends as UNKNOWN (pkg/server GetEventsListener).
		return status.Error(codes.Unknown, "error compiling CEL expression: tetragontest refuses "+v.s.refuse)
	}
	st := v.s.subscribe(req)
	defer v.s.unsubscribe(st)
	for _, ev := range v.s.recording {
		if err := out.Send(ev); err != nil {
			return err
		}
	}
	if v.s.ending {
		return nil
	}
	for {
		select {
		case <-out.Context().Done():
			return out.Context().Err()
		case it := <-st.items:
			if it.err != nil {
				return it.err
			}
			if err := out.Send(it.ev); err != nil {
				return err
			}
		}
	}
}

// refuses reports whether req's allow list holds the filter to refuse.
func (s *Server) refuses(req *tetragon.GetEventsRequest) bool {
	if s.refuse == "" {
		return false
	}
	for _, f := range req.GetAllowList() {
		if slices.Contains(f.GetCelExpression(), s.refuse) {
			return true
		}
	}
	return false
}

func (s *Server) record(req *tetragon.GetEventsRequest) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.requests = append(s.requests, proto.CloneOf(req))
}

func (s *Server) subscribe(req *tetragon.GetEventsRequest) *stream {
	s.record(req)
	s.mu.Lock()
	defer s.mu.Unlock()
	st := &stream{items: make(chan item, 64), gone: make(chan struct{})}
	s.streams[st] = struct{}{}
	return st
}

func (s *Server) unsubscribe(st *stream) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.streams, st)
	close(st.gone)
}

// open returns the open streams; with remove, they are no longer open.
func (s *Server) open(remove bool) []*stream {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]*stream, 0, len(s.streams))
	for st := range s.streams {
		out = append(out, st)
		if remove {
			delete(s.streams, st)
		}
	}
	return out
}

// Send sends more events, as export JSON lines, to every stream open now,
// after what the stream was given before. A line that does not parse is a
// mistake in the test, and panics.
func (s *Server) Send(lines ...string) {
	evs := make([]*tetragon.GetEventsResponse, 0, len(lines))
	for i, line := range lines {
		ev, err := parse([]byte(line))
		if err != nil {
			panic(fmt.Sprintf("tetragontest: Send line %d: %v", i+1, err))
		}
		evs = append(evs, ev)
	}
	for _, st := range s.open(false) {
		for _, ev := range evs {
			st.put(item{ev: ev})
		}
	}
}

// Break ends every GetEvents stream open now with UNAVAILABLE, after what
// was sent to it before, as a socket that goes away does.
func (s *Server) Break() {
	s.BreakWith(status.Error(codes.Unavailable, "tetragontest: the stream was broken"))
}

// BreakWith ends every GetEvents stream open now with err, a gRPC status
// error, after what was sent to it before. An agent shutting down ends its
// streams with CANCELED (pkg/server/server.go at v1.8.0).
func (s *Server) BreakWith(err error) {
	for _, st := range s.open(true) {
		st.put(item{err: err})
	}
}

// Requests returns every GetEvents request seen, in order.
func (s *Server) Requests() []*tetragon.GetEventsRequest {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]*tetragon.GetEventsRequest, len(s.requests))
	for i, r := range s.requests {
		out[i] = proto.CloneOf(r)
	}
	return out
}

// Filters returns the cel_expression of each allow-list filter of every
// GetEvents request seen, in order.
func (s *Server) Filters() []string {
	var out []string
	for _, r := range s.Requests() {
		for _, f := range r.GetAllowList() {
			out = append(out, f.GetCelExpression()...)
		}
	}
	return out
}

// readRecording parses every line of the recording at path; blank lines are
// skipped.
func readRecording(path string) ([]*tetragon.GetEventsResponse, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("tetragontest: %w", err)
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(nil, maxLine)
	var out []*tetragon.GetEventsResponse
	for n := 1; sc.Scan(); n++ {
		line := bytes.TrimSpace(sc.Bytes())
		if len(line) == 0 {
			continue
		}
		ev, err := parse(line)
		if err != nil {
			return nil, fmt.Errorf("tetragontest: %s line %d: %w", path, n, err)
		}
		out = append(out, ev)
	}
	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("tetragontest: read %s: %w", path, err)
	}
	return out, nil
}

// parse decodes one export line as the replay does, ignoring unknown fields.
func parse(line []byte) (*tetragon.GetEventsResponse, error) {
	ev := &tetragon.GetEventsResponse{}
	if err := (protojson.UnmarshalOptions{DiscardUnknown: true}).Unmarshal(line, ev); err != nil {
		return nil, err
	}
	return ev, nil
}
