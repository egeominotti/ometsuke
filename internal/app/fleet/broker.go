package fleet

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/errs"
	domainfleet "github.com/egeominotti/ometsuke/internal/domain/fleet"
)

// Broker multiplexes outbound long-poll Reverse Live RPC channels for unlimited remote agents.
// Agents open outbound polls; the hub pushes signed/HPKE-encrypted RPCRequests and awaits replies.
type Broker struct {
	callTimeout time.Duration

	mu      sync.RWMutex
	nodes   map[domainfleet.NodeID]*nodeChannel
	pending map[string]pendingCall
	revoked map[domainfleet.NodeID]bool
}

type pendingCall struct {
	nodeID domainfleet.NodeID
	ch     chan domainfleet.RPCReply
}

const reconnectGrace = 5 * time.Second

type nodeChannel struct {
	queue      chan domainfleet.RPCRequest
	cancel     chan struct{}
	once       sync.Once
	refs       int
	lastActive time.Time
}

func (n *nodeChannel) close() {
	n.once.Do(func() { close(n.cancel) })
}

// NewBroker constructs a Reverse Live RPC broker with the given per-call timeout.
func NewBroker(callTimeout time.Duration) *Broker {
	if callTimeout <= 0 {
		callTimeout = 15 * time.Second
	}
	return &Broker{
		callTimeout: callTimeout,
		nodes:       make(map[domainfleet.NodeID]*nodeChannel, 64),
		pending:     make(map[string]pendingCall, 64),
		revoked:     make(map[domainfleet.NodeID]bool, 16),
	}
}

// Poll blocks until an RPCRequest arrives for nodeID, ctx expires, or CloseNode revokes the tunnel.
// Returning (nil, nil) signals a clean long-poll heartbeat window expiry.
func (b *Broker) Poll(ctx context.Context, nodeID domainfleet.NodeID) (*domainfleet.RPCRequest, error) {
	now := time.Now().UTC()
	b.mu.Lock()
	if b.revoked[nodeID] {
		b.mu.Unlock()
		return nil, errs.Invalid("Tunnel closed", "Node tunnel was revoked.")
	}
	ch, ok := b.nodes[nodeID]
	if !ok {
		if len(b.nodes) > 256 {
			b.evictIdleLocked(now)
		}
		ch = &nodeChannel{queue: make(chan domainfleet.RPCRequest, 32), cancel: make(chan struct{})}
		b.nodes[nodeID] = ch
	}
	ch.refs++
	ch.lastActive = now
	b.mu.Unlock()

	defer func() {
		b.mu.Lock()
		ch.refs--
		ch.lastActive = time.Now().UTC()
		b.mu.Unlock()
	}()

	select {
	case req := <-ch.queue:
		return &req, nil
	case <-ch.cancel:
		return nil, errs.Invalid("Tunnel closed", "Node tunnel was closed by revocation or reconnect.")
	case <-ctx.Done():
		if ctx.Err() == context.DeadlineExceeded {
			return nil, nil
		}
		return nil, ctx.Err()
	}
}

// Call dispatches one RPCRequest to nodeID and waits for its RPCReply.
func (b *Broker) Call(ctx context.Context, nodeID domainfleet.NodeID, method string, params json.RawMessage) (domainfleet.RPCReply, error) {
	return b.CallRequest(ctx, domainfleet.RPCRequest{
		ID:        newRPCID(),
		NodeID:    nodeID,
		Method:    method,
		Params:    params,
		IssuedAt:  time.Now().UTC(),
		ExpiresAt: time.Now().UTC().Add(b.callTimeout),
	})
}

