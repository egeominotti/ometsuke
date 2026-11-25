package tetragontest_test

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/cilium/tetragon/api/v1/tetragon"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"

	"github.com/egeominotti/ometsuke/internal/adapter/tetragon/tetragontest"
)

const lab = "../../../../testdata/recordings/lab-docker-exec.jsonl"

// client opens a raw gRPC client on s, closed when the test ends.
func client(t *testing.T, s *tetragontest.Server) tetragon.FineGuidanceSensorsClient {
	t.Helper()
	conn, err := grpc.NewClient(s.Addr(), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return tetragon.NewFineGuidanceSensorsClient(conn)
}

func call(t *testing.T) context.Context {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	t.Cleanup(cancel)
	return ctx
}

// recv reads n events from st, failing the test on an error.
func recv(t *testing.T, st grpc.ServerStreamingClient[tetragon.GetEventsResponse], n int) []*tetragon.GetEventsResponse {
	t.Helper()
	var out []*tetragon.GetEventsResponse
	for range n {
		ev, err := st.Recv()
		if err != nil {
			t.Fatalf("Recv after %d events: %v", len(out), err)
		}
		out = append(out, ev)
	}
	return out
}

func TestInfoDefaultsToTheCapture(t *testing.T) {
	c := client(t, tetragontest.Start(t, tetragontest.Options{}))
	want, err := tetragontest.Capture()
	if err != nil {
		t.Fatal(err)
	}
	got, err := c.GetInfo(call(t), &tetragon.GetInfoRequest{})
	if err != nil || !proto.Equal(got, want) {
		t.Fatalf("GetInfo = %v, %v, want the capture", got, err)
	}
	if len(want.GetProbes()) == 0 || want.GetProbes()[0].GetName() != "override_return" {
		t.Errorf("the capture's first probe = %v, want override_return as Tetragon sent it", want.GetProbes())
	}
	v, err := c.GetVersion(call(t), &tetragon.GetVersionRequest{})
	if err != nil || v.GetVersion() != "v1.8.0" {
		t.Errorf("GetVersion = %v, %v, want the capture's v1.8.0", v, err)
	}
	h, err := c.GetHealth(call(t), &tetragon.GetHealthStatusRequest{})
	if err != nil || len(h.GetHealthStatus()) != 1 || h.GetHealthStatus()[0].GetStatus() != tetragon.HealthStatusResult_HEALTH_STATUS_RUNNING {
		t.Errorf("GetHealth = %v, %v, want running", h, err)
	}
}

func TestTheOptionsReplaceTheAnswers(t *testing.T) {
	c := client(t, tetragontest.Start(t, tetragontest.Options{
		Info:    &tetragon.GetInfoResponse{Version: "v0"},
		Version: "v1.9.9",
		Health: &tetragon.GetHealthStatusResponse{HealthStatus: []*tetragon.HealthStatus{{
			Event: tetragon.HealthStatusType_HEALTH_STATUS_TYPE_STATUS, Status: tetragon.HealthStatusResult_HEALTH_STATUS_STOPPED, Details: "stopped",
		}}},
	}))
	if i, err := c.GetInfo(call(t), &tetragon.GetInfoRequest{}); err != nil || i.GetVersion() != "v0" {
		t.Errorf("GetInfo = %v, %v", i, err)
	}
	if v, err := c.GetVersion(call(t), &tetragon.GetVersionRequest{}); err != nil || v.GetVersion() != "v1.9.9" {
		t.Errorf("GetVersion = %v, %v", v, err)
	}
	if h, err := c.GetHealth(call(t), &tetragon.GetHealthStatusRequest{}); err != nil || h.GetHealthStatus()[0].GetDetails() != "stopped" {
		t.Errorf("GetHealth = %v, %v", h, err)
	}
}

func TestEventsSendTheRecordingThenHoldUntilABreak(t *testing.T) {
	s := tetragontest.Start(t, tetragontest.Options{Recording: lab})
	st, err := client(t, s).GetEvents(t.Context(), &tetragon.GetEventsRequest{})
	if err != nil {
		t.Fatal(err)
	}
	evs := recv(t, st, 53)
	if evs[0].GetProcessExec().GetProcess().GetBinary() != "/bin/bash" {
		t.Errorf("first event = %v, want the recording's first line", evs[0])
	}
	s.Send(`{"rate_limit_info":{"number_of_dropped_process_events":"7"},"time":"2026-11-25T12:30:00Z"}`)
	if ev := recv(t, st, 1)[0]; ev.GetRateLimitInfo().GetNumberOfDroppedProcessEvents() != 7 {
		t.Errorf("sent event = %v, want the rate limit", ev)
	}
	s.Break()
	if _, err := st.Recv(); status.Code(err) != codes.Unavailable {
		t.Fatalf("Recv after Break = %v, want UNAVAILABLE", err)
	}
}

func TestEndAfterRecordingEndsTheStream(t *testing.T) {
	s := tetragontest.Start(t, tetragontest.Options{Recording: lab, EndAfterRecording: true})
	st, err := client(t, s).GetEvents(call(t), &tetragon.GetEventsRequest{})
	if err != nil {
		t.Fatal(err)
	}
	recv(t, st, 53)
	if _, err := st.Recv(); !errors.Is(err, io.EOF) {
		t.Fatalf("Recv after the recording = %v, want EOF", err)
	}
}

func TestEveryRequestIsRecorded(t *testing.T) {
	s := tetragontest.Start(t, tetragontest.Options{Recording: lab, EndAfterRecording: true})
	c := client(t, s)
	for _, req := range []*tetragon.GetEventsRequest{
		{AllowList: []*tetragon.Filter{{CelExpression: []string{"process_exec.process.pid > uint(1)"}}}},
		{},
	} {
		st, err := c.GetEvents(call(t), req)
		if err != nil {
			t.Fatal(err)
		}
		recv(t, st, 1)
	}
	if got := s.Filters(); len(got) != 1 || got[0] != "process_exec.process.pid > uint(1)" {
		t.Errorf("Filters = %q, want the one expression", got)
	}
	if reqs := s.Requests(); len(reqs) != 2 || len(reqs[1].GetAllowList()) != 0 {
		t.Errorf("Requests = %v, want two, the second without an allow list", reqs)
	}
}

func TestPolicyCallsAreNotServedYet(t *testing.T) {
	c := client(t, tetragontest.Start(t, tetragontest.Options{}))
	if _, err := c.AddTracingPolicy(call(t), &tetragon.AddTracingPolicyRequest{Yaml: "x"}); status.Code(err) != codes.Unimplemented {
		t.Errorf("AddTracingPolicy = %v, want UNIMPLEMENTED", err)
	}
	if _, err := c.ListTracingPolicies(call(t), &tetragon.ListTracingPoliciesRequest{}); status.Code(err) != codes.Unimplemented {
		t.Errorf("ListTracingPolicies = %v, want UNIMPLEMENTED", err)
	}
}

func TestServeEndsWithItsContextAndTheSocketCanBeServedAgain(t *testing.T) {
	dir, err := os.MkdirTemp("", "tt")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	sock := filepath.Join(dir, "tetragon.sock")
	ctx, cancel := context.WithCancel(t.Context())
	s, err := tetragontest.Serve(ctx, sock, tetragontest.Options{Recording: lab})
	if err != nil {
		t.Fatal(err)
	}
	st, err := client(t, s).GetEvents(t.Context(), &tetragon.GetEventsRequest{})
	if err != nil {
		t.Fatal(err)
	}
	recv(t, st, 53)
	cancel()
	s.Wait()
	if _, err := st.Recv(); err == nil {
		t.Fatal("the stream still delivers after the server ended")
	}
	if _, err := os.Stat(sock); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("the socket is still there: %v", err)
	}
	again, err := tetragontest.Serve(t.Context(), sock, tetragontest.Options{})
	if err != nil {
		t.Fatalf("serving the socket again: %v", err)
	}
	t.Cleanup(again.Stop)
	if _, err := client(t, again).GetVersion(call(t), &tetragon.GetVersionRequest{}); err != nil {
		t.Fatalf("GetVersion on the new server: %v", err)
	}
}

