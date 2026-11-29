// Package sshdeploy executes ephemeral, zero-persistence remote SSH onboarding jobs
// for Linux nodes using system OpenSSH with strict anti-injection validation.
package sshdeploy

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	maxWorkers     = 8
	maxHostsPerJob = 500
	perHostTimeout = 2 * time.Minute
	maxOutputBytes = 8192
)

// Target is one validated SSH host destination.
type Target struct {
	User string `json:"user"`
	Host string `json:"host"`
	Port int    `json:"port"`
}

// ExecOpts configures one SSH invocation (KeyPath points to a temporary 0600 file).
type ExecOpts struct {
	KeyPath    string
	JumpHost   string
	InstallURL string
	ExtraArgs  string
}

// ExecFunc executes the remote installer on target and returns truncated output.
type ExecFunc func(ctx context.Context, target Target, opts ExecOpts) (string, error)

// JobRequest describes an ephemeral operator-sealed SSH rollout.
type JobRequest struct {
	Targets    []string `json:"targets"`
	JumpHost   string   `json:"jump_host,omitempty"`
	PrivateKey string   `json:"private_key,omitempty"` // never persisted or logged
	InstallURL string   `json:"install_url"`
	ExtraArgs  string   `json:"extra_args,omitempty"`
	SealedBy   string   `json:"sealed_by"`
	Reason     string   `json:"reason"`
}

// HostState tracks per-host rollout progress.
type HostState struct {
	Target  string    `json:"target"`
	Status  string    `json:"status"` // pending, running, enrolled, failed
	Output  string    `json:"output,omitempty"`
	Error   string    `json:"error,omitempty"`
	Updated time.Time `json:"updated"`
}

// Job represents an in-memory ephemeral SSH rollout job.
type Job struct {
	ID        string      `json:"id"`
	CreatedAt time.Time   `json:"created_at"`
	SealedBy  string      `json:"sealed_by"`
	Reason    string      `json:"reason"`
	Done      bool        `json:"done"`
	Hosts     []HostState `json:"hosts"`
}

// Runner coordinates bounded concurrent ephemeral SSH installation jobs.
type Runner struct {
	execFn ExecFunc
	mu     sync.RWMutex
	jobs   map[string]*Job
}

// NewRunner creates a Runner; nil execFn uses the hardened OpenSSH executor.
func NewRunner(execFn ExecFunc) *Runner {
	if execFn == nil {
		execFn = defaultOpenSSHExec
	}
	return &Runner{execFn: execFn, jobs: make(map[string]*Job, 16)}
}

// Start validates all targets, writes any ephemeral private key to a 0600 temp file
// wiped immediately when the job finishes, and runs installations in bounded parallel batches.
func (r *Runner) Start(ctx context.Context, req JobRequest) (Job, error) {
	if len(req.Targets) == 0 || len(req.Targets) > maxHostsPerJob {
		return Job{}, fmt.Errorf("targets must contain 1..%d hosts", maxHostsPerJob)
	}
	u, uerr := url.Parse(strings.TrimSpace(req.InstallURL))
	if uerr != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" || strings.ContainsAny(req.InstallURL, " \t\r\n'\"`$;|") {
		return Job{}, errors.New("invalid install URL")
	}
	if err := ValidateJumpHost(req.JumpHost); err != nil {
		return Job{}, err
	}
	targets := make([]Target, 0, len(req.Targets))
	hosts := make([]HostState, 0, len(req.Targets))
	now := time.Now().UTC()
	for _, raw := range req.Targets {
		t, err := ValidateTarget(raw)
		if err != nil {
			return Job{}, err
		}
		targets = append(targets, t)
		hosts = append(hosts, HostState{Target: fmt.Sprintf("%s@%s:%d", t.User, t.Host, t.Port), Status: "pending", Updated: now})
	}

	var keyPath string
	if strings.TrimSpace(req.PrivateKey) != "" {
		f, err := os.CreateTemp("", "ometsuke-ssh-*")
		if err != nil {
			return Job{}, fmt.Errorf("create temp key: %w", err)
		}
		if err := f.Chmod(0o600); err != nil {
			_ = f.Close()
			_ = os.Remove(f.Name())
			return Job{}, err
		}
		keyData := strings.TrimRight(req.PrivateKey, "\r\n") + "\n"
		if _, err := f.WriteString(keyData); err != nil {
			_ = f.Close()
			_ = os.Remove(f.Name())
			return Job{}, err
		}
		if err := f.Close(); err != nil {
			_ = os.Remove(f.Name())
			return Job{}, err
		}
		keyPath = f.Name()
	}

	var idRaw [8]byte
	_, _ = rand.Read(idRaw[:])
	job := &Job{
		ID:        "ssh-" + hex.EncodeToString(idRaw[:]),
		CreatedAt: now,
		SealedBy:  req.SealedBy,
		Reason:    req.Reason,
		Hosts:     hosts,
	}
	r.mu.Lock()
	if len(r.jobs) > 64 {
		for k, j := range r.jobs {
			if j.Done && time.Since(j.CreatedAt) > time.Hour {
				delete(r.jobs, k)
			}
		}
	}
	r.jobs[job.ID] = job
	r.mu.Unlock()

	go r.runJob(ctx, job, targets, ExecOpts{
		KeyPath:    keyPath,
		JumpHost:   strings.TrimSpace(req.JumpHost),
		InstallURL: strings.TrimSpace(req.InstallURL),
		ExtraArgs:  strings.TrimSpace(req.ExtraArgs),
	})
	return r.snapshot(job), nil
}

