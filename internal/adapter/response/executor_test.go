package response

import (
	"context"
	"io"
	"net/http"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/action"
	"github.com/egeominotti/ometsuke/internal/domain/audit"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

type rtFunc func(*http.Request) (*http.Response, error)

func (f rtFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func approvedSeal(t *testing.T) audit.Seal {
	t.Helper()
	seal, err := audit.NewSeal(audit.Operator("alice@acme.io"), time.Date(2026, 11, 29, 4, 0, 0, 0, time.UTC), audit.Approved, "confirmed reverse shell", "")
	if err != nil {
		t.Fatal(err)
	}
	return seal
}

func TestSealedKillAndRefusals(t *testing.T) {
	var killedPID int
	exec := &Executor{
		killFn: func(pid int, sig syscall.Signal) error {
			killedPID = pid
			return nil
		},
		selfPID: 9999,
		now:     time.Now,
	}

	// Unsealed request must be refused.
	if _, err := exec.Execute(context.Background(), action.Request{
		Kind: action.KindKillProcess,
		PID:  4242,
	}); err == nil {
		t.Fatal("unsealed kill must be refused")
	}

	// Self PID must be refused.
	if _, err := exec.Execute(context.Background(), action.Request{
		Kind: action.KindKillProcess,
		PID:  9999,
		Seal: approvedSeal(t),
	}); err == nil {
		t.Fatal("self PID kill must be refused")
	}

	// Approved seal executes kill.
	out, err := exec.Execute(context.Background(), action.Request{
		Kind: action.KindKillProcess,
		PID:  4242,
		Seal: approvedSeal(t),
	})
	if err != nil || !out.Success || killedPID != 4242 {
		t.Fatalf("expected kill of 4242, got out=%+v err=%v pid=%d", out, err, killedPID)
	}
}

func TestSealedIsolateContainer(t *testing.T) {
	var calls []string
	exec := &Executor{
		dockerClient: &http.Client{Transport: rtFunc(func(r *http.Request) (*http.Response, error) {
			calls = append(calls, r.Method+" "+r.URL.Path)
			if strings.HasSuffix(r.URL.Path, "/json") {
				return &http.Response{
					StatusCode: http.StatusOK,
					Body:       io.NopCloser(strings.NewReader(`{"NetworkSettings":{"Networks":{"bridge":{},"prod-net":{}}}}`)),
					Header:     make(http.Header),
				}, nil
			}
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(strings.NewReader("")),
				Header:     make(http.Header),
			}, nil
		})},
		now: time.Now,
	}

	out, err := exec.Execute(context.Background(), action.Request{
		Kind:        action.KindIsolateContainer,
		ContainerID: ledger.ContainerID("0123456789abcdef"),
		Seal:        approvedSeal(t),
	})
	if err != nil || !out.Success || len(calls) != 3 {
		t.Fatalf("isolate failed: out=%+v err=%v calls=%v", out, err, calls)
	}
}
