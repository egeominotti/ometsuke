package forensics

import (
	"fmt"
	"slices"
	"strings"
	"time"
)

// SnapshotMeta summarizes one stored host DFIR snapshot in SQLite history.
type SnapshotMeta struct {
	ID            int64     `json:"id"`
	CapturedAt    time.Time `json:"captured_at"`
	Hostname      string    `json:"hostname"`
	RiskScore     int       `json:"risk_score"`
	KernelTaint   uint64    `json:"kernel_taint"`
	FindingsCount int       `json:"findings_count"`
	ChainSHA256   string    `json:"chain_sha256"`
}

// HardeningSnapshotMeta summarizes one stored host hardening posture snapshot.
type HardeningSnapshotMeta struct {
	ID           int64     `json:"id"`
	CapturedAt   time.Time `json:"captured_at"`
	Hostname     string    `json:"hostname"`
	ScorePercent int       `json:"score_percent"`
	Hardened     int       `json:"hardened"`
	Exposed      int       `json:"exposed"`
}

// SweepDiff describes forensic drift between an earlier baseline sweep and a newer sweep.
type SweepDiff struct {
	HasBaseline           bool                  `json:"has_baseline"`
	FromCapturedAt        *time.Time            `json:"from_captured_at,omitempty"`
	ToCapturedAt          time.Time             `json:"to_captured_at"`
	Hostname              string                `json:"hostname"`
	DriftDetected         bool                  `json:"drift_detected"`
	RiskDelta             int                   `json:"risk_delta"`
	TaintChanged          bool                  `json:"taint_changed"`
	PrevTaint             uint64                `json:"prev_taint"`
	CurrTaint             uint64                `json:"curr_taint"`
	ModulesCountDelta     int                   `json:"modules_count_delta"`
	AddedPersistence      []PersistenceArtifact `json:"added_persistence"`
	RemovedPersistence    []PersistenceArtifact `json:"removed_persistence"`
	AddedSUID             []SUIDBinary          `json:"added_suid"`
	RemovedSUID           []SUIDBinary          `json:"removed_suid"`
	AddedSuspiciousMods   []string              `json:"added_suspicious_modules"`
	RemovedSuspiciousMods []string              `json:"removed_suspicious_modules"`
	NewHiddenPIDs         []uint32              `json:"new_hidden_pids"`
	Summary               string                `json:"summary"`
}

