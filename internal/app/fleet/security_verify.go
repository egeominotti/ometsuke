package fleet

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/egeominotti/ometsuke/internal/domain/errs"
	domainfleet "github.com/egeominotti/ometsuke/internal/domain/fleet"
	"github.com/egeominotti/ometsuke/internal/domain/pqc"
)

// VerifyAgentEnvelope checks BOTH the per-node SHA3-256 bearer token AND the composite
// Ed25519 + ML-DSA-65 SignedEnvelope bound to ctxLabel, preventing impersonation and replay.
func (s *HubSecurity) VerifyAgentEnvelope(ctx context.Context, rawToken, ctxLabel string, env pqc.SignedEnvelope) (domainfleet.NodeCredential, error) {
	nodeID := domainfleet.NodeID(env.NodeID)
	if err := domainfleet.ValidateNodeID(nodeID); err != nil {
		return domainfleet.NodeCredential{}, err
	}
	cred, ok, err := s.store.LookupActiveCredByNode(ctx, nodeID)
	if err != nil {
		return domainfleet.NodeCredential{}, err
	}
	if !ok {
		return domainfleet.NodeCredential{}, errors.New("node credentials not found or revoked")
	}
	gotHash := pqc.SHA3Hex(rawToken)
	if subtle.ConstantTimeCompare([]byte(gotHash), []byte(cred.TokenHash)) != 1 {
		return domainfleet.NodeCredential{}, errors.New("node bearer token mismatch")
	}
	if err := pqc.VerifyEnvelope(cred.Public, ctxLabel, env, s.now().UTC(), s.nonces); err != nil {
		return domainfleet.NodeCredential{}, err
	}
	return cred, nil
}

type pqHistoryStore interface {
	HasPQCredForNode(ctx context.Context, nodeID domainfleet.NodeID) (bool, error)
}

// LookupNodeCred returns the active Post-Quantum credential for nodeID.
func (s *HubSecurity) LookupNodeCred(ctx context.Context, nodeID domainfleet.NodeID) (domainfleet.NodeCredential, bool, error) {
	return s.store.LookupActiveCredByNode(ctx, nodeID)
}

// HasPQCredHistory reports whether nodeID has ever been enrolled with PQ credentials
// (including revoked nodes) so legacy shared tokens cannot impersonate revoked PQ nodes.
func (s *HubSecurity) HasPQCredHistory(ctx context.Context, nodeID domainfleet.NodeID) (bool, error) {
	if hs, ok := s.store.(pqHistoryStore); ok {
		return hs.HasPQCredForNode(ctx, nodeID)
	}
	_, active, err := s.store.LookupActiveCredByNode(ctx, nodeID)
	return active, err
}

// RecordTLSKex updates the observed TLS 1.3 negotiated curve for nodeID.
func (s *HubSecurity) RecordTLSKex(ctx context.Context, nodeID domainfleet.NodeID, curve string) {
	_ = s.store.UpdateNodeTLSKex(ctx, nodeID, curve)
}

