package fleet

import (
	"encoding/json"
	"time"
)

// Reverse RPC method names executed on remote agents over the outbound PQ channel.
const (
	RPCKernelLive       = "kernel_live"
	RPCFirewallLive     = "firewall_live"
	RPCMemoryProcesses  = "memory_processes"
	RPCMemoryProcess    = "memory_process"
	RPCForensicsSweep   = "forensics_sweep"
	RPCForensicsFIM     = "forensics_fim"
	RPCHardeningPosture = "hardening_posture"
	RPCPoliciesStatus   = "policies_status"
	RPCExecuteAction    = "execute_action"
)

// RPCRequest is dispatched from the hub to a connected remote node agent.
// On the wire, Params is encrypted end-to-end with HPKE MLKEM768X25519 and wrapped
// in a hub-signed composite ML-DSA-65 + Ed25519 SignedEnvelope.
type RPCRequest struct {
	ID         string          `json:"id"`
	NodeID     NodeID          `json:"node_id"`
	Method     string          `json:"method"`
	Params     json.RawMessage `json:"params,omitempty"`
	IssuedAt   time.Time       `json:"issued_at"`
	ExpiresAt  time.Time       `json:"expires_at"`
	SealedBody string          `json:"sealed_body,omitempty"` // HPKE ciphertext when encrypted end-to-end
}

// RPCReply is returned by the remote node agent to the hub for a given RequestID.
type RPCReply struct {
	RequestID  string          `json:"request_id"`
	NodeID     NodeID          `json:"node_id"`
	Status     int             `json:"status"`
	Error      string          `json:"error,omitempty"`
	Payload    json.RawMessage `json:"payload,omitempty"`
	SealedBody string          `json:"sealed_body,omitempty"` // HPKE ciphertext encrypted to hub public key
}

// RemoteActionRequest carries a human-sealed action dispatched to an opt-in node agent.
type RemoteActionRequest struct {
	Kind               string `json:"kind"` // kill-process, freeze-process, pause-container, isolate-container
	PID                uint32 `json:"pid,omitempty"`
	ContainerID        string `json:"container_id,omitempty"`
	SealedBy           string `json:"sealed_by"`
	Reason             string `json:"reason"`
	FourEyesApprovalID string `json:"four_eyes_approval_id,omitempty"`
}
