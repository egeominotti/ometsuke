// Package forensics implements read-only Linux host DFIR sweeping:
// kernel taint decoding, hidden PID cross-view detection, persistence artifact hunting,
// SUID/SGID privilege-escalation scanning and SHA-256 chain-of-custody sealing.
package forensics

import "time"

// TaintFlag describes one decoded bit of /proc/sys/kernel/tainted.
type TaintFlag struct {
	Bit         int
	Letter      string
	Name        string
	Description string
	Severity    string
}

// KernelTaintReport summarizes Linux kernel taint state.
type KernelTaintReport struct {
	RawMask uint64
	Tainted bool
	Flags   []TaintFlag
}

// PersistenceArtifact describes one discovered startup, cron, systemd, preload or SSH hook.
type PersistenceArtifact struct {
	Category   string `json:"category"` // cron, systemd, ld-preload, ssh-keys, shell-init
	Path       string `json:"path"`
	Detail     string `json:"detail"`
	Suspicious bool   `json:"suspicious"`
	Reason     string `json:"reason"`
	MITRE      string `json:"mitre"`
	Severity   string `json:"severity"`
}

// SUIDBinary describes one discovered setuid/setgid binary on disk.
type SUIDBinary struct {
	Path       string `json:"path"`
	Mode       string `json:"mode"`
	SizeBytes  int64  `json:"size_bytes"`
	Suspicious bool   `json:"suspicious"`
	Reason     string `json:"reason"`
	MITRE      string `json:"mitre"`
	Severity   string `json:"severity"`
}

// HiddenPIDCheck summarizes cross-view detection comparing /proc readdir with observed PIDs.
type HiddenPIDCheck struct {
	ProcDirCount     int
	CrossViewChecked int
	HiddenPIDs       []uint32
	Suspicious       bool
	Detail           string
}

// RawHostSweep holds raw Linux artifacts gathered by hostinfo before domain classification.
type RawHostSweep struct {
	Hostname          string
	KernelRelease     string
	Live              bool
	TaintMask         uint64
	ProcDirPIDs       map[uint32]bool
	DirectProbePIDs   []uint32 // PIDs whose /proc/<pid>/stat exists despite missing from readdir
	CrossViewChecked  int
	LoadedModules     int
	SuspiciousModules []string
	Persistence       []PersistenceArtifact
	SUIDBinaries      []SUIDBinary
}

// HostSweepReport is the complete DFIR host forensics dossier.
type HostSweepReport struct {
	CapturedAt          time.Time
	Hostname            string
	KernelRelease       string
	Live                bool
	RiskScore           int
	OverallSeverity     string
	ChainHashSHA256     string
	ActivePoliciesCount int
	LoadedModulesCount  int
	SuspiciousModules   []string
	TotalFindings       int
	CriticalFindings    int
	HighFindings        int
	Taint               KernelTaintReport
	HiddenPIDs          HiddenPIDCheck
	Persistence         []PersistenceArtifact
	SUIDBinaries        []SUIDBinary
}