// RotateNode rotates an authenticated node's bearer secret and PQ public identity,
// returning a hub-signed composite envelope containing the HPKE-sealed credentials.
func (s *HubSecurity) RotateNode(ctx context.Context, cred domainfleet.NodeCredential, in RotateInput) (pqc.SignedEnvelope, error) {
	if err := in.NewPublic.Check(); err != nil {
		return pqc.SignedEnvelope{}, errs.Invalid("Invalid new PQ public identity", err.Error())
	}
	newToken, err := randomSecret("omk_node_")
	if err != nil {
		return pqc.SignedEnvelope{}, err
	}
	now := s.now().UTC()
	if err := s.store.RotateNodeCred(ctx, cred.NodeID, cred.TokenHash, pqc.SHA3Hex(newToken), in.NewPublic, now); err != nil {
		return pqc.SignedEnvelope{}, err
	}
	secretJSON, err := json.Marshal(EnrolledCredentials{
		NodeID:      cred.NodeID,
		NodeToken:   newToken,
		HubPublic:   s.hubID.Public(),
		CryptoSuite: pqc.SuiteCompositeV1,
		HPKESuite:   pqc.HPKESuiteV1,
	})
	if err != nil {
		return pqc.SignedEnvelope{}, err
	}
	info := []byte("ometsuke-hpke-v1:" + string(cred.NodeID) + ":rotate")
	sealed, err := pqc.SealHPKE(in.NewPublic.HPKE, info, secretJSON)
	if err != nil {
		return pqc.SignedEnvelope{}, fmt.Errorf("seal rotated credentials: %w", err)
	}
	resp := EnrollResponse{
		NodeID:            cred.NodeID,
		CryptoSuite:       pqc.SuiteCompositeV1,
		HPKESuite:         pqc.HPKESuiteV1,
		SealedCredentials: sealed,
	}
	raw, err := json.Marshal(resp)
	if err != nil {
		return pqc.SignedEnvelope{}, err
	}
	return pqc.SignEnvelope(s.hubID, string(cred.NodeID), "ometsuke-fleet-v1:hub:rotate-resp", raw, now)
}

// RevokeNode immediately invalidates a node's credentials, deletes the active node record,
// and tears down any live Reverse RPC tunnel.
func (s *HubSecurity) RevokeNode(ctx context.Context, nodeID domainfleet.NodeID) error {
	if err := domainfleet.ValidateNodeID(nodeID); err != nil {
		return err
	}
	// Persist revocation in SQLite first so a concurrent agent poll reconnect cannot
	// re-authenticate between tunnel close and DB commit.
	if err := s.store.RevokeAndDeleteNode(ctx, nodeID, s.now().UTC()); err != nil {
		return err
	}
	if s.broker != nil {
		s.broker.CloseNode(nodeID)
	}
	return nil
}

// SealRPCRequest encrypts req.Params end-to-end to the target node's HPKE public key
// and signs the request with the hub's composite Ed25519 + ML-DSA-65 identity.
func (s *HubSecurity) SealRPCRequest(ctx context.Context, req domainfleet.RPCRequest) (pqc.SignedEnvelope, error) {
	cred, ok, err := s.store.LookupActiveCredByNode(ctx, req.NodeID)
	if err != nil {
		return pqc.SignedEnvelope{}, err
	}
	if !ok {
		return pqc.SignedEnvelope{}, errs.Unavailable("Node credentials inactive", "Node is not enrolled with Post-Quantum keys.")
	}
	if len(req.Params) > 0 {
		info := []byte("ometsuke-hpke-v1:" + string(req.NodeID) + ":rpc-req:" + req.ID)
		sealed, err := pqc.SealHPKE(cred.Public.HPKE, info, req.Params)
		if err != nil {
			return pqc.SignedEnvelope{}, err
		}
		req.SealedBody = sealed
		req.Params = nil
	}
	raw, err := json.Marshal(req)
	if err != nil {
		return pqc.SignedEnvelope{}, err
	}
	return pqc.SignEnvelope(s.hubID, string(req.NodeID), "ometsuke-fleet-v1:hub:rpc-req", raw, s.now().UTC())
}

// OpenRPCReply decrypts an HPKE-sealed RPCReply payload sent by a node agent to the hub.
func (s *HubSecurity) OpenRPCReply(reply domainfleet.RPCReply) (domainfleet.RPCReply, error) {
	if reply.SealedBody == "" {
		return reply, nil
	}
	info := []byte("ometsuke-hpke-v1:" + string(reply.NodeID) + ":rpc-reply:" + reply.RequestID)
	plain, err := pqc.OpenHPKE(s.hubID, info, reply.SealedBody)
	if err != nil {
		return domainfleet.RPCReply{}, fmt.Errorf("decrypt rpc reply: %w", err)
	}
	reply.Payload = plain
	reply.SealedBody = ""
	return reply, nil
}
