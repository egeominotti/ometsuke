package forensics

import (
	"fmt"
	"strings"
	"time"
)

// BinaryIntegrityItem records the read-only SHA-256 and package/overlay status of a host or container binary.
type BinaryIntegrityItem struct {
	Path         string `json:"path"`
	SHA256       string `json:"sha256"`
	SizeBytes    int64  `json:"size_bytes"`
	OverlayUpper bool   `json:"overlay_upper"`
	PackageDrift bool   `json:"package_drift"`
	Suspicious   bool   `json:"suspicious"`
	Reason       string `json:"reason,omitempty"`
	MITRE        string `json:"mitre,omitempty"`
}

// FIMReport summarizes read-only critical binary integrity and container overlay upperdir drift checks.
type FIMReport struct {
	CheckedAt     time.Time             `json:"checked_at"`
	Hostname      string                `json:"hostname"`
	Live          bool                  `json:"live"`
	TotalChecked  int                   `json:"total_checked"`
	FlaggedCount  int                   `json:"flagged_count"`
	OverlayDrifts int                   `json:"overlay_drifts"`
	PackageDrifts int                   `json:"package_drifts"`
	Items         []BinaryIntegrityItem `json:"items"`
}

// BuildFIMReport classifies read-only binary hashes, package drift flags, and overlayfs upperdir executions.
func BuildFIMReport(now time.Time, host string, live bool, raw []BinaryIntegrityItem, baseline map[string]string) FIMReport {
	out := FIMReport{
		CheckedAt: now.UTC(),
		Hostname:  host,
		Live:      live,
		Items:     make([]BinaryIntegrityItem, 0, len(raw)),
	}
	for _, it := range raw {
		it.Suspicious = false
		it.Reason = ""
		if prev, ok := baseline[it.Path]; ok && prev != "" && it.SHA256 != "" && !strings.EqualFold(prev, it.SHA256) {
			it.Suspicious = true
			it.MITRE = "T1554"
			it.Reason = fmt.Sprintf("SHA-256 changed from baseline %s to %s", shortDigest(prev), shortDigest(it.SHA256))
		}
		if it.PackageDrift {
			it.Suspicious = true
			out.PackageDrifts++
			if it.MITRE == "" {
				it.MITRE = "T1036"
			}
			it.Reason = appendReason(it.Reason, "file differs from OS package manager digest (dpkg/rpm)")
		}
		if it.OverlayUpper {
			it.Suspicious = true
			out.OverlayDrifts++
			if it.MITRE == "" {
				it.MITRE = "T1105"
			}
			it.Reason = appendReason(it.Reason, "container binary resides in writable overlayfs upperdir rather than immutable image layer")
		}
		if it.Suspicious {
			out.FlaggedCount++
		}
		out.Items = append(out.Items, it)
	}
	out.TotalChecked = len(out.Items)
	return out
}

func shortDigest(h string) string {
	if len(h) <= 12 {
		return h
	}
	return h[:12]
}

func appendReason(existing, add string) string {
	if existing == "" {
		return add
	}
	return existing + "; " + add
}
