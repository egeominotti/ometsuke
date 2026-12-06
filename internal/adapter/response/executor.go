// Package response executes explicitly sealed operator actions (E-7)
// against local processes or containers over the Docker Unix socket.
package response

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"syscall"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/action"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

// CRIPauser is an optional containerd/CRI-O container freeze fallback used when Docker is absent.
type CRIPauser interface {
	PauseContainer(ctx context.Context, containerID string) error
}

// Executor carries out verified, human-sealed response actions.
type Executor struct {
	dockerClient *http.Client
	criRuntime   CRIPauser
	killFn       func(pid int, sig syscall.Signal) error
	selfPID      int
	now          func() time.Time
}

// SetCRIRuntime configures an optional containerd/CRI-O fallback for container actions when Docker is absent.
func (e *Executor) SetCRIRuntime(rt CRIPauser) {
	e.criRuntime = rt
}

// New creates an Executor talking to dockerSocket (unix:///path/to/docker.sock or empty to disable container actions).
func New(dockerSocket string) *Executor {
	var client *http.Client
	if sock := strings.TrimPrefix(dockerSocket, "unix://"); dockerSocket != "" && dockerSocket != "off" && sock != "" {
		client = &http.Client{
			Timeout: 10 * time.Second,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
			Transport: &http.Transport{
				DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
					return (&net.Dialer{Timeout: 5 * time.Second}).DialContext(ctx, "unix", sock)
				},
			},
		}
	}
	return &Executor{
		dockerClient: client,
		killFn:       syscall.Kill,
		selfPID:      os.Getpid(),
		now:          time.Now,
	}
}

// Execute validates req's human seal and performs the requested action.
func (e *Executor) Execute(ctx context.Context, req action.Request) (action.Outcome, error) {
	if err := req.Check(); err != nil {
		return action.Outcome{}, err
	}
	now := e.now().UTC()
	switch req.Kind {
	case action.KindKillProcess:
		if req.PID <= 1 || req.PID > math.MaxInt32 {
			return action.Outcome{}, errs.Invalid("Invalid PID", "PID must be between 2 and 2147483647.")
		}
		if int(req.PID) == e.selfPID {
			return action.Outcome{}, errs.Invalid("Invalid PID", "Ometsuke refuses to signal its own process.")
		}
		if err := e.killFn(int(req.PID), syscall.SIGKILL); err != nil {
			mapped := mapSignalErr(req.PID, err)
			return action.Outcome{ExecutedAt: now, Kind: req.Kind, Target: fmt.Sprintf("pid:%d", req.PID), Detail: mapped.Error()}, mapped
		}
		return action.Outcome{
			ExecutedAt: now,
			Kind:       req.Kind,
			Target:     fmt.Sprintf("pid:%d", req.PID),
			Success:    true,
			Detail:     fmt.Sprintf("sent SIGKILL to pid %d under seal by %s", req.PID, req.Seal.By.Name),
		}, nil
	case action.KindFreezeProcess:
		if req.PID <= 1 || req.PID > math.MaxInt32 {
			return action.Outcome{}, errs.Invalid("Invalid PID", "PID must be between 2 and 2147483647.")
		}
		if int(req.PID) == e.selfPID {
			return action.Outcome{}, errs.Invalid("Invalid PID", "Ometsuke refuses to signal its own process.")
		}
		if err := e.killFn(int(req.PID), syscall.SIGSTOP); err != nil {
			mapped := mapSignalErr(req.PID, err)
			return action.Outcome{ExecutedAt: now, Kind: req.Kind, Target: fmt.Sprintf("pid:%d", req.PID), Detail: mapped.Error()}, mapped
		}
		return action.Outcome{
			ExecutedAt: now,
			Kind:       req.Kind,
			Target:     fmt.Sprintf("pid:%d", req.PID),
			Success:    true,
			Detail:     fmt.Sprintf("sent forensic SIGSTOP freeze to pid %d under seal by %s", req.PID, req.Seal.By.Name),
		}, nil
	case action.KindPauseContainer:
		if err := e.pauseContainer(ctx, string(req.ContainerID)); err != nil {
			return action.Outcome{ExecutedAt: now, Kind: req.Kind, Target: string(req.ContainerID), Detail: err.Error()}, err
		}
		return action.Outcome{
			ExecutedAt: now,
			Kind:       req.Kind,
			Target:     string(req.ContainerID),
			Success:    true,
			Detail:     fmt.Sprintf("paused container %s under seal by %s", req.ContainerID, req.Seal.By.Name),
		}, nil
	case action.KindIsolateContainer:
		n, err := e.isolateContainer(ctx, string(req.ContainerID))
		if err != nil {
			return action.Outcome{ExecutedAt: now, Kind: req.Kind, Target: string(req.ContainerID), Detail: err.Error()}, err
		}
		return action.Outcome{
			ExecutedAt: now,
			Kind:       req.Kind,
			Target:     string(req.ContainerID),
			Success:    true,
			Detail:     fmt.Sprintf("disconnected container %s from %d network(s) under seal by %s", req.ContainerID, n, req.Seal.By.Name),
		}, nil
	default:
		return action.Outcome{}, errs.Invalid("Unknown action", "Unsupported action kind.")
	}
}