// DiffSweeps computes exact host drift between a previous baseline sweep and a current sweep.
func DiffSweeps(prev *HostSweepReport, curr HostSweepReport) SweepDiff {
	out := SweepDiff{
		ToCapturedAt:          curr.CapturedAt,
		Hostname:              curr.Hostname,
		CurrTaint:             curr.Taint.RawMask,
		AddedPersistence:      []PersistenceArtifact{},
		RemovedPersistence:    []PersistenceArtifact{},
		AddedSUID:             []SUIDBinary{},
		RemovedSUID:           []SUIDBinary{},
		AddedSuspiciousMods:   []string{},
		RemovedSuspiciousMods: []string{},
		NewHiddenPIDs:         []uint32{},
	}
	if prev == nil {
		out.Summary = "Initial DFIR baseline recorded; subsequent sweeps will report persistence, SUID, kernel module and taint drift."
		return out
	}

	out.HasBaseline = true
	from := prev.CapturedAt
	out.FromCapturedAt = &from
	out.RiskDelta = curr.RiskScore - prev.RiskScore
	out.PrevTaint = prev.Taint.RawMask
	out.TaintChanged = curr.Taint.RawMask != prev.Taint.RawMask
	out.ModulesCountDelta = curr.LoadedModulesCount - prev.LoadedModulesCount

	persKey := func(p PersistenceArtifact) string { return p.Category + "\x00" + p.Path + "\x00" + p.Detail }
	prevPers := map[string]PersistenceArtifact{}
	for _, p := range prev.Persistence {
		prevPers[persKey(p)] = p
	}
	currPers := map[string]PersistenceArtifact{}
	for _, p := range curr.Persistence {
		k := persKey(p)
		currPers[k] = p
		if _, ok := prevPers[k]; !ok {
			out.AddedPersistence = append(out.AddedPersistence, p)
		}
	}
	for k, p := range prevPers {
		if _, ok := currPers[k]; !ok {
			out.RemovedPersistence = append(out.RemovedPersistence, p)
		}
	}

	suidKey := func(s SUIDBinary) string { return s.Path + "\x00" + s.Mode }
	prevSUID := map[string]SUIDBinary{}
	for _, s := range prev.SUIDBinaries {
		prevSUID[suidKey(s)] = s
	}
	currSUID := map[string]SUIDBinary{}
	for _, s := range curr.SUIDBinaries {
		k := suidKey(s)
		currSUID[k] = s
		if _, ok := prevSUID[k]; !ok {
			out.AddedSUID = append(out.AddedSUID, s)
		}
	}
	for k, s := range prevSUID {
		if _, ok := currSUID[k]; !ok {
			out.RemovedSUID = append(out.RemovedSUID, s)
		}
	}

	prevMods := map[string]struct{}{}
	for _, m := range prev.SuspiciousModules {
		prevMods[m] = struct{}{}
	}
	currMods := map[string]struct{}{}
	for _, m := range curr.SuspiciousModules {
		currMods[m] = struct{}{}
		if _, ok := prevMods[m]; !ok {
			out.AddedSuspiciousMods = append(out.AddedSuspiciousMods, m)
		}
	}
	for m := range prevMods {
		if _, ok := currMods[m]; !ok {
			out.RemovedSuspiciousMods = append(out.RemovedSuspiciousMods, m)
		}
	}
	slices.Sort(out.AddedSuspiciousMods)
	slices.Sort(out.RemovedSuspiciousMods)

	prevHidden := map[uint32]struct{}{}
	for _, pid := range prev.HiddenPIDs.HiddenPIDs {
		prevHidden[pid] = struct{}{}
	}
	for _, pid := range curr.HiddenPIDs.HiddenPIDs {
		if _, ok := prevHidden[pid]; !ok {
			out.NewHiddenPIDs = append(out.NewHiddenPIDs, pid)
		}
	}

	out.DriftDetected = out.TaintChanged ||
		out.ModulesCountDelta != 0 ||
		len(out.AddedPersistence) > 0 ||
		len(out.RemovedPersistence) > 0 ||
		len(out.AddedSUID) > 0 ||
		len(out.RemovedSUID) > 0 ||
		len(out.AddedSuspiciousMods) > 0 ||
		len(out.RemovedSuspiciousMods) > 0 ||
		len(out.NewHiddenPIDs) > 0

	if !out.DriftDetected {
		out.Summary = "No host forensic drift detected compared to the previous baseline snapshot."
		return out
	}

	var parts []string
	if out.TaintChanged {
		parts = append(parts, fmt.Sprintf("kernel taint %d->%d", out.PrevTaint, out.CurrTaint))
	}
	if len(out.AddedPersistence) > 0 {
		parts = append(parts, fmt.Sprintf("+%d persistence", len(out.AddedPersistence)))
	}
	if len(out.AddedSUID) > 0 {
		parts = append(parts, fmt.Sprintf("+%d SUID", len(out.AddedSUID)))
	}
	if len(out.AddedSuspiciousMods) > 0 {
		parts = append(parts, fmt.Sprintf("+%d suspicious module(s)", len(out.AddedSuspiciousMods)))
	}
	if out.ModulesCountDelta != 0 {
		parts = append(parts, fmt.Sprintf("loaded modules delta %+d", out.ModulesCountDelta))
	}
	if len(out.NewHiddenPIDs) > 0 {
		parts = append(parts, fmt.Sprintf("+%d hidden PID(s)", len(out.NewHiddenPIDs)))
	}
	if len(parts) == 0 {
		parts = append(parts, "artifacts removed since baseline")
	}
	out.Summary = "Host drift detected: " + strings.Join(parts, ", ") + "."
	return out
}
