package bootstrap

import (
	"crypto/ed25519"
	"encoding/hex"
	"flag"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// EnterpriseConfig holds optional DFIR scheduling, CRI, retention, Prometheus metrics, and signing settings.
// All fields stay comparable so Config remains comparable in unit tests.
type EnterpriseConfig struct {
	CRI            string // "", "off", or unix:///path/to/containerd.sock
	DFIRInterval   time.Duration
	RetentionDays  int
	ExposeMetrics  bool
	SigningKey     Secret // optional 64-hex-char (32-byte) Ed25519 signing seed for evidence bundles
	AgentBinDir    string // optional directory holding ometsuke-linux-{amd64,arm64} for /api/v1/fleet/binary
	AllowSSHDeploy bool   // opt-in flag enabling ephemeral SSH deploy on non-loopback hubs
	HubPublicURL   string // optional externally reachable hub URL advertised in install.sh
}

func registerEnterpriseFlags(fs *flag.FlagSet) {
	fs.String("cri", "", "CRI runtime socket (containerd/CRI-O), unix:// and an absolute path, or off (OMETSUKE_CRI)")
	fs.String("dfir-interval", "", "periodic DFIR baseline sweep & drift interval, e.g. 15m; 0 disables (OMETSUKE_DFIR_INTERVAL)")
	fs.String("retention-days", "", "delete ledger entries older than N days automatically; 0 disables (OMETSUKE_RETENTION_DAYS)")
	fs.Var(&switchFlag{}, "metrics-expose", "expose Ometsuke Prometheus /metrics on the loopback listener (OMETSUKE_METRICS_EXPOSE)")
	fs.String("agent-binaries", "", "directory containing ometsuke-linux-{amd64,arm64} binaries served to enrolling nodes (OMETSUKE_AGENT_BINARIES)")
	fs.Var(&switchFlag{}, "allow-ssh-deploy", "allow admin ephemeral SSH agent deployment on non-loopback hubs (OMETSUKE_ALLOW_SSH_DEPLOY)")
	fs.String("hub-public-url", "", "default externally reachable hub URL advertised in generated install commands (OMETSUKE_HUB_PUBLIC_URL)")
}

func (s sources) resolveEnterprise(cfg *Config) error {
	var e EnterpriseConfig
	criSock, criName := s.str("cri", "OMETSUKE_CRI", "")
	if criSock != "" && criSock != "off" && !isUnixSocket(criSock) {
		return fmt.Errorf("%s must be off, or unix:// followed by an absolute path", criName)
	}
	e.CRI = criSock

	if raw, name, ok := s.get("dfir-interval", "OMETSUKE_DFIR_INTERVAL"); ok && raw != "" && raw != "0" {
		d, err := time.ParseDuration(raw)
		if err != nil || d < time.Minute {
			return fmt.Errorf("%s must be a duration >= 1m (or 0 to disable)", name)
		}
		e.DFIRInterval = d
	}

	if raw, name, ok := s.get("retention-days", "OMETSUKE_RETENTION_DAYS"); ok && raw != "" && raw != "0" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 || n > 3650 {
			return fmt.Errorf("%s must be an integer between 1 and 3650", name)
		}
		e.RetentionDays = n
	}

	if raw, name, ok := s.get("metrics-expose", "OMETSUKE_METRICS_EXPOSE"); ok {
		v, err := parseStrictBool(raw)
		if err != nil {
			return fmt.Errorf("%s must be true or false", name)
		}
		e.ExposeMetrics = v
	}

	var err error
	if e.SigningKey, err = s.secret("OMETSUKE_SIGNING_KEY"); err != nil {
		return err
	}
	if e.SigningKey.Set() {
		seed, derr := hex.DecodeString(strings.TrimSpace(e.SigningKey.Reveal()))
		if derr != nil || len(seed) != ed25519.SeedSize {
			return fmt.Errorf("OMETSUKE_SIGNING_KEY must be a 64-character hex Ed25519 seed")
		}
	}
	if raw, name, ok := s.get("allow-ssh-deploy", "OMETSUKE_ALLOW_SSH_DEPLOY"); ok {
		v, err := parseStrictBool(raw)
		if err != nil {
			return fmt.Errorf("%s must be true or false", name)
		}
		e.AllowSSHDeploy = v
	}
	e.AgentBinDir, _ = s.str("agent-binaries", "OMETSUKE_AGENT_BINARIES", "")
	e.HubPublicURL, _ = s.str("hub-public-url", "OMETSUKE_HUB_PUBLIC_URL", "")
	cfg.Enterprise = e
	return nil
}

func decodeSigningSeed(s Secret) []byte {
	if !s.Set() {
		return nil
	}
	b, err := hex.DecodeString(strings.TrimSpace(s.Reveal()))
	if err != nil || len(b) != ed25519.SeedSize {
		return nil
	}
	return b
}

func signingSeedOrDefault(s Secret, fallback []byte) []byte {
	if b := decodeSigningSeed(s); len(b) == ed25519.SeedSize {
		return b
	}
	if len(fallback) == ed25519.SeedSize {
		return fallback
	}
	return nil
}