// CallRequest dispatches a pre-built (optionally HPKE-sealed) RPCRequest to nodeID.
func (b *Broker) CallRequest(ctx context.Context, req domainfleet.RPCRequest) (domainfleet.RPCReply, error) {
	if req.ID == "" {
		req.ID = newRPCID()
	}
	now := time.Now().UTC()
	b.mu.Lock()
	ch, ok := b.nodes[req.NodeID]
	if ok && ch.refs <= 0 && now.Sub(ch.lastActive) > reconnectGrace {
		delete(b.nodes, req.NodeID)
		ch.close()
		ok = false
	}
	b.mu.Unlock()
	if !ok {
		return domainfleet.RPCReply{}, errs.Unavailable(
			fmt.Sprintf("Remote node %q is offline", req.NodeID),
			"No active Post-Quantum reverse tunnel is currently connected from this node.",
		)
	}

	replyCh := make(chan domainfleet.RPCReply, 1)
	b.mu.Lock()
	b.pending[req.ID] = pendingCall{nodeID: req.NodeID, ch: replyCh}
	b.mu.Unlock()
	defer func() {
		b.mu.Lock()
		delete(b.pending, req.ID)
		b.mu.Unlock()
	}()

	callCtx, cancel := context.WithTimeout(ctx, b.callTimeout)
	defer cancel()

	select {
	case ch.queue <- req:
	case <-ch.cancel:
		return domainfleet.RPCReply{}, errs.Unavailable("Remote node tunnel closed", "Node disconnected while queueing RPC.")
	case <-callCtx.Done():
		return domainfleet.RPCReply{}, errs.Unavailable("Remote node busy", "RPC queue full or timed out.")
	}

	select {
	case rep := <-replyCh:
		return rep, nil
	case <-ch.cancel:
		return domainfleet.RPCReply{}, errs.Unavailable("Remote node disconnected", "Tunnel closed before receiving RPC reply.")
	case <-callCtx.Done():
		return domainfleet.RPCReply{}, errs.Unavailable("Remote node timeout", "Node did not reply within the RPC deadline.")
	}
}

// DeliverReply routes a reply from a remote node agent back to the waiting Call caller,
// enforcing NoCrossNodeDelivery (verified by specs/tla/ReverseRPCBroker.tla): a reply
// authenticated as node B is strictly rejected if the pending call targeted node A.
func (b *Broker) DeliverReply(reply domainfleet.RPCReply) bool {
	b.mu.RLock()
	revoked := b.revoked[reply.NodeID]
	p, ok := b.pending[reply.RequestID]
	b.mu.RUnlock()
	if revoked || !ok || p.nodeID != reply.NodeID {
		return false
	}
	select {
	case p.ch <- reply:
		return true
	default:
		return false
	}
}

// Shutdown closes every active reverse-RPC long-poll channel so HTTP shutdown exits immediately.
func (b *Broker) Shutdown() {
	b.mu.Lock()
	channels := make([]*nodeChannel, 0, len(b.nodes))
	for id, ch := range b.nodes {
		channels = append(channels, ch)
		delete(b.nodes, id)
	}
	b.mu.Unlock()
	for _, ch := range channels {
		ch.close()
	}
}

func (b *Broker) evictIdleLocked(now time.Time) {
	cutoff := reconnectGrace * 6
	for id, ch := range b.nodes {
		if ch.refs <= 0 && now.Sub(ch.lastActive) > cutoff {
			delete(b.nodes, id)
			ch.close()
		}
	}
}

// CloseNode immediately terminates all active pollers and in-flight calls for nodeID
// and marks nodeID revoked so racing pre-auth polls cannot recreate a live tunnel.
func (b *Broker) CloseNode(nodeID domainfleet.NodeID) {
	b.mu.Lock()
	b.revoked[nodeID] = true
	ch, ok := b.nodes[nodeID]
	if ok {
		delete(b.nodes, nodeID)
	}
	b.mu.Unlock()
	if ok {
		ch.close()
	}
}

// AllowNode clears a previous revocation tombstone when a freshly enrolled nodeID is registered.
func (b *Broker) AllowNode(nodeID domainfleet.NodeID) {
	b.mu.Lock()
	delete(b.revoked, nodeID)
	b.mu.Unlock()
}

// OnlineTunnels returns a snapshot set of node IDs currently holding a live poll tunnel.
func (b *Broker) OnlineTunnels() map[domainfleet.NodeID]bool {
	now := time.Now().UTC()
	b.mu.RLock()
	defer b.mu.RUnlock()
	out := make(map[domainfleet.NodeID]bool, len(b.nodes))
	for id, ch := range b.nodes {
		if ch.refs > 0 || now.Sub(ch.lastActive) <= reconnectGrace {
			out[id] = true
		}
	}
	return out
}

func newRPCID() string {
	var b [12]byte
	_, _ = rand.Read(b[:])
	return "rpc-" + hex.EncodeToString(b[:])
}
