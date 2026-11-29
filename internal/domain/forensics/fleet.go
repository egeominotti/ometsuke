package forensics

import "time"

// FleetNodeForensics summarizes one fleet node's latest read-only DFIR & hardening posture.
type FleetNodeForensics struct {
	NodeID         string          `json:"node_id"`
	Hostname       string          `json:"hostname"`
	UpdatedAt      time.Time       `json:"updated_at"`
	DFIRRiskScore  int             `json:"dfir_risk_score"`
	KernelTaint    uint64          `json:"kernel_taint"`
	DFIRFindings   int             `json:"dfir_findings"`
	HardeningScore int             `json:"hardening_score"`
	ChainSHA256    string          `json:"chain_sha256"`
	Sweep          HostSweepReport `json:"sweep"`
}
