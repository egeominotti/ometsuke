package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"math"
	"net/http"
	"strconv"
	"strings"

	"github.com/egeominotti/ometsuke/internal/domain/action"
	"github.com/egeominotti/ometsuke/internal/domain/audit"
	domainauth "github.com/egeominotti/ometsuke/internal/domain/auth"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	domainfleet "github.com/egeominotti/ometsuke/internal/domain/fleet"
)

func (s *server) handleStartSSHDeploy(w http.ResponseWriter, r *http.Request) {
	if !s.requireGlobalScope(w, r, "SSH deploy requires global admin scope") {
		return
	}
	if s.sshDeploy == nil {
		writeEnterpriseErr(w, http.StatusServiceUnavailable, "SSH deploy runner unavailable")
		return
	}
	if !s.sshAllowed(r) {
		writeEnterpriseErr(w, http.StatusForbidden, "SSH deploy is disabled on non-loopback hubs unless -allow-ssh-deploy is enabled")
		return
	}
	var body struct {
		Targets            []string `json:"targets"`
		JumpHost           string   `json:"jump_host"`
		PrivateKey         string   `json:"private_key"`
		InstallURL         string   `json:"install_url"`
		ExtraArgs          string   `json:"extra_args"`
		Reason             string   `json:"reason"`
		FourEyesApprovalID string   `json:"four_eyes_approval_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeEnterpriseErr(w, http.StatusBadRequest, "invalid json body")
		return
	}
	if strings.TrimSpace(body.Reason) == "" {
		writeEnterpriseErr(w, http.StatusBadRequest, "operator seal reason is required for SSH deployment")
		return
	}
	if err := s.enforceFourEyesGate(r.Context(), "ssh-deploy", "", []string{"ssh-deploy"}, optionalStrPtr(body.FourEyesApprovalID)); err != nil {
		writeFourEyesErr(w, err)
		return
	}
	op := domainauth.OperatorName(r.Context(), s.operator)
	job, err := s.sshDeploy.StartJob(context.WithoutCancel(r.Context()), body.Targets, body.JumpHost, body.PrivateKey, body.InstallURL, body.ExtraArgs, op, body.Reason)
	if err != nil {
		writeEnterpriseErr(w, http.StatusBadRequest, err.Error())
		return
	}
	s.recordFleetAudit(r.Context(), op, audit.ActFleetSSHDeploy, strconv.Itoa(len(body.Targets))+" host(s)", strings.Join(body.Targets, ","), body.Reason)
	writeEnterpriseJSON(w, http.StatusAccepted, job)
}

func (s *server) handleGetSSHDeploy(w http.ResponseWriter, r *http.Request) {
	if !s.requireGlobalScope(w, r, "SSH deploy requires global admin scope") {
		return
	}
	if s.sshDeploy == nil {
		writeEnterpriseErr(w, http.StatusServiceUnavailable, "SSH deploy runner unavailable")
		return
	}
	job, ok := s.sshDeploy.GetJob(r.URL.Query().Get("job_id"))
	if !ok {
		writeEnterpriseErr(w, http.StatusNotFound, "ssh deploy job not found")
		return
	}
	writeEnterpriseJSON(w, http.StatusOK, job)
}

func (s *server) handleRemoteNodeAction(w http.ResponseWriter, r *http.Request) {
	nodeID := domainfleet.NodeID(r.PathValue("id"))
	if err := domainfleet.ValidateNodeID(nodeID); err != nil {
		writeEnterpriseErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.checkNodeAccess(r.Context(), nodeID); err != nil {
		s.writeClusterScopeErr(w, err)
		return
	}
	if s.fleetBroker == nil {
		writeEnterpriseErr(w, http.StatusServiceUnavailable, "reverse rpc broker unavailable")
		return
	}
	var body domainfleet.RemoteActionRequest
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&body); err != nil {
		writeEnterpriseErr(w, http.StatusBadRequest, "invalid json body")
		return
	}
	if strings.TrimSpace(body.Reason) == "" {
		writeEnterpriseErr(w, http.StatusBadRequest, "operator seal reason is required")
		return
	}
	target, err := validateRemoteActionTarget(&body)
	if err != nil {
		writeEnterpriseErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.enforceFourEyesGate(r.Context(), "action-execute", string(nodeID), []string{body.Kind + ":" + target}, optionalStrPtr(body.FourEyesApprovalID)); err != nil {
		writeFourEyesErr(w, err)
		return
	}
	body.SealedBy = domainauth.OperatorName(r.Context(), s.operator)
	raw, _ := json.Marshal(body)
	rep, err := s.fleetBroker.Call(r.Context(), nodeID, domainfleet.RPCExecuteAction, raw)
	if err != nil {
		writeEnterpriseErr(w, http.StatusServiceUnavailable, err.Error())
		return
	}
	if rep.Status >= 400 {
		writeEnterpriseErr(w, rep.Status, rep.Error)
		return
	}
	s.recordFleetAudit(r.Context(), body.SealedBy, audit.ActFleetRemoteAction, string(nodeID), body.Kind, body.Reason)
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(rep.Payload)
}

func validateRemoteActionTarget(req *domainfleet.RemoteActionRequest) (string, error) {
	req.Kind = strings.TrimSpace(req.Kind)
	switch action.Kind(req.Kind) {
	case action.KindKillProcess, action.KindFreezeProcess:
		if req.PID <= 1 || req.PID > math.MaxInt32 {
			return "", errs.Invalid("Invalid PID", "PID must be between 2 and 2147483647.")
		}
		req.ContainerID = ""
		return strconv.FormatUint(uint64(req.PID), 10), nil
	case action.KindPauseContainer, action.KindIsolateContainer:
		cid := strings.TrimSpace(req.ContainerID)
		if !isHexContainerID(cid) {
			return "", errs.Invalid("Invalid container ID", "Container actions require a 12 to 64 hex-character container ID.")
		}
		req.PID = 0
		req.ContainerID = cid
		return cid, nil
	default:
		return "", errs.Invalid("Unknown action kind", "Action "+req.Kind+" is not supported.")
	}
}

func isHexContainerID(s string) bool {
	if len(s) < 12 || len(s) > 64 {
		return false
	}
	for i := range len(s) {
		c := s[i]
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
			return false
		}
	}
	return true
}

func optionalStrPtr(s string) *string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	return &s
}

func writeFourEyesErr(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, errs.ErrConflict):
		writeEnterpriseErr(w, http.StatusConflict, err.Error())
	case errors.Is(err, errs.ErrNotFound):
		writeEnterpriseErr(w, http.StatusNotFound, err.Error())
	case errors.Is(err, errs.ErrInvalid):
		writeEnterpriseErr(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, errs.ErrNotConfigured):
		writeEnterpriseErr(w, http.StatusServiceUnavailable, err.Error())
	case errors.Is(err, errs.ErrSealRequired):
		writeEnterpriseErr(w, http.StatusForbidden, err.Error())
	default:
		writeEnterpriseErr(w, http.StatusBadRequest, err.Error())
	}
}
