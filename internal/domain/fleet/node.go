// Package fleet defines multi-host nodes, heartbeats, and hub-to-node policy synchronization.
package fleet

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

// NodeID uniquely identifies a managed Linux host or Kubernetes node.
type NodeID string

var validNodeID = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._-]{0,127}$`)

// Status describes a node's reporting health as observed by the hub.
type Status string

const (
	StatusOnline   Status = "online"
	StatusDegraded Status = "degraded"
	StatusOffline  Status = "offline"
)

// StaleAfter is the heartbeat age past which a node is considered offline.
const StaleAfter = 90 * time.Second

// Node describes a Linux host or Kubernetes node reporting to the Ometsuke hub.
type Node struct {
	ID                 NodeID            `json:"id"`
	Hostname           string            `json:"hostname"`
	Cluster            string            `json:"cluster,omitempty"`
	Labels             map[string]string `json:"labels,omitempty"`
	TetragonVersion    string            `json:"tetragon_version,omitempty"`
	KernelVersion      string            `json:"kernel_version,omitempty"`
	Capabilities       []string          `json:"capabilities,omitempty"`
	LossCount          uint64            `json:"loss_count"`
	LastSeen           time.Time         `json:"last_seen"`
	Status             Status            `json:"status"`
	TunnelLive         bool              `json:"tunnel_live"`
	CryptoSuite        string            `json:"crypto_suite,omitempty"`
	TLSKex             string            `json:"tls_kex,omitempty"`
	AgentVersion       string            `json:"agent_version,omitempty"`
	AllowRemoteActions bool              `json:"allow_remote_actions"`
	DFIRRiskScore      int               `json:"dfir_risk_score"`
	HardeningScore     int               `json:"hardening_score"`
}

// ValidateNodeID checks that id is a safe, bounded node identifier.
func ValidateNodeID(id NodeID) error {
	if !validNodeID.MatchString(string(id)) {
		return errs.Invalid("Invalid node ID", "Node IDs must be 1 to 128 ASCII letters, digits, dots, underscores or hyphens.")
	}
	return nil
}

// ComputeStatus derives a node's health status at now.
func ComputeStatus(lastSeen, now time.Time, lossCount uint64) Status {
	if lastSeen.IsZero() || now.Sub(lastSeen) > StaleAfter {
		return StatusOffline
	}
	if lossCount > 0 {
		return StatusDegraded
	}
	return StatusOnline
}

// Heartbeat is sent periodically by a node agent to the hub.
type Heartbeat struct {
	NodeID          NodeID            `json:"node_id"`
	Hostname        string            `json:"hostname"`
	Cluster         string            `json:"cluster,omitempty"`
	Labels          map[string]string `json:"labels,omitempty"`
	TetragonVersion string            `json:"tetragon_version,omitempty"`
	KernelVersion   string            `json:"kernel_version,omitempty"`
	Capabilities    []string          `json:"capabilities,omitempty"`
	LossCount       uint64            `json:"loss_count"`
	SentAt          time.Time         `json:"sent_at"`
}

// Check validates a Heartbeat before persisting it.
func (h Heartbeat) Check() error {
	if err := ValidateNodeID(h.NodeID); err != nil {
		return err
	}
	if strings.TrimSpace(h.Hostname) == "" || len(h.Hostname) > 255 {
		return errs.Invalid("Invalid hostname", "Heartbeat requires a hostname up to 255 characters.")
	}
	return nil
}

// DesiredPolicy is a hub-managed policy assignment pushed to one node, a cluster, or all nodes.
type DesiredPolicy struct {
	Name     string    `json:"name"`
	NodeID   NodeID    `json:"node_id,omitempty"`  // empty means cluster-wide or all nodes
	Cluster  string    `json:"cluster,omitempty"`  // when non-empty and NodeID is empty, targets all nodes in cluster
	YAML     string    `json:"yaml"`
	Mode     string    `json:"mode"` // "monitor" or "enforce"
	Revision int64     `json:"revision"`
	SealedBy string    `json:"sealed_by"`
	Reason   string    `json:"reason"`
	Updated  time.Time `json:"updated"`
}

// Check validates a DesiredPolicy before saving.
func (p DesiredPolicy) Check() error {
	if strings.TrimSpace(p.Name) == "" || len(p.Name) > 128 {
		return errs.Invalid("Invalid policy name", "Policy name must be 1 to 128 characters.")
	}
	if p.NodeID != "" {
		if err := ValidateNodeID(p.NodeID); err != nil {
			return err
		}
	}
	if strings.TrimSpace(p.YAML) == "" {
		return errs.Invalid("Empty policy YAML", "A desired fleet policy must include YAML text.")
	}
	if p.Mode != "monitor" && p.Mode != "enforce" {
		return errs.Invalid("Invalid policy mode", fmt.Sprintf("Mode %q must be monitor or enforce.", p.Mode))
	}
	if strings.TrimSpace(p.SealedBy) == "" || strings.TrimSpace(p.Reason) == "" {
		return fmt.Errorf("%w: fleet policy assignment requires an operator seal and reason", errs.ErrSealRequired)
	}
	return nil
}

// IngestBatch carries ledger entries and optional container metadata forwarded from a node agent.
type IngestBatch struct {
	NodeID     NodeID          `json:"node_id"`
	Entries    []ledger.Entry  `json:"entries"`
	Containers []ContainerMeta `json:"containers,omitempty"`
}
