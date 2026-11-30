// Package cri provides a read-only probe and sealed action bridge for containerd / CRI-O
// Unix sockets on Kubernetes and Linux hosts where docker.sock is absent.
package cri

import (
	"context"
	"fmt"
	"net"
	"os"
	"os/exec"
	"strings"
	"time"
)

// DefaultSockets lists standard Linux CRI runtime Unix socket paths in priority order.
var DefaultSockets = []string{
	"/run/containerd/containerd.sock",
	"/run/crio/crio.sock",
	"/var/run/containerd/containerd.sock",
}

// Runtime describes a discovered or configured CRI socket (containerd or CRI-O).
type Runtime struct {
	Socket string
	Kind   string // containerd | crio | custom
	runCmd func(ctx context.Context, name string, args ...string) ([]byte, error)
}

// Detect probes configuredSocket (or DefaultSockets when empty) for an accessible Unix domain socket.
func Detect(configuredSocket string) *Runtime {
	candidates := DefaultSockets
	if configuredSocket != "" {
		if configuredSocket == "off" {
			return nil
		}
		candidates = []string{strings.TrimPrefix(configuredSocket, "unix://")}
	}
	for _, sock := range candidates {
		fi, err := os.Stat(sock)
		if err != nil || fi.Mode()&os.ModeSocket == 0 {
			continue
		}
		conn, err := net.DialTimeout("unix", sock, 250*time.Millisecond)
		if err != nil {
			continue
		}
		_ = conn.Close()
		return New(sock)
	}
	return nil
}

// New constructs a Runtime bound to sock.
func New(sock string) *Runtime {
	sock = strings.TrimPrefix(sock, "unix://")
	kind := "custom"
	switch {
	case strings.Contains(sock, "containerd"):
		kind = "containerd"
	case strings.Contains(sock, "crio"):
		kind = "crio"
	}
	return &Runtime{
		Socket: sock,
		Kind:   kind,
		runCmd: func(ctx context.Context, name string, args ...string) ([]byte, error) {
			return exec.CommandContext(ctx, name, args...).CombinedOutput()
		},
	}
}

// PauseContainer freezes/stops one CRI container strictly under an already-verified human seal.
func (r *Runtime) PauseContainer(ctx context.Context, containerID string) error {
	if r == nil || r.Socket == "" {
		return fmt.Errorf("CRI runtime socket not configured")
	}
	if !validContainerID(containerID) {
		return fmt.Errorf("invalid CRI container id %q", containerID)
	}
	endpoint := "unix://" + r.Socket
	// Prefer ctr task pause on containerd (non-destructive freeze); fall back to crictl stop.
	if r.Kind == "containerd" {
		if ctr, err := exec.LookPath("ctr"); err == nil {
			out, err := r.runCmd(ctx, ctr, "--address", r.Socket, "-n", "k8s.io", "tasks", "pause", containerID)
			if err == nil {
				return nil
			}
			_ = out
		}
	}
	crictl, err := exec.LookPath("crictl")
	if err != nil {
		return fmt.Errorf("CRI socket %s detected (%s) but neither ctr nor crictl is installed", r.Socket, r.Kind)
	}
	out, err := r.runCmd(ctx, crictl, "--runtime-endpoint", endpoint, "stop", "--timeout", "1", containerID)
	if err != nil {
		return fmt.Errorf("crictl stop %s: %w (%s)", containerID, err, strings.TrimSpace(string(out)))
	}
	return nil
}

func validContainerID(id string) bool {
	if len(id) < 6 || len(id) > 128 || id[0] == '-' {
		return false
	}
	for _, r := range id {
		if !((r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_') {
			return false
		}
	}
	return true
}