// Get returns a copy of the current job state.
func (r *Runner) Get(id string) (Job, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	j, ok := r.jobs[id]
	if !ok {
		return Job{}, false
	}
	return r.snapshotLocked(j), true
}

func (r *Runner) runJob(ctx context.Context, job *Job, targets []Target, opts ExecOpts) {
	defer func() {
		if opts.KeyPath != "" {
			wipeAndRemove(opts.KeyPath)
		}
		r.mu.Lock()
		job.Done = true
		r.mu.Unlock()
	}()
	sem := make(chan struct{}, maxWorkers)
	var wg sync.WaitGroup
	for i, target := range targets {
		wg.Add(1)
		sem <- struct{}{}
		go func(idx int, t Target) {
			defer wg.Done()
			defer func() { <-sem }()
			r.updateHost(job, idx, "running", "", "")
			hctx, cancel := context.WithTimeout(ctx, perHostTimeout)
			out, err := r.execFn(hctx, t, opts)
			cancel()
			if len(out) > maxOutputBytes {
				out = out[len(out)-maxOutputBytes:]
			}
			if err != nil {
				r.updateHost(job, idx, "failed", out, err.Error())
				return
			}
			r.updateHost(job, idx, "enrolled", out, "")
		}(i, target)
	}
	wg.Wait()
}

func (r *Runner) updateHost(job *Job, idx int, status, output, errMsg string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	job.Hosts[idx].Status = status
	job.Hosts[idx].Output = output
	job.Hosts[idx].Error = errMsg
	job.Hosts[idx].Updated = time.Now().UTC()
}

func (r *Runner) snapshot(job *Job) Job {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.snapshotLocked(job)
}

func (r *Runner) snapshotLocked(job *Job) Job {
	cp := *job
	cp.Hosts = append([]HostState(nil), job.Hosts...)
	return cp
}

func wipeAndRemove(path string) {
	if info, err := os.Stat(path); err == nil && info.Size() > 0 && info.Size() < 1<<20 {
		zeros := make([]byte, info.Size())
		_ = os.WriteFile(path, zeros, 0o600)
	}
	_ = os.Remove(path)
}

func defaultOpenSSHExec(ctx context.Context, t Target, opts ExecOpts) (string, error) {
	args := []string{
		"-o", "BatchMode=yes",
		"-o", "StrictHostKeyChecking=accept-new",
		"-o", "ConnectTimeout=15",
		"-p", strconv.Itoa(t.Port),
	}
	if opts.KeyPath != "" {
		args = append(args, "-i", opts.KeyPath, "-o", "IdentitiesOnly=yes")
	}
	if opts.JumpHost != "" {
		args = append(args, "-J", opts.JumpHost)
	}
	remoteCmd := fmt.Sprintf("curl -fsSL '%s' | sudo sh -s -- %s", opts.InstallURL, sanitizeExtraArgs(opts.ExtraArgs))
	args = append(args, "--", t.User+"@"+t.Host, remoteCmd)
	cmd := exec.CommandContext(ctx, "ssh", args...)
	var buf bytes.Buffer
	cmd.Stdout = &buf
	cmd.Stderr = &buf
	err := cmd.Run()
	return buf.String(), err
}