func TestABadRecordingIsRefused(t *testing.T) {
	dir := t.TempDir()
	rec := filepath.Join(dir, "bad.jsonl")
	if err := os.WriteFile(rec, []byte("{\"process_exec\":{}}\nnot json\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	short, err := os.MkdirTemp("", "tt")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(short) })
	if _, err := tetragontest.Serve(t.Context(), filepath.Join(short, "t.sock"), tetragontest.Options{Recording: rec}); err == nil {
		t.Fatal("Serve accepted a recording whose line 2 is not JSON")
	}
}

func TestARefusedFilterFailsBeforeAnyEvent(t *testing.T) {
	s := tetragontest.Start(t, tetragontest.Options{Recording: lab, RefuseFilter: "bad"})
	st, err := client(t, s).GetEvents(call(t), &tetragon.GetEventsRequest{AllowList: []*tetragon.Filter{{CelExpression: []string{"bad"}}}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.Recv(); status.Code(err) != codes.Unknown {
		t.Fatalf("Recv = %v, want UNKNOWN before any event", err)
	}
	if got := s.Filters(); len(got) != 1 || got[0] != "bad" {
		t.Errorf("Filters = %q, want the refused one recorded", got)
	}
	st, err = client(t, s).GetEvents(call(t), &tetragon.GetEventsRequest{})
	if err != nil {
		t.Fatal(err)
	}
	recv(t, st, 1)
}

func TestBreakWithEndsTheStreamsWithTheError(t *testing.T) {
	s := tetragontest.Start(t, tetragontest.Options{Recording: lab})
	st, err := client(t, s).GetEvents(t.Context(), &tetragon.GetEventsRequest{})
	if err != nil {
		t.Fatal(err)
	}
	recv(t, st, 53)
	s.BreakWith(status.Error(codes.Canceled, "context canceled"))
	if _, err := st.Recv(); status.Code(err) != codes.Canceled {
		t.Fatalf("Recv after BreakWith = %v, want CANCELED", err)
	}
}
