package bootstrap

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/action"
	"github.com/egeominotti/ometsuke/internal/domain/audit"
	domainfleet "github.com/egeominotti/ometsuke/internal/domain/fleet"
)

type stubActionExecutor struct {
	called int
	last   action.Request
}

func (s *stubActionExecutor) Execute(_ context.Context, req action.Request) (action.Outcome, error) {
	s.called++
	s.last = req
	if err := req.Check(); err != nil {
		return action.Outcome{}, err
	}
	return action.Outcome{
		ExecutedAt: time.Now().UTC(),
		Kind:       req.Kind,
		Target:     string(req.ContainerID),
		Success:    true,
		Detail:     "ok",
	}, nil
}

func TestHandleAgentRPCExecuteActionRequiresOptInAndConstructsValidSeal(t *testing.T) {
	ring := newRecentRing(8)
	makeReq := func(body domainfleet.RemoteActionRequest) domainfleet.RPCRequest {
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		return domainfleet.RPCRequest{ID: "rpc-1", Method: domainfleet.RPCExecuteAction, Params: raw}
	}

	t.Run("refuses when allow-remote-actions is false", func(t *testing.T) {
		exec := &stubActionExecutor{}
		rep := handleAgentRPC(t.Context(), makeReq(domainfleet.RemoteActionRequest{
			Kind: "freeze-process", PID: 4242, SealedBy: "alice", Reason: "Confirmed reverse shell",
		}), nil, ring, exec, AgentConfig{AllowRemoteActions: false})
		if rep.Status != http.StatusForbidden {
			t.Fatalf("status = %d, want 403 (%s)", rep.Status, rep.Error)
		}
		if exec.called != 0 {
			t.Fatalf("executor called %d times, want 0", exec.called)
		}
	})

	t.Run("refuses blank operator or reason", func(t *testing.T) {
		exec := &stubActionExecutor{}
		rep := handleAgentRPC(t.Context(), makeReq(domainfleet.RemoteActionRequest{
			Kind: "freeze-process", PID: 4242, SealedBy: "   ", Reason: "valid",
		}), nil, ring, exec, AgentConfig{AllowRemoteActions: true})
		if rep.Status != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400", rep.Status)
		}
		if exec.called != 0 {
			t.Fatalf("executor called %d times, want 0", exec.called)
		}
	})

	t.Run("executes sealed freeze-process with valid audit.Seal", func(t *testing.T) {
		exec := &stubActionExecutor{}
		rep := handleAgentRPC(t.Context(), makeReq(domainfleet.RemoteActionRequest{
			Kind: "freeze-process", PID: 4242, SealedBy: "alice@example.com", Reason: "  Confirmed reverse shell  ",
		}), nil, ring, exec, AgentConfig{AllowRemoteActions: true})
		if rep.Status != http.StatusOK {
			t.Fatalf("status = %d, want 200 (err=%s)", rep.Status, rep.Error)
		}
		if exec.called != 1 {
			t.Fatalf("executor called %d times, want 1", exec.called)
		}
		if exec.last.Kind != action.KindFreezeProcess || exec.last.PID != 4242 {
			t.Fatalf("unexpected request: %+v", exec.last)
		}
		if exec.last.Seal.By.Kind != audit.KindOperator || exec.last.Seal.By.Name != "alice@example.com" {
			t.Fatalf("unexpected seal actor: %+v", exec.last.Seal.By)
		}
		if exec.last.Seal.Verdict != audit.Approved || exec.last.Seal.Reason != "Confirmed reverse shell" {
			t.Fatalf("unexpected seal verdict/reason: %+v", exec.last.Seal)
		}
	})

	t.Run("refuses PID 1 even with valid seal", func(t *testing.T) {
		exec := &stubActionExecutor{}
		rep := handleAgentRPC(t.Context(), makeReq(domainfleet.RemoteActionRequest{
			Kind: "kill-process", PID: 1, SealedBy: "alice", Reason: "must fail",
		}), nil, ring, exec, AgentConfig{AllowRemoteActions: true})
		if rep.Status != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400", rep.Status)
		}
	})

	t.Run("executes sealed pause-container", func(t *testing.T) {
		exec := &stubActionExecutor{}
		rep := handleAgentRPC(t.Context(), makeReq(domainfleet.RemoteActionRequest{
			Kind: "pause-container", ContainerID: "abcdef0123456789", SealedBy: "bob", Reason: "Isolate rogue agent",
		}), nil, ring, exec, AgentConfig{AllowRemoteActions: true})
		if rep.Status != http.StatusOK {
			t.Fatalf("status = %d, want 200 (err=%s)", rep.Status, rep.Error)
		}
		if exec.last.ContainerID != "abcdef0123456789" {
			t.Fatalf("container_id = %q, want abcdef0123456789", exec.last.ContainerID)
		}
	})
}

func TestResolveDesiredPrecedencePrefersNodeOverClusterOverGlobal(t *testing.T) {
	got := resolveDesiredPrecedence([]domainfleet.DesiredPolicy{
		{Name: "pol-a", NodeID: "", Cluster: "", Mode: "monitor", Revision: 5},
		{Name: "pol-a", NodeID: "", Cluster: "prod", Mode: "enforce", Revision: 3},
		{Name: "pol-a", NodeID: "node-1", Cluster: "prod", Mode: "monitor", Revision: 2},
		{Name: "pol-b", NodeID: "", Cluster: "prod", Mode: "enforce", Revision: 1},
		{Name: "pol-b", NodeID: "", Cluster: "", Mode: "monitor", Revision: 9},
	})
	if len(got) != 2 {
		t.Fatalf("len = %d, want 2: %+v", len(got), got)
	}
	if got[0].Name != "pol-a" || got[0].Mode != "monitor" || got[0].NodeID != "node-1" {
		t.Fatalf("pol-a = %+v, want node-1 monitor", got[0])
	}
	if got[1].Name != "pol-b" || got[1].Mode != "enforce" || got[1].Cluster != "prod" {
		t.Fatalf("pol-b = %+v, want cluster prod enforce", got[1])
	}
}

func TestLoadOrCreateHubPQIdentityRefusesOverwriteOnCorruptFile(t *testing.T) {
	dir := t.TempDir()
	keyPath := filepath.Join(dir, "fleet-hub.key")
	if err := os.WriteFile(keyPath, []byte("{corrupt-json"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := loadOrCreateHubPQIdentity(dir); err == nil {
		t.Fatal("expected loadOrCreateHubPQIdentity to fail on corrupt key file")
	}
	raw, err := os.ReadFile(keyPath)
	if err != nil || string(raw) != "{corrupt-json" {
		t.Fatalf("corrupt key file was overwritten: %q err=%v", raw, err)
	}
}

func TestVerifyAuditFailsWhenLedgerDBIsMissingWithoutCreatingFile(t *testing.T) {
	dir := t.TempDir()
	if _, err := VerifyAudit(t.Context(), dir); err == nil {
		t.Fatal("expected VerifyAudit to fail when ledger.db does not exist")
	}
	if _, err := os.Stat(filepath.Join(dir, ledgerName)); !os.IsNotExist(err) {
		t.Fatalf("VerifyAudit created unexpected ledger file: err=%v", err)
	}
}
