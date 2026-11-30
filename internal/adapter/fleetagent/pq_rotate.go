package fleetagent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/pqc"
)

// Rotate generates a fresh hybrid Post-Quantum identity, exchanges it with the hub
// over an envelope signed by the previous identity, verifies the hub's composite
// signature under the pinned hub public key, decrypts the HPKE-sealed new token,
// and updates credentials.json (0600) atomically without restarting the agent.
func (c *PQClient) Rotate(ctx context.Context) error {
	c.rotateMu.Lock()
	defer c.rotateMu.Unlock()

	nextID, err := pqc.GenerateIdentity()
	if err != nil {
		return err
	}
	c.mu.RLock()
	pinnedHubPub := c.hubPub
	c.mu.RUnlock()

	body, status, err := c.postSigned(ctx, "/api/v1/fleet/rotate", "ometsuke-fleet-v1:agent:rotate", map[string]any{"new_public": nextID.Public()})
	if err != nil {
		return err
	}
	if status != http.StatusOK {
		return fmt.Errorf("pq rotate returned %d", status)
	}
	var env pqc.SignedEnvelope
	if err := json.Unmarshal(body, &env); err != nil {
		return fmt.Errorf("decode signed rotate response: %w", err)
	}
	if env.NodeID != string(c.nodeID) {
		return errors.New("hub rotate response targeted a different node")
	}
	if err := pqc.VerifyEnvelope(pinnedHubPub, "ometsuke-fleet-v1:hub:rotate-resp", env, time.Now().UTC(), c.nonces); err != nil {
		return fmt.Errorf("hub PQ rotate signature verification failed: %w", err)
	}
	var resp struct {
		SealedCredentials string `json:"sealed_credentials"`
	}
	if err := json.Unmarshal(env.Payload, &resp); err != nil {
		return err
	}
	plain, err := pqc.OpenHPKE(nextID, []byte("ometsuke-hpke-v1:"+string(c.nodeID)+":rotate"), resp.SealedCredentials)
	if err != nil {
		return fmt.Errorf("open rotated credentials: %w", err)
	}
	var opened struct {
		NodeToken string             `json:"node_token"`
		HubPublic pqc.PublicIdentity `json:"hub_public"`
	}
	if err := json.Unmarshal(plain, &opened); err != nil || opened.NodeToken == "" {
		return errors.New("invalid rotated credentials")
	}
	seeds, err := nextID.Seeds()
	if err != nil {
		return err
	}
	nextHubPub := pinnedHubPub
	if opened.HubPublic.Check() == nil {
		nextHubPub = opened.HubPublic
	}
	if c.credPath != "" {
		existing, _, lerr := LoadCredentials(c.credPath)
		if lerr != nil {
			return fmt.Errorf("reload credentials after rotate: %w", lerr)
		}
		existing.NodeToken = opened.NodeToken
		existing.AgentSeeds = seeds
		existing.HubPublic = nextHubPub
		if serr := SaveCredentials(c.credPath, existing); serr != nil {
			return fmt.Errorf("persist rotated credentials: %w", serr)
		}
	}
	c.mu.Lock()
	c.token = opened.NodeToken
	c.id = nextID
	c.hubPub = nextHubPub
	c.mu.Unlock()
	return nil
}
