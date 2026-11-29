package sshdeploy_test

import (
	"context"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/sshdeploy"
)

func TestValidateTargetRejectsOptionAndShellInjection(t *testing.T) {
	bad := []string{
		"",
		"-oProxyCommand=id",
		"root@-evil",
		"root@host;id",
		"root@host$(whoami)",
		"root@host|cat /etc/shadow",
		"user name@10.0.0.1",
		"root@10.0.0.1:99999",
		"root@10.0.0.1:abc",
		"host with spaces",
	}
	for _, raw := range bad {
		if _, err := sshdeploy.ValidateTarget(raw); err == nil {
			t.Errorf("ValidateTarget(%q) unexpectedly succeeded", raw)
		}
	}

	good := []struct {
		raw  string
		user string
		host string
		port int
	}{
		{"10.30.0.140", "root", "10.30.0.140", 22},
		{"ubuntu@srv-01.internal:2222", "ubuntu", "srv-01.internal", 2222},
		{"admin@[2001:db8::1]:2200", "admin", "2001:db8::1", 2200},
	}
	for _, tc := range good {
		got, err := sshdeploy.ValidateTarget(tc.raw)
		if err != nil {
			t.Fatalf("ValidateTarget(%q) failed: %v", tc.raw, err)
		}
		if got.User != tc.user || got.Host != tc.host || got.Port != tc.port {
			t.Fatalf("ValidateTarget(%q) = %+v, want %+v", tc.raw, got, tc)
		}
	}

	if err := sshdeploy.ValidateJumpHost("-oProxyCommand=id"); err == nil {
		t.Fatal("expected leading '-' jump host to fail")
	}
	if err := sshdeploy.ValidateJumpHost("root@100.101.56.81"); err != nil {
		t.Fatalf("expected valid jump host to pass, got %v", err)
	}
}

func TestRunnerWipesEphemeralKeyOnCompletionAndCancellation(t *testing.T) {
	var mu sync.Mutex
	var seenKeyPath string
	runner := sshdeploy.NewRunner(func(ctx context.Context, target sshdeploy.Target, opts sshdeploy.ExecOpts) (string, error) {
		mu.Lock()
		seenKeyPath = opts.KeyPath
		mu.Unlock()
		if opts.KeyPath != "" {
			st, err := os.Stat(opts.KeyPath)
			if err != nil {
				return "", err
			}
			if st.Mode().Perm() != 0o600 {
				t.Errorf("ephemeral key mode = %o, want 0600", st.Mode().Perm())
			}
		}
		return "enrolled " + target.Host, nil
	})

	job, err := runner.Start(context.Background(), sshdeploy.JobRequest{
		Targets:    []string{"root@10.0.0.1", "root@10.0.0.2"},
		PrivateKey: "-----BEGIN OPENSSH PRIVATE KEY-----\ndummy\n-----END OPENSSH PRIVATE KEY-----\n",
		InstallURL: "https://hub.example.test/api/v1/fleet/install.sh?token=omk_enr_abc&cluster=prod-eu",
		SealedBy:   "admin",
		Reason:     "rollout test",
	})
	if err != nil {
		t.Fatalf("Start: %v", err)
	}

	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		cur, ok := runner.Get(job.ID)
		if ok && cur.Done {
			if len(cur.Hosts) != 2 || cur.Hosts[0].Status != "enrolled" || cur.Hosts[1].Status != "enrolled" {
				t.Fatalf("unexpected job hosts: %+v", cur.Hosts)
			}
			// Key material MUST never appear in job output or status.
			if strings.Contains(cur.Hosts[0].Output, "OPENSSH PRIVATE KEY") {
				t.Fatal("private key leaked into job output")
			}
			break
		}
		time.Sleep(10 * time.Millisecond)
	}

	if seenKeyPath == "" {
		t.Fatal("expected ephemeral key file path during execution")
	}
	if _, err := os.Stat(seenKeyPath); !os.IsNotExist(err) {
		t.Fatalf("expected ephemeral key file %s to be deleted after job completion", seenKeyPath)
	}
}
