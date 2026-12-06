package httpapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/audit"
	domainauth "github.com/egeominotti/ometsuke/internal/domain/auth"
	"github.com/egeominotti/ometsuke/internal/domain/firewallmap"
	domainfleet "github.com/egeominotti/ometsuke/internal/domain/fleet"
	"github.com/egeominotti/ometsuke/internal/domain/forensics"
	"github.com/egeominotti/ometsuke/internal/domain/hardening"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
	"github.com/egeominotti/ometsuke/internal/domain/memmap"
)

func (s *server) handleEvidenceBundle(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeEnterpriseErr(w, http.StatusMethodNotAllowed, "GET required")
		return
	}
	ctx := r.Context()
	nodeID, ok := s.requireScopedNode(w, r, "evidence bundles")
	if !ok {
		return
	}
	now := time.Now().UTC()
	host, _ := os.Hostname()
	var (
		entries []ledger.Entry
		names   map[ledger.ContainerID]string
		sweep   forensics.HostSweepReport
		memOv   memmap.HostOverview
		fwSnap  firewallmap.Snapshot
		post    hardening.Report
		err     error
	)
	if nodeID != "" {
		if s.fleetBroker == nil {
			writeEnterpriseErr(w, http.StatusServiceUnavailable, "remote fleet RPC broker unavailable")
			return
		}
		host = nodeID
		if s.viewer != nil {
			if page, perr := s.viewer.Entries(ctx, ledger.Query{Node: nodeID, Limit: ledger.MaxLimit}); perr == nil {
				entries = page.Entries
			}
		}
		rep, rerr := s.fleetBroker.Call(ctx, domainfleet.NodeID(nodeID), domainfleet.RPCForensicsSweep, nil)
		if rerr != nil {
			writeEnterpriseErr(w, http.StatusServiceUnavailable, rerr.Error())
			return
		}
		if rep.Status >= 400 {
			writeEnterpriseErr(w, rep.Status, rep.Error)
			return
		}
		_ = json.Unmarshal(rep.Payload, &sweep)
		if sweep.Hostname != "" {
			host = sweep.Hostname
		}
		var wg sync.WaitGroup
		wg.Go(func() {
			if mrep, merr := s.fleetBroker.Call(ctx, domainfleet.NodeID(nodeID), domainfleet.RPCMemoryProcesses, nil); merr == nil && mrep.Status < 400 {
				_ = json.Unmarshal(mrep.Payload, &memOv)
			}
		})
		wg.Go(func() {
			if frep, ferr := s.fleetBroker.Call(ctx, domainfleet.NodeID(nodeID), domainfleet.RPCFirewallLive, nil); ferr == nil && frep.Status < 400 {
				_ = json.Unmarshal(frep.Payload, &fwSnap)
			}
		})
		wg.Go(func() {
			if prep, perr := s.fleetBroker.Call(ctx, domainfleet.NodeID(nodeID), domainfleet.RPCHardeningPosture, nil); perr == nil && prep.Status < 400 {
				_ = json.Unmarshal(prep.Payload, &post)
			}
		})
		wg.Wait()
	} else {
		entries, names, err = s.memoryLedgerContext(ctx)
		if err != nil {
			writeEnterpriseErr(w, http.StatusInternalServerError, err.Error())
			return
		}
		sweep = s.captureSweepReport(ctx, now, entries)
		memOv = s.captureMemOverview(now, host, entries, names)
		fwSnap = s.captureFirewallSnap(now, host, entries, names)
		if s.posture != nil {
			post = s.posture()
		}
	}
	q := forensics.IOCQuery{IncludeBuiltin: true}
	if s.enterprise != nil {
		if wl, err := s.enterprise.ListWatchlist(ctx); err == nil {
			q = forensics.MergeWatchlistIntoQuery(q, wl)
		}
	}
	ioc := forensics.RunIOCScan(now, host, q, entries, memOv, fwSnap, sweep, nil)
	chain := audit.ChainReport{Valid: true, HeadHash: audit.GenesisHash}
	caller, hasAuth := domainauth.FromContext(ctx)
	if s.enterprise != nil && (!hasAuth || !caller.ClusterScoped()) {
		if c, err := s.enterprise.VerifyAuditChain(ctx); err == nil {
			chain = c
		}
	}
	var caseData any
	if rawCID := r.URL.Query().Get("case_id"); rawCID != "" && s.desk != nil {
		if !s.requireGlobalScope(w, r, "tenant cluster scope forbids attaching global cases to evidence bundles") {
			return
		}
		if cid, err := strconv.Atoi(rawCID); err == nil && cid > 0 {
			if c, cerr := s.desk.Case(ctx, cid); cerr == nil {
				caseData = c
			}
		}
	}
	var procRep *memmap.ProcessReport
	if rawPID := r.URL.Query().Get("pid"); rawPID != "" {
		if pid64, err := strconv.ParseUint(rawPID, 10, 32); err == nil && pid64 > 0 {
			pid := uint32(pid64)
			if nodeID != "" && s.fleetBroker != nil {
				params, _ := json.Marshal(map[string]uint32{"pid": pid})
				if prep, perr := s.fleetBroker.Call(ctx, domainfleet.NodeID(nodeID), domainfleet.RPCMemoryProcess, params); perr == nil && prep.Status < 400 {
					var rep memmap.ProcessReport
					if json.Unmarshal(prep.Payload, &rep) == nil && rep.PID > 0 {
						procRep = &rep
					}
				}
			} else if nodeID == "" && s.memoryProc != nil {
				if raw, ok := s.memoryProc(pid); ok {
					rep := memmap.AnalyzeProcess(now, host, true, raw, "", entries)
					procRep = &rep
				}
			}
			if procRep == nil {
				if synth, ok := memmap.SynthesizeProcessReport(now, host, pid, entries, names); ok {
					procRep = &synth
				}
			}
		}
	}

	out, err := forensics.BuildEvidenceBundle(forensics.BundleInput{
		GeneratedAt:   now,
		Hostname:      host,
		CaseData:      caseData,
		Entries:       entries,
		MemoryProcess: procRep,
		Sweep:         sweep,
		IOC:           ioc,
		Hardening:     post,
		AuditChain:    chain,
		SigningSeed:   s.signingSeed,
	})
	if err != nil {
		writeEnterpriseErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	filename := fmt.Sprintf("ometsuke-evidence-%s-%s.tar.gz", safeFilenamePart(host), now.Format("20060102T150405Z"))
	w.Header().Set("Content-Type", "application/gzip")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
	w.Header().Set("X-Ometsuke-Bundle-SHA256", out.BundleSHA256)
	w.Header().Set("X-Ometsuke-Bundle-Signed", strconv.FormatBool(out.Signed))
	if out.PublicKeyHex != "" {
		w.Header().Set("X-Ometsuke-Signing-PubKey", out.PublicKeyHex)
	}
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(out.Archive)
}

func safeFilenamePart(raw string) string {
	var b strings.Builder
	b.Grow(min(len(raw), 64))
	for _, r := range raw {
		if b.Len() >= 64 {
			break
		}
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' || r == '.' {
			b.WriteRune(r)
		} else {
			b.WriteByte('-')
		}
	}
	out := strings.Trim(b.String(), ".-")
	for strings.Contains(out, "..") {
		out = strings.ReplaceAll(out, "..", "-")
	}
	if out == "" {
		return "host"
	}
	return out
}
