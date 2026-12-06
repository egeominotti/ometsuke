package httpapi

import (
	"context"
	"os"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/shared/apitypes"
	"github.com/egeominotti/ometsuke/internal/domain/forensics"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

// ForensicsSweeper runs a read-only Linux host DFIR sweep.
type ForensicsSweeper func(observedPIDs []uint32) forensics.RawHostSweep

func (s *server) GetForensicsSweep(ctx context.Context, _ apitypes.GetForensicsSweepRequestObject) (apitypes.GetForensicsSweepResponseObject, error) {
	if err := s.requireGlobalCtx(ctx, "tenant cluster scope requires specifying an allowed ?node=<id> for forensics sweep"); err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	page, err := s.viewer.Entries(ctx, ledger.Query{Limit: 300})
	if err != nil {
		return nil, err
	}
	localHost, _ := os.Hostname()
	observedPIDs := make([]uint32, 0, len(page.Entries))
	for _, e := range page.Entries {
		if e.Process.PID > 0 && (e.Node == "" || e.Node == localHost) {
			observedPIDs = append(observedPIDs, e.Process.PID)
		}
	}
	activePolicies := 0
	if s.policies != nil {
		if view, perr := s.policies.View(ctx); perr == nil {
			activePolicies = len(view.Rows)
		}
	}

	var raw forensics.RawHostSweep
	if s.forensicsSweep != nil {
		raw = s.forensicsSweep(observedPIDs)
	}
	rep := forensics.BuildSweepReport(now, raw, activePolicies)
	return forensicsSweepToAPI(rep), nil
}

func forensicsSweepToAPI(rep forensics.HostSweepReport) apitypes.GetForensicsSweep200JSONResponse {
	taintFlags := make([]apitypes.ForensicsTaintFlag, 0, len(rep.Taint.Flags))
	for _, f := range rep.Taint.Flags {
		taintFlags = append(taintFlags, apitypes.ForensicsTaintFlag{
			Bit:         f.Bit,
			Letter:      f.Letter,
			Name:        f.Name,
			Description: f.Description,
			Severity:    f.Severity,
		})
	}
	hiddenPIDs := make([]int64, 0, len(rep.HiddenPIDs.HiddenPIDs))
	for _, pid := range rep.HiddenPIDs.HiddenPIDs {
		hiddenPIDs = append(hiddenPIDs, int64(pid))
	}
	persistence := make([]apitypes.ForensicsPersistenceItem, 0, len(rep.Persistence))
	for _, p := range rep.Persistence {
		persistence = append(persistence, apitypes.ForensicsPersistenceItem{
			Category:   p.Category,
			Path:       p.Path,
			Detail:     p.Detail,
			Suspicious: p.Suspicious,
			Reason:     p.Reason,
			Mitre:      p.MITRE,
			Severity:   p.Severity,
		})
	}
	suids := make([]apitypes.ForensicsSUIDItem, 0, len(rep.SUIDBinaries))
	for _, b := range rep.SUIDBinaries {
		suids = append(suids, apitypes.ForensicsSUIDItem{
			Path:       b.Path,
			Mode:       b.Mode,
			SizeBytes:  b.SizeBytes,
			Suspicious: b.Suspicious,
			Reason:     b.Reason,
			Mitre:      b.MITRE,
			Severity:   b.Severity,
		})
	}
	suspMods := rep.SuspiciousModules
	if suspMods == nil {
		suspMods = []string{}
	}
	return apitypes.GetForensicsSweep200JSONResponse{
		CapturedAt:          rep.CapturedAt,
		Hostname:            rep.Hostname,
		KernelRelease:       rep.KernelRelease,
		Live:                rep.Live,
		RiskScore:           rep.RiskScore,
		OverallSeverity:     rep.OverallSeverity,
		ChainHashSha256:     rep.ChainHashSHA256,
		ActivePoliciesCount: rep.ActivePoliciesCount,
		LoadedModulesCount:  rep.LoadedModulesCount,
		SuspiciousModules:   suspMods,
		TotalFindings:       rep.TotalFindings,
		CriticalFindings:    rep.CriticalFindings,
		HighFindings:        rep.HighFindings,
		Taint: apitypes.ForensicsTaintReport{
			RawMask: int64(rep.Taint.RawMask),
			Tainted: rep.Taint.Tainted,
			Flags:   taintFlags,
		},
		HiddenPids: apitypes.ForensicsHiddenPIDs{
			ProcDirCount:     rep.HiddenPIDs.ProcDirCount,
			CrossViewChecked: rep.HiddenPIDs.CrossViewChecked,
			HiddenPids:       hiddenPIDs,
			Suspicious:       rep.HiddenPIDs.Suspicious,
			Detail:           rep.HiddenPIDs.Detail,
		},
		Persistence:  persistence,
		SuidBinaries: suids,
	}
}
