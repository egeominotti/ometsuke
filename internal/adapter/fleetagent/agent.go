// Package fleetagent runs on a Linux host or Kubernetes node and forwards
// local Tetragon events, heartbeats and policy reconciliations to an Ometsuke hub.
package fleetagent

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	domainfleet "github.com/egeominotti/ometsuke/internal/domain/fleet"
	"github.com/egeominotti/ometsuke/internal/domain/forensics"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

// Config configures a remote node agent.
type Config struct {
	HubURL            string
	Token             string
	NodeID            domainfleet.NodeID
	Hostname          string
	Cluster           string
	Labels            map[string]string
	HubCAPath         string
	InsecureAllowHTTP bool
	HTTPClient        *http.Client
	Log               *slog.Logger
}

// Client talks to the Ometsuke hub over HTTPS.
type Client struct {
	cfg    Config
	client *http.Client
	log    *slog.Logger
}

// New creates a fleet node agent Client.
func New(cfg Config) (*Client, error) {
	if err := domainfleet.ValidateNodeID(cfg.NodeID); err != nil {
		return nil, err
	}
	hubURL, err := CheckHubURL(cfg.HubURL, cfg.InsecureAllowHTTP)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(cfg.Token) == "" {
		return nil, errors.New("fleet agent requires a node bearer token")
	}
	cfg.HubURL = hubURL
	httpClient := cfg.HTTPClient
	if httpClient == nil {
		httpClient, err = BuildPQHTTPClient(cfg.HubCAPath, 15*time.Second)
		if err != nil {
			return nil, err
		}
	}
	log := cfg.Log
	if log == nil {
		log = slog.Default()
	}
	return &Client{cfg: cfg, client: httpClient, log: log}, nil
}

// SendHeartbeat reports node health and capabilities to the hub.
func (c *Client) SendHeartbeat(ctx context.Context, tetragonVer, kernelVer string, caps []string, loss uint64) error {
	hb := domainfleet.Heartbeat{
		NodeID:          c.cfg.NodeID,
		Hostname:        c.cfg.Hostname,
		Cluster:         c.cfg.Cluster,
		Labels:          c.cfg.Labels,
		TetragonVersion: tetragonVer,
		KernelVersion:   kernelVer,
		Capabilities:    caps,
		LossCount:       loss,
		SentAt:          time.Now().UTC(),
	}
	return c.postJSON(ctx, "/api/v1/fleet/heartbeat", hb)
}

// ForwardEntries sends a batch of ledger entries to the hub.
func (c *Client) ForwardEntries(ctx context.Context, entries []ledger.Entry) error {
	if len(entries) == 0 {
		return nil
	}
	return c.postJSON(ctx, "/api/v1/fleet/ingest", domainfleet.IngestBatch{
		NodeID:  c.cfg.NodeID,
		Entries: entries,
	})
}

// SendForensics pushes this node's latest read-only DFIR & hardening posture summary to the hub.
func (c *Client) SendForensics(ctx context.Context, sweep forensics.HostSweepReport, hardeningScore int) error {
	return c.postJSON(ctx, "/api/v1/fleet/forensics", map[string]any{
		"node_id":         string(c.cfg.NodeID),
		"hostname":        c.cfg.Hostname,
		"updated_at":      time.Now().UTC(),
		"dfir_risk_score": sweep.RiskScore,
		"kernel_taint":    sweep.Taint.RawMask,
		"dfir_findings":   sweep.TotalFindings,
		"hardening_score": hardeningScore,
		"chain_sha256":    sweep.ChainHashSHA256,
		"sweep":           sweep,
	})
}

// FetchDesiredPolicies retrieves policies assigned to this node or the whole cluster.
func (c *Client) FetchDesiredPolicies(ctx context.Context) ([]domainfleet.DesiredPolicy, error) {
	endpoint := c.cfg.HubURL + "/api/v1/fleet/policies?node_id=" + url.QueryEscape(string(c.cfg.NodeID))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.cfg.Token)
	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("hub policies returned %d", resp.StatusCode)
	}
	var out struct {
		Policies []domainfleet.DesiredPolicy `json:"policies"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(&out); err != nil {
		return nil, err
	}
	return out.Policies, nil
}

func (c *Client) postJSON(ctx context.Context, path string, payload any) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.cfg.HubURL+path, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.cfg.Token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("hub %s returned %d", path, resp.StatusCode)
	}
	return nil
}
