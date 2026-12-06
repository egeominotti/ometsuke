package sshdeploy

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
)

func writeEphemeralKey(privateKey string) (string, error) {
	if strings.TrimSpace(privateKey) == "" {
		return "", nil
	}
	f, err := os.CreateTemp("", "ometsuke-ssh-*")
	if err != nil {
		return "", fmt.Errorf("create temp key: %w", err)
	}
	if err := f.Chmod(0o600); err != nil {
		_ = f.Close()
		_ = os.Remove(f.Name())
		return "", err
	}
	keyData := strings.TrimRight(privateKey, "\r\n") + "\n"
	if _, err := f.WriteString(keyData); err != nil {
		_ = f.Close()
		_ = os.Remove(f.Name())
		return "", err
	}
	if err := f.Close(); err != nil {
		_ = os.Remove(f.Name())
		return "", err
	}
	return f.Name(), nil
}

func wipeAndRemove(path string) {
	if f, err := os.OpenFile(path, os.O_WRONLY, 0); err == nil {
		if info, err := f.Stat(); err == nil && info.Size() > 0 && info.Size() < 1<<20 {
			zeros := make([]byte, info.Size())
			_, _ = f.WriteAt(zeros, 0)
			_ = f.Sync()
		}
		_ = f.Close()
	}
	_ = os.Remove(path)
}

func redactEnrollTokens(s string) string {
	for {
		idx := strings.Index(s, "omk_enr_")
		if idx < 0 {
			return s
		}
		end := idx + len("omk_enr_")
		for end < len(s) {
			c := s[end]
			if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_' || c == '-' {
				end++
				continue
			}
			break
		}
		s = s[:idx] + "omk_enr_[REDACTED]" + s[end:]
	}
}

// tailBuffer bounds captured command stdout/stderr in memory to limit bytes.
type tailBuffer struct {
	mu    sync.Mutex
	limit int
	buf   []byte
}

func (b *tailBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	n := len(p)
	if len(p) >= b.limit {
		b.buf = append(b.buf[:0], p[len(p)-b.limit:]...)
		return n, nil
	}
	if over := len(b.buf) + len(p) - b.limit; over > 0 {
		copy(b.buf, b.buf[over:])
		b.buf = b.buf[:len(b.buf)-over]
	}
	b.buf = append(b.buf, p...)
	return n, nil
}

func defaultOpenSSHExec(ctx context.Context, t Target, opts ExecOpts) (string, error) {
	args := []string{
		"-F", "/dev/null",
		"-o", "BatchMode=yes",
		"-o", "IdentitiesOnly=yes",
		"-o", "IdentityAgent=none",
		"-o", "StrictHostKeyChecking=accept-new",
		"-o", "UserKnownHostsFile=/dev/null",
		"-o", "ConnectTimeout=15",
		"-p", strconv.Itoa(t.Port),
	}
	if opts.KeyPath != "" {
		args = append(args, "-i", opts.KeyPath)
	}
	if opts.JumpHost != "" {
		args = append(args, "-J", opts.JumpHost)
	}
	extra, hubCA := sanitizeExtraArgs(opts.ExtraArgs)
	curlCA := ""
	if hubCA != "" {
		curlCA = " --cacert " + hubCA
	}
	shCmd := "sudo sh -s -- " + extra
	if t.User == "root" {
		shCmd = "sh -s -- " + extra
	}
	remoteCmd := fmt.Sprintf("curl -fsS%s '%s' | %s", curlCA, opts.InstallURL, shCmd)
	args = append(args, "--", t.User+"@"+t.Host, remoteCmd)
	cmd := exec.CommandContext(ctx, "ssh", args...)
	buf := &tailBuffer{limit: maxOutputBytes}
	cmd.Stdout = buf
	cmd.Stderr = buf
	err := cmd.Run()
	return string(buf.buf), err
}
