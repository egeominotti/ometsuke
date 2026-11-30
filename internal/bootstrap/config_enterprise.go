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

// EnterpriseConfig holds optional DFIR scheduling, CRI, retention, Prometheus metrics,
// Four-Eyes enforcement gate, S3 Object Lock WORM push, and signing settings.
// All fields stay comparable so Config remains comparable in unit tests.
type EnterpriseConfig struct {
	CRI             string // "", "off", or unix:///path/to/containerd.sock
	DFIRInterval    time.Duration
	RetentionDays   int
	ExposeMetrics   bool
	RequireFourEyes bool   // opt-in hard enforcement gate requiring single-use cosigned Four-Eyes seal
	SigningKey      Secret // optional 64-hex-char (32-byte) Ed25519 signing seed for evidence bundles
	AgentBinDir     string // optional directory holding ometsuke-linux-{amd64,arm64} for /api/v1/fleet/binary
	AllowSSHDeploy  bool   // opt-in flag enabling ephemeral SSH deploy on non-loopback hubs
	HubPublicURL    string // optional externally reachable hub URL advertised in install.sh
	WORMS3Endpoint  string // optional S3-compatible endpoint for WORM Object Lock push
	WORMS3Bucket    string // optional S3 bucket name for WORM Object Lock archives
	WORMS3Region    string // S3 region for SigV4 (default us-east-1)
	WORMS3Prefix    string // object key prefix (default ometsuke-worm/)
	WORMS3Interval  time.Duration
	WORMS3Retention int    // COMPLIANCE retention days (default 365)
	WORMS3AccessKey Secret // OMETSUKE_WORM_S3_ACCESS_KEY
	WORMS3SecretKey Secret // OMETSUKE_WORM_S3_SECRET_KEY
}

func registerEnterpriseFlags(fs *flag.FlagSet) {
	fs.String("cri", "", "CRI runtime socket (containerd/CRI-O), unix:// and an absolute path, or off (OMETSUKE_CRI)")
	fs.String("dfir-interval", "", "periodic DFIR baseline sweep & drift interval, e.g. 15m; 0 disables (OMETSUKE_DFIR_INTERVAL)")
	fs.String("retention-days", "", "delete ledger entries older than N days automatically; 0 disables (OMETSUKE_RETENTION_DAYS)")
	fs.Var(&switchFlag{}, "metrics-expose", "expose Ometsuke Prometheus /metrics on the loopback listener (OMETSUKE_METRICS_EXPOSE)")
	fs.Var(&switchFlag{}, "require-four-eyes", "require a single-use cosigned Four-Eyes approval ID for policy enforce and response actions (OMETSUKE_REQUIRE_FOUR_EYES)")
	fs.String("agent-binaries", "", "directory containing ometsuke-linux-{amd64,arm64} binaries served to enrolling nodes (OMETSUKE_AGENT_BINARIES)")
	fs.Var(&switchFlag{}, "allow-ssh-deploy", "allow admin ephemeral SSH agent deployment on non-loopback hubs (OMETSUKE_ALLOW_SSH_DEPLOY)")
	fs.String("hub-public-url", "", "default externally reachable hub URL advertised in generated install commands (OMETSUKE_HUB_PUBLIC_URL)")
	fs.String("worm-s3-endpoint", "", "S3-compatible endpoint URL for Object Lock COMPLIANCE WORM audit uploads (OMETSUKE_WORM_S3_ENDPOINT)")
	fs.String("worm-s3-bucket", "", "S3 bucket name for WORM Object Lock audit uploads (OMETSUKE_WORM_S3_BUCKET)")
	fs.String("worm-s3-region", "", "S3 region used for AWS SigV4 WORM uploads; defaults to us-east-1 (OMETSUKE_WORM_S3_REGION)")
	fs.String("worm-s3-prefix", "", "S3 object path prefix for WORM archives; defaults to ometsuke-worm/ (OMETSUKE_WORM_S3_PREFIX)")
	fs.String("worm-s3-interval", "", "periodic WORM S3 upload interval, e.g. 1h; 0 disables timer (OMETSUKE_WORM_S3_INTERVAL)")
	fs.String("worm-s3-retention-days", "", "S3 Object Lock COMPLIANCE retention period in days; defaults to 365 (OMETSUKE_WORM_S3_RETENTION_DAYS)")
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
	if raw, name, ok := s.get("require-four-eyes", "OMETSUKE_REQUIRE_FOUR_EYES"); ok {
		v, err := parseStrictBool(raw)
		if err != nil {
			return fmt.Errorf("%s must be true or false", name)
		}
		e.RequireFourEyes = v
	}
	e.AgentBinDir, _ = s.str("agent-binaries", "OMETSUKE_AGENT_BINARIES", "")
	e.HubPublicURL, _ = s.str("hub-public-url", "OMETSUKE_HUB_PUBLIC_URL", "")
	e.WORMS3Endpoint, _ = s.str("worm-s3-endpoint", "OMETSUKE_WORM_S3_ENDPOINT", "")
	e.WORMS3Bucket, _ = s.str("worm-s3-bucket", "OMETSUKE_WORM_S3_BUCKET", "")
	e.WORMS3Region, _ = s.str("worm-s3-region", "OMETSUKE_WORM_S3_REGION", "")
	e.WORMS3Prefix, _ = s.str("worm-s3-prefix", "OMETSUKE_WORM_S3_PREFIX", "")
	if raw, name, ok := s.get("worm-s3-interval", "OMETSUKE_WORM_S3_INTERVAL"); ok && raw != "" && raw != "0" {
		d, err := time.ParseDuration(raw)
		if err != nil || d < time.Minute {
			return fmt.Errorf("%s must be a duration >= 1m (or 0 to disable)", name)
		}
		e.WORMS3Interval = d
	}
	if raw, name, ok := s.get("worm-s3-retention-days", "OMETSUKE_WORM_S3_RETENTION_DAYS"); ok && raw != "" && raw != "0" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 || n > 3650 {
			return fmt.Errorf("%s must be an integer between 1 and 3650", name)
		}
		e.WORMS3Retention = n
	}
	if e.WORMS3AccessKey, err = s.secret("OMETSUKE_WORM_S3_ACCESS_KEY"); err != nil {
		return err
	}
	if e.WORMS3SecretKey, err = s.secret("OMETSUKE_WORM_S3_SECRET_KEY"); err != nil {
		return err
	}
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
