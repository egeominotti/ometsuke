package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	domainauth "github.com/egeominotti/ometsuke/internal/domain/auth"
	domainfleet "github.com/egeominotti/ometsuke/internal/domain/fleet"
	"github.com/egeominotti/ometsuke/internal/domain/forensics"
)

func (s *server) handleForensicsDiff(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeEnterpriseErr(w, http.StatusMethodNotAllowed, "GET required")
		return
	}
	ctx := r.Context()
	nodeID, ok := s.requireScopedNode(w, r, "forensics diff")
	if !ok {
		return
	}
	caller, hasAuth := domainauth.FromContext(ctx)
	scoped := hasAuth && caller.ClusterScoped()

	fromID := parsePositiveInt64(r.URL.Query().Get("from"))
	toID := parsePositiveInt64(r.URL.Query().Get("to"))
	if scoped && (fromID > 0 || toID > 0) {
		if !s.verifyNodeSnapshotOwnership(w, ctx, nodeID, fromID, toID) {
			return
		}
	}

	now := time.Now().UTC()
	var curr forensics.HostSweepReport
	if toID > 0 && s.enterprise != nil {
		loaded, found, lerr := s.enterprise.LoadDFIRSnapshot(ctx, toID)
		if lerr != nil {
			writeEnterpriseErr(w, http.StatusInternalServerError, lerr.Error())
			return
		}
		if !found {
			writeEnterpriseErr(w, http.StatusNotFound, "target DFIR snapshot not found")
			return
		}
		curr = loaded
	} else if nodeID != "" {
		if s.fleetBroker == nil {
			writeEnterpriseErr(w, http.StatusServiceUnavailable, "remote fleet RPC broker unavailable")
			return
		}
		rep, err := s.fleetBroker.Call(ctx, domainfleet.NodeID(nodeID), domainfleet.RPCForensicsSweep, nil)
		if err != nil {
			writeEnterpriseErr(w, http.StatusServiceUnavailable, err.Error())
			return
		}
		if rep.Status >= 400 {
			writeEnterpriseErr(w, rep.Status, rep.Error)
			return
		}
		if err := json.Unmarshal(rep.Payload, &curr); err != nil {
			writeEnterpriseErr(w, http.StatusBadGateway, "invalid remote dfir sweep payload")
			return
		}
	} else {
		entries, _, err := s.memoryLedgerContext(ctx)
		if err != nil {
			writeEnterpriseErr(w, http.StatusInternalServerError, err.Error())
			return
		}
		curr = s.captureSweepReport(ctx, now, entries)
	}

	var prev *forensics.HostSweepReport
	if s.enterprise != nil {
		if fromID > 0 {
			if loaded, ok, lerr := s.enterprise.LoadDFIRSnapshot(ctx, fromID); lerr == nil && ok {
				prev = &loaded
			}
		} else if ns, ok := s.enterprise.(NodeSnapshotStore); ok {
			prev, _ = ns.LatestDFIRSnapshotForNode(ctx, nodeID)
		} else if !scoped {
			prev, _ = s.enterprise.LatestDFIRSnapshot(ctx)
		}
	}
	writeEnterpriseJSON(w, http.StatusOK, forensics.DiffSweeps(prev, curr))
}

type snapshotOwnerLookup interface {
	DFIRSnapshotNode(ctx context.Context, id int64) (string, bool, error)
}

func (s *server) verifyNodeSnapshotOwnership(w http.ResponseWriter, ctx context.Context, nodeID string, fromID, toID int64) bool {
	if s.enterprise == nil {
		writeEnterpriseErr(w, http.StatusForbidden, "tenant cluster scope cannot verify snapshot ownership")
		return false
	}
	if lookup, ok := s.enterprise.(snapshotOwnerLookup); ok {
		for _, sid := range []int64{fromID, toID} {
			if sid <= 0 {
				continue
			}
			owner, found, err := lookup.DFIRSnapshotNode(ctx, sid)
			if err != nil {
				writeEnterpriseErr(w, http.StatusInternalServerError, err.Error())
				return false
			}
			if !found || owner != nodeID {
				writeEnterpriseErr(w, http.StatusForbidden, "tenant cluster scope forbids accessing snapshot not owned by node "+nodeID)
				return false
			}
		}
		return true
	}
	ns, ok := s.enterprise.(NodeSnapshotStore)
	if !ok {
		writeEnterpriseErr(w, http.StatusForbidden, "tenant cluster scope cannot verify snapshot ownership")
		return false
	}
	list, err := ns.ListDFIRSnapshotsForNode(ctx, nodeID, 200)
	if err != nil {
		writeEnterpriseErr(w, http.StatusInternalServerError, err.Error())
		return false
	}
	owned := make(map[int64]bool, len(list))
	for _, m := range list {
		owned[m.ID] = true
	}
	if (fromID > 0 && !owned[fromID]) || (toID > 0 && !owned[toID]) {
		writeEnterpriseErr(w, http.StatusForbidden, "tenant cluster scope forbids accessing snapshot not owned by node "+nodeID)
		return false
	}
	return true
}

func parsePositiveInt64(raw string) int64 {
	if raw == "" {
		return 0
	}
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		return 0
	}
	return id
}
