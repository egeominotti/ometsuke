// Package sshdeploy executes ephemeral, zero-persistence remote SSH onboarding jobs
// for Linux nodes using system OpenSSH with strict anti-injection validation.
package sshdeploy

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"sync"
	"time"
)

const (
	maxWorkers      = 8
	maxHostsPerJob  = 500
	maxActiveJobs   = 8
	maxRetainedJobs = 64
	perHostTimeout  = 2 * time.Minute
	maxOutputBytes  = 8192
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
	execFn  ExecFunc
	baseCtx context.Context
	cancel  context.CancelFunc
	wg      sync.WaitGroup
	mu      sync.RWMutex
	closed  bool
	jobs    map[string]*Job
}

// NewRunner creates a Runner; nil execFn uses the hardened OpenSSH executor.
func NewRunner(execFn ExecFunc) *Runner {
	if execFn == nil {
		execFn = defaultOpenSSHExec
	}
	baseCtx, cancel := context.WithCancel(context.Background())
	return &Runner{execFn: execFn, baseCtx: baseCtx, cancel: cancel, jobs: make(map[string]*Job, 16)}
}

// Close cancels all running SSH jobs and waits for every ephemeral key file to be wiped.
func (r *Runner) Close() {
	r.mu.Lock()
	r.closed = true
	r.mu.Unlock()
	r.cancel()
	r.wg.Wait()
}

// Start validates all targets, writes any ephemeral private key to a 0600 temp file
// wiped immediately when the job finishes, and runs installations in bounded parallel batches.
func (r *Runner) Start(ctx context.Context, req JobRequest) (Job, error) {
	if len(req.Targets) == 0 || len(req.Targets) > maxHostsPerJob {
		return Job{}, fmt.Errorf("targets must contain 1..%d hosts", maxHostsPerJob)
	}
	const badInstallURL = " \t\r\n'\"`$;|#<>()\\"
	installURL := strings.TrimSpace(req.InstallURL)
	u, uerr := url.Parse(installURL)
	if uerr != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" || u.Path != "/api/v1/fleet/install.sh" || strings.ContainsAny(installURL, badInstallURL) {
		return Job{}, errors.New("invalid install URL: must point to /api/v1/fleet/install.sh")
	}
	jumpHost := strings.TrimSpace(req.JumpHost)
	if jumpHost != "" {
		jt, err := ValidateTarget(jumpHost)
		if err != nil {
			return Job{}, err
		}
		jumpHost = jt.FormatAddr()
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
		hosts = append(hosts, HostState{Target: t.FormatAddr(), Status: "pending", Updated: now})
	}

	r.mu.Lock()
	if r.closed {
		r.mu.Unlock()
		return Job{}, errors.New("ssh deploy runner is shutting down")
	}
	active := 0
	for _, j := range r.jobs {
		if !j.Done {
			active++
		}
	}
	if active >= maxActiveJobs {
		r.mu.Unlock()
		return Job{}, fmt.Errorf("too many active ssh deploy jobs (%d max)", maxActiveJobs)
	}
	r.evictOldestCompletedLocked()
	var idRaw [8]byte
	_, _ = rand.Read(idRaw[:])
	job := &Job{
		ID: "ssh-" + hex.EncodeToString(idRaw[:]), CreatedAt: now,
		SealedBy: req.SealedBy, Reason: req.Reason, Hosts: hosts,
	}
	keyPath, err := writeEphemeralKey(req.PrivateKey)
	if err != nil {
		r.mu.Unlock()
		return Job{}, err
	}
	r.jobs[job.ID] = job
	r.wg.Add(1)
	r.mu.Unlock()

	jobCtx, jobCancel := context.WithCancel(r.baseCtx)
	if ctx != nil {
		stopLink := context.AfterFunc(ctx, jobCancel)
		go func() {
			defer stopLink()
			defer jobCancel()
			defer r.wg.Done()
			r.runJob(jobCtx, job, targets, ExecOpts{
				KeyPath: keyPath, JumpHost: jumpHost,
				InstallURL: installURL, ExtraArgs: strings.TrimSpace(req.ExtraArgs),
			})
		}()
	} else {
		go func() {
			defer jobCancel()
			defer r.wg.Done()
			r.runJob(jobCtx, job, targets, ExecOpts{
				KeyPath: keyPath, JumpHost: jumpHost,
				InstallURL: installURL, ExtraArgs: strings.TrimSpace(req.ExtraArgs),
			})
		}()
	}
	return r.snapshot(job), nil
}

func (r *Runner) evictOldestCompletedLocked() {
	for len(r.jobs) >= maxRetainedJobs {
		var oldestID string
		var oldestAt time.Time
		for id, j := range r.jobs {
			if j.Done && (oldestID == "" || j.CreatedAt.Before(oldestAt)) {
				oldestID, oldestAt = id, j.CreatedAt
			}
		}
		if oldestID == "" {
			break
		}
		delete(r.jobs, oldestID)
	}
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
		select {
		case <-ctx.Done():
			r.updateHost(job, i, "failed", "", "cancelled")
			continue
		case sem <- struct{}{}:
		}
		wg.Add(1)
		go func(idx int, t Target) {
			defer wg.Done()
			defer func() { <-sem }()
			r.updateHost(job, idx, "running", "", "")
			hctx, cancel := context.WithTimeout(ctx, perHostTimeout)
			out, err := r.execFn(hctx, t, opts)
			cancel()
			out = redactEnrollTokens(out)
			if len(out) > maxOutputBytes {
				out = out[len(out)-maxOutputBytes:]
			}
			if err != nil {
				r.updateHost(job, idx, "failed", out, redactEnrollTokens(err.Error()))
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
