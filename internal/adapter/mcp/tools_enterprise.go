package mcp

import (
	"context"
	"os"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/mcp/protocol"
	"github.com/egeominotti/ometsuke/internal/domain/audit"
	domainfleet "github.com/egeominotti/ometsuke/internal/domain/fleet"
	"github.com/egeominotti/ometsuke/internal/domain/forensics"
)

func (t tools) enterpriseTools() {
	register(t, protocol.AuditVerify, "Verify the cryptographic SHA-256 hash chain of Ometsuke's append-only audit log.", schema[noArgs](), func(ctx context.Context, _ noArgs) (any, error) {
		if t.AuditVerify == nil {
			return audit.ChainReport{Valid: false, HeadHash: audit.GenesisHash, Reason: "Audit hash verifier unavailable."}, nil
		}
		return t.AuditVerify(ctx)
	})

	register(t, protocol.ForensicsDiff, "Compare the current host DFIR sweep against the latest stored baseline snapshot to identify persistence, SUID, module, or kernel taint drift.", schema[noArgs](), func(ctx context.Context, _ noArgs) (any, error) {
		entries, _, err := t.ledgerContext(ctx)
		if err != nil {
			return nil, err
		}
		pids := make([]uint32, 0, len(entries))
		for _, e := range entries {
			if e.Process.PID > 0 {
				pids = append(pids, e.Process.PID)
			}
		}
		var raw forensics.RawHostSweep
		if t.ForensicsSweep != nil {
			raw = t.ForensicsSweep(pids)
		}
		curr := forensics.BuildSweepReport(time.Now().UTC(), raw, 0)
		var prev *forensics.HostSweepReport
		if t.LatestSweep != nil {
			prev, _ = t.LatestSweep(ctx)
		}
		return forensics.DiffSweeps(prev, curr), nil
	})

	register(t, protocol.ForensicsFIM, "Run a read-only File Integrity Monitoring (FIM) SHA-256 check on critical host binaries and container overlayfs upperdirs (optional remote fleet node_id).", schema[optionalNodeArgs](), func(ctx context.Context, args optionalNodeArgs) (any, error) {
		if v, handled, err := t.callRemoteRPC(ctx, args.NodeID, domainfleet.RPCForensicsFIM, nil); handled {
			return v, err
		}
		if t.FIM == nil {
			host, _ := os.Hostname()
			return forensics.BuildFIMReport(time.Now().UTC(), host, false, nil, nil), nil
		}
		return t.FIM(nil), nil
	})
}
