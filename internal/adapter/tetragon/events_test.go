package tetragon_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/tetragon"
	"github.com/egeominotti/ometsuke/internal/adapter/tetragon/tetragontest"
	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/health"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// first reads a's stream until its first entry.
func first(t *testing.T, a port.Agent) {
	t.Helper()
	for _, err := range a.Events(t.Context()) {
		if err != nil {
			t.Fatal(err)
		}
		break
	}
}

func TestTheFilterIsSent(t *testing.T) {
	s := tetragontest.Start(t, tetragontest.Options{Recording: lab})
	expr := `process_exec.process.binary == "/usr/bin/true"`
	first(t, dial(t, s, tetragon.Dialer{Filter: expr}))
	if got := s.Filters(); !slices.Equal(got, []string{expr}) {
		t.Errorf("Filters = %q, want [%q]", got, expr)
	}
}

func TestNoFilterSendsNoAllowList(t *testing.T) {
	s := tetragontest.Start(t, tetragontest.Options{Recording: lab})
	first(t, dial(t, s, tetragon.Dialer{}))
	if reqs := s.Requests(); len(reqs) != 1 || reqs[0].GetAllowList() != nil {
		t.Errorf("Requests = %v, want one without an allow list", reqs)
	}
}

// afterRecording consumes the recording of s on a, sends lines followed by
// the recording's first line again, and returns the stream counters and the
// entries yielded after the recording, once that last line arrived.
func afterRecording(t *testing.T, s *tetragontest.Server, a port.Agent, lines ...string) (health.Stream, []ledger.Entry) {
	t.Helper()
	marker := labEntries(t)[0]
	firstLine, _, _ := strings.Cut(readFile(t, lab), "\n")
	var after []ledger.Entry
	n := 0
	done := make(chan struct{})
	go func() {
		defer close(done)
		for e, err := range a.Events(t.Context()) {
			if err != nil {
				t.Error(err)
				return
			}
			if n++; n == 53 {
				s.Send(append(lines, firstLine)...)
				continue
			}
			if n > 53 {
				after = append(after, e)
				if e.ID == marker.ID {
					return
				}
			}
		}
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("the sent lines did not arrive within 5 s")
	}
	return a.Stream(), after
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestARateLimitEventIsCounted(t *testing.T) {
	s := tetragontest.Start(t, tetragontest.Options{Recording: lab})
	st, after := afterRecording(t, s, dial(t, s, tetragon.Dialer{}),
		`{"rate_limit_info":{"number_of_dropped_process_events":"7"},"time":"2026-11-25T12:30:00Z"}`)
	if st.RateLimited != 7 || st.Received != 55 || st.Skipped != 0 || st.Refused != 0 || len(after) != 1 {
		t.Errorf("Stream = %+v, %d entries after the recording, want 7 rate limited, 55 received and only the marker", st, len(after))
	}
}

func TestAThrottleEventIsCounted(t *testing.T) {
	s := tetragontest.Start(t, tetragontest.Options{Recording: lab})
	st, after := afterRecording(t, s, dial(t, s, tetragon.Dialer{}),
		`{"process_throttle":{"type":"THROTTLE_START","cgroup":"lab"},"time":"2026-11-25T12:30:00Z"}`,
		`{"process_throttle":{"type":"THROTTLE_STOP","cgroup":"lab"},"time":"2026-11-25T12:30:01Z"}`)
	if st.Throttled != 2 || st.Skipped != 0 || st.Refused != 0 || len(after) != 1 {
		t.Errorf("Stream = %+v, %d entries after the recording, want 2 throttled and only the marker", st, len(after))
	}
}

func TestAnEventTheLedgerDoesNotRecordIsCounted(t *testing.T) {
	s := tetragontest.Start(t, tetragontest.Options{Recording: lab})
	st, after := afterRecording(t, s, dial(t, s, tetragon.Dialer{}),
		`{"test":{"arg0":"1"},"time":"2026-11-25T12:30:00Z"}`)
	if st.Skipped != 1 || st.Refused != 0 || len(after) != 1 {
		t.Errorf("Stream = %+v, %d entries after the recording, want 1 skipped, none refused, and only the marker", st, len(after))
	}
}

func TestAnEntryTheLedgerRefusesIsCounted(t *testing.T) {
	s := tetragontest.Start(t, tetragontest.Options{Recording: lab})
	st, after := afterRecording(t, s, dial(t, s, tetragon.Dialer{}),
		`{"process_exec":{"process":{"pid":1,"binary":"/bin/true"}},"node_name":"lab","time":"2026-11-25T12:30:00Z"}`)
	if st.Refused != 1 || st.Skipped != 0 || len(after) != 1 {
		t.Errorf("Stream = %+v, %d entries after the recording, want 1 refused, none skipped, and only the marker", st, len(after))
	}
}

// endOfStream reads a's stream, calls then once the recording's 53 entries
// arrived, and returns the errors the stream yielded until it ended, within
// 5 s.
func endOfStream(t *testing.T, ctx context.Context, a port.Agent, then func()) []error {
	t.Helper()
	var failures []error
	done := make(chan struct{})
	go func() {
		defer close(done)
		n := 0
		for _, err := range a.Events(ctx) {
			if err != nil {
				failures = append(failures, err)
				continue
			}
			if n++; n == 53 {
				go then()
			}
		}
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("the stream did not end within 5 s")
	}
	return failures
}

// broke checks that failures is one errs.Unavailable saying the stream
// broke, and no refusal.
func broke(t *testing.T, failures []error) {
	t.Helper()
	_, detail, _ := errs.Words(errors.Join(failures...))
	if len(failures) != 1 || !errors.Is(failures[0], errs.ErrUnavailable) || errors.Is(failures[0], tetragon.ErrRefused) ||
		errors.Is(failures[0], errs.ErrInvalid) || !strings.Contains(detail, "the event stream broke") {
		t.Errorf("the stream yielded %v, want one ErrUnavailable saying it broke", failures)
	}
}

func TestARestartBreaksTheStream(t *testing.T) {
	s := tetragontest.Start(t, tetragontest.Options{Recording: lab})
	a := dial(t, s, tetragon.Dialer{})
	broke(t, endOfStream(t, t.Context(), a, func() { s.BreakWith(status.Error(codes.Canceled, "context canceled")) }))
}

func TestUnknownAfterAnEventBreaksTheStream(t *testing.T) {
	s := tetragontest.Start(t, tetragontest.Options{Recording: lab})
	a := dial(t, s, tetragon.Dialer{})
	broke(t, endOfStream(t, t.Context(), a, func() { s.BreakWith(status.Error(codes.Unknown, "something")) }))
}

func TestAnOversizedMessageBreaksTheStream(t *testing.T) {
	s := tetragontest.Start(t, tetragontest.Options{Recording: lab})
	a := dial(t, s, tetragon.Dialer{})
	huge := fmt.Sprintf(`{"process_exec":{"process":{"exec_id":"eA==","binary":"/bin/x","arguments":%q}},"node_name":"lab","time":"2026-11-25T12:30:00Z"}`,
		strings.Repeat("a", 17<<20))
	broke(t, endOfStream(t, t.Context(), a, func() { s.Send(huge) }))
}

func TestARefusedFilterIsErrRefused(t *testing.T) {
	expr := `process_exec.process.no_such_field == 1`
	s := tetragontest.Start(t, tetragontest.Options{Recording: lab, RefuseFilter: expr})
	var failures []error
	for _, err := range dial(t, s, tetragon.Dialer{Filter: expr}).Events(t.Context()) {
		if err == nil {
			t.Fatal("a refused stream yielded an entry")
		}
		failures = append(failures, err)
	}
	if len(failures) != 1 || !errors.Is(failures[0], tetragon.ErrRefused) || !errors.Is(failures[0], errs.ErrInvalid) ||
		errors.Is(failures[0], errs.ErrUnavailable) || !strings.Contains(failures[0].Error(), "error compiling CEL expression") {
		t.Errorf("Events yielded %v, want one ErrRefused, ErrInvalid, with Tetragon's words", failures)
	}
}

func TestCancellingAWaitingStreamEndsItWithoutAnError(t *testing.T) {
	s := tetragontest.Start(t, tetragontest.Options{Recording: lab})
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	// The stream holds open after the recording: Recv is blocked when the
	// context ends.
	if failures := endOfStream(t, ctx, dial(t, s, tetragon.Dialer{}), func() {
		time.Sleep(50 * time.Millisecond)
		cancel()
	}); len(failures) != 0 {
		t.Errorf("a cancelled stream yielded %v, want no error", failures)
	}
}
