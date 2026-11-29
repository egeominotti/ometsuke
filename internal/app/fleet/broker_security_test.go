package fleet_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	appfleet "github.com/egeominotti/ometsuke/internal/app/fleet"
	domainfleet "github.com/egeominotti/ometsuke/internal/domain/fleet"
)

// TestBrokerRejectsCrossNodeReplySpoofing verifies the NoCrossNodeDelivery invariant
// proven by specs/tla/ReverseRPCBroker.tla: a peer node B cannot spoof a reply for
// an in-flight RPC targeting node A even if it learns the exact RequestID.
func TestBrokerRejectsCrossNodeReplySpoofing(t *testing.T) {
	broker := appfleet.NewBroker(2 * time.Second)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	gotReq := make(chan domainfleet.RPCRequest, 1)
	go func() {
		req, err := broker.Poll(ctx, "node-a")
		if err == nil && req != nil {
			gotReq <- *req
		}
	}()

	deadline := time.Now().Add(time.Second)
	for !broker.OnlineTunnels()["node-a"] && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}

	replyDone := make(chan domainfleet.RPCReply, 1)
	go func() {
		rep, err := broker.Call(ctx, "node-a", domainfleet.RPCForensicsSweep, nil)
		if err != nil {
			t.Errorf("Call(node-a): %v", err)
			return
		}
		replyDone <- rep
	}()

	req := <-gotReq

	// Compromised peer node-b attempts to spoof a reply using node-a's RequestID.
	if broker.DeliverReply(domainfleet.RPCReply{
		RequestID: req.ID,
		NodeID:    "node-b",
		Status:    200,
		Payload:   json.RawMessage(`{"spoofed":true}`),
	}) {
		t.Fatal("DeliverReply accepted cross-node spoofed reply from node-b for node-a call")
	}

	// Legitimate node-a reply succeeds and reaches the waiting hub caller.
	if !broker.DeliverReply(domainfleet.RPCReply{
		RequestID: req.ID,
		NodeID:    "node-a",
		Status:    200,
		Payload:   json.RawMessage(`{"authentic":"node-a"}`),
	}) {
		t.Fatal("DeliverReply rejected legitimate reply from node-a")
	}

	got := <-replyDone
	if got.NodeID != "node-a" || string(got.Payload) != `{"authentic":"node-a"}` {
		t.Fatalf("unexpected reply delivered: %+v", got)
	}
}