func (e *Executor) pauseContainer(ctx context.Context, id string) error {
	if e.dockerClient == nil {
		if e.criRuntime != nil {
			return e.criRuntime.PauseContainer(ctx, id)
		}
		return errs.NotConfigured("Container runtime not configured", "Configure -docker or -cri to pause containers.")
	}
	fullID, err := e.verifyDockerContainerID(ctx, id)
	if err != nil {
		if errors.Is(err, errs.ErrUnavailable) && e.criRuntime != nil {
			return e.criRuntime.PauseContainer(ctx, id)
		}
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "http://docker/containers/"+fullID+"/pause", nil)
	if err != nil {
		return err
	}
	resp, err := e.dockerClient.Do(req)
	if err != nil {
		if (errors.Is(err, os.ErrNotExist) || errors.Is(err, os.ErrPermission) || errors.Is(err, syscall.ECONNREFUSED)) && e.criRuntime != nil {
			return e.criRuntime.PauseContainer(ctx, id)
		}
		return errs.Unavailable("Docker runtime unreachable", fmt.Sprintf("Could not reach Docker socket: %v", err))
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusOK {
		return mapDockerErr("pause container", id, resp.StatusCode, readDockerErrMsg(resp.Body))
	}
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
	return nil
}

func (e *Executor) verifyDockerContainerID(ctx context.Context, id string) (string, error) {
	inspectReq, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://docker/containers/"+id+"/json", nil)
	if err != nil {
		return "", err
	}
	resp, err := e.dockerClient.Do(inspectReq)
	if err != nil {
		return "", errs.Unavailable("Docker runtime unreachable", fmt.Sprintf("Could not reach Docker socket: %v", err))
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", mapDockerErr("inspect container", id, resp.StatusCode, readDockerErrMsg(resp.Body))
	}
	var info struct {
		ID string `json:"Id"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 2<<20)).Decode(&info); err != nil {
		return "", errs.Unavailable("Docker response unreadable", err.Error())
	}
	if info.ID == "" || !strings.HasPrefix(strings.ToLower(info.ID), strings.ToLower(id)) {
		return "", errs.Conflict("Container ID mismatch", fmt.Sprintf("Docker resolved %s to unrelated container ID %q.", id, info.ID))
	}
	return info.ID, nil
}

func (e *Executor) isolateContainer(ctx context.Context, id string) (int, error) {
	if e.dockerClient == nil {
		return 0, errs.NotConfigured("Docker not configured", "Configure -docker to isolate containers.")
	}
	inspectReq, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://docker/containers/"+id+"/json", nil)
	if err != nil {
		return 0, err
	}
	inspectResp, err := e.dockerClient.Do(inspectReq)
	if err != nil {
		return 0, errs.Unavailable("Docker runtime unreachable", fmt.Sprintf("Could not reach Docker socket: %v", err))
	}
	defer inspectResp.Body.Close()
	if inspectResp.StatusCode != http.StatusOK {
		return 0, mapDockerErr("inspect container", id, inspectResp.StatusCode, readDockerErrMsg(inspectResp.Body))
	}
	var info struct {
		ID              string `json:"Id"`
		NetworkSettings struct {
			Networks map[string]any `json:"Networks"`
		} `json:"NetworkSettings"`
	}
	if err := json.NewDecoder(io.LimitReader(inspectResp.Body, 2<<20)).Decode(&info); err != nil {
		return 0, errs.Unavailable("Docker response unreadable", err.Error())
	}
	if info.ID == "" || !strings.HasPrefix(strings.ToLower(info.ID), strings.ToLower(id)) {
		return 0, errs.Conflict("Container ID mismatch", fmt.Sprintf("Docker resolved %s to unrelated container ID %q; refusing ambiguous name-prefix match.", id, info.ID))
	}
	if len(info.NetworkSettings.Networks) == 0 {
		return 0, errs.Conflict("Container has no attached networks", fmt.Sprintf("Container %s is already disconnected from Docker networks or uses host/none networking.", id))
	}
	disconnected := 0
	var errsList []error
	for netName := range info.NetworkSettings.Networks {
		payload, _ := json.Marshal(map[string]any{"Container": info.ID, "Force": true})
		discReq, err := http.NewRequestWithContext(ctx, http.MethodPost, "http://docker/networks/"+url.PathEscape(netName)+"/disconnect", bytes.NewReader(payload))
		if err != nil {
			errsList = append(errsList, err)
			continue
		}
		discReq.Header.Set("Content-Type", "application/json")
		discResp, err := e.dockerClient.Do(discReq)
		if err != nil {
			errsList = append(errsList, errs.Unavailable("Docker disconnect failed", err.Error()))
			continue
		}
		if discResp.StatusCode < 200 || discResp.StatusCode >= 300 {
			msg := readDockerErrMsg(discResp.Body)
			_ = discResp.Body.Close()
			errsList = append(errsList, mapDockerErr("disconnect network "+netName, id, discResp.StatusCode, msg))
			continue
		}
		_, _ = io.Copy(io.Discard, io.LimitReader(discResp.Body, 4096))
		_ = discResp.Body.Close()
		disconnected++
	}
	return disconnected, errors.Join(errsList...)
}

func mapSignalErr(pid uint32, err error) error {
	switch {
	case errors.Is(err, syscall.ESRCH):
		return errs.NotFound("Process not found", fmt.Sprintf("PID %d no longer exists on this host.", pid))
	case errors.Is(err, syscall.EPERM):
		return errs.Unavailable("Insufficient privileges", fmt.Sprintf("Cannot signal PID %d (EPERM): grant CAP_KILL to ometsuke.", pid))
	default:
		return errs.Unavailable("Signal failed", fmt.Sprintf("Failed to signal PID %d: %v", pid, err))
	}
}

func readDockerErrMsg(r io.Reader) string {
	b, _ := io.ReadAll(io.LimitReader(r, 4096))
	var doc struct {
		Message string `json:"message"`
	}
	if json.Unmarshal(b, &doc) == nil && strings.TrimSpace(doc.Message) != "" {
		return strings.TrimSpace(doc.Message)
	}
	return strings.TrimSpace(string(b))
}

func mapDockerErr(op, id string, status int, msg string) error {
	detail := fmt.Sprintf("Docker %s %s returned HTTP %d", op, id, status)
	if msg != "" {
		detail += ": " + msg
	}
	switch status {
	case http.StatusNotFound:
		return errs.NotFound("Container not found", detail)
	case http.StatusConflict:
		return errs.Conflict("Container state conflict", detail)
	case http.StatusBadRequest:
		return errs.Invalid("Invalid container action", detail)
	default:
		return errs.Unavailable("Docker action failed", detail)
	}
}
