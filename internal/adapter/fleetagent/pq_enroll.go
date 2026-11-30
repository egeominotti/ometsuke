package fleetagent

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	domainfleet "github.com/egeominotti/ometsuke/internal/domain/fleet"
	"github.com/egeominotti/ometsuke/internal/domain/pqc"
)

// CredentialsFile is persisted at mode 0600 on the enrolled Linux node.
type CredentialsFile struct {
	HubURL             string             `json:"hub_url"`
	NodeID             domainfleet.NodeID `json:"node_id"`
	Hostname           string             `json:"hostname"`
	Cluster            string             `json:"cluster,omitempty"`
	Labels             map[string]string  `json:"labels,omitempty"`
	NodeToken          string             `json:"node_token"`
	CryptoSuite        string             `json:"crypto_suite"`
	HPKESuite          string             `json:"hpke_suite"`
	HubPublic          pqc.PublicIdentity `json:"hub_public"`
	AgentSeeds         pqc.IdentitySeeds  `json:"agent_seeds"`
	AllowRemoteActions bool               `json:"allow_remote_actions,omitempty"`
	EnrolledAt         time.Time          `json:"enrolled_at"`
}

// EnrollConfig configures one-time Post-Quantum enrollment (`ometsuke agent enroll`).
type EnrollConfig struct {
	HubURL             string
	EnrollmentToken    string
	NodeID             domainfleet.NodeID
	Hostname           string
	Cluster            string
	Labels             map[string]string
	AgentVersion       string
	AllowRemoteActions bool
	CredentialsPath    string
	HubCAPath          string
	InsecureAllowHTTP  bool
	HTTPClient         *http.Client
}

// BuildPQHTTPClient returns an HTTP client enforcing TLS 1.3 with Go 1.27 hybrid Post-Quantum
// key exchange (X25519MLKEM768 negotiated by default) and optional custom hub CA.
func BuildPQHTTPClient(hubCAPath string, timeout time.Duration) (*http.Client, error) {
	if timeout <= 0 {
		timeout = 35 * time.Second
	}
	tlsCfg := &tls.Config{MinVersion: tls.VersionTLS13}
	if strings.TrimSpace(hubCAPath) != "" {
		pemData, err := os.ReadFile(hubCAPath)
		if err != nil {
			return nil, fmt.Errorf("read hub CA %s: %w", hubCAPath, err)
		}
		pool := x509.NewCertPool()
		if !pool.AppendCertsFromPEM(pemData) {
			return nil, fmt.Errorf("parse hub CA %s: no valid PEM certificates", hubCAPath)
		}
		tlsCfg.RootCAs = pool
	}
	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.TLSClientConfig = tlsCfg
	return &http.Client{
		Transport: tr,
		Timeout:   timeout,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}, nil
}

// CheckHubURL enforces HTTPS for non-loopback hub URLs unless insecureAllowHTTP is true.
func CheckHubURL(raw string, insecureAllowHTTP bool) (string, error) {
	u, err := url.Parse(strings.TrimRight(strings.TrimSpace(raw), "/"))
	if err != nil || u.Host == "" || (u.Scheme != "https" && u.Scheme != "http") {
		return "", errors.New("hub URL must be a valid https:// (or loopback http://) address")
	}
	if u.Scheme == "http" && !insecureAllowHTTP && !isLoopbackHost(u.Hostname()) {
		return "", errors.New("refusing plain http:// for non-loopback hub; use https:// or pass -insecure-allow-http")
	}
	return strings.TrimRight(u.String(), "/"), nil
}

// Enroll generates fresh local ML-DSA-65 + Ed25519 + HPKE MLKEM768X25519 keys,
// registers the public bundle with the hub, opens the HPKE-sealed credentials, and saves 0600.
func Enroll(ctx context.Context, cfg EnrollConfig) (CredentialsFile, error) {
	hubURL, err := CheckHubURL(cfg.HubURL, cfg.InsecureAllowHTTP)
	if err != nil {
		return CredentialsFile{}, err
	}
	if err := domainfleet.ValidateNodeID(cfg.NodeID); err != nil {
		return CredentialsFile{}, err
	}
	if strings.TrimSpace(cfg.EnrollmentToken) == "" {
		return CredentialsFile{}, errors.New("enrollment token is required")
	}
	httpClient := cfg.HTTPClient
	if httpClient == nil {
		httpClient, err = BuildPQHTTPClient(cfg.HubCAPath, 30*time.Second)
		if err != nil {
			return CredentialsFile{}, err
		}
	}
	id, err := pqc.GenerateIdentity()
	if err != nil {
		return CredentialsFile{}, err
	}
	seeds, err := id.Seeds()
	if err != nil {
		return CredentialsFile{}, err
	}
	hostname := strings.TrimSpace(cfg.Hostname)
	if hostname == "" {
		hostname, _ = os.Hostname()
	}
	payload, err := json.Marshal(map[string]any{
		"enrollment_token":     strings.TrimSpace(cfg.EnrollmentToken),
		"node_id":              string(cfg.NodeID),
		"hostname":             hostname,
		"cluster":              strings.TrimSpace(cfg.Cluster),
		"labels":               cfg.Labels,
		"public":               id.Public(),
		"agent_version":        cfg.AgentVersion,
		"allow_remote_actions": cfg.AllowRemoteActions,
	})
	if err != nil {
		return CredentialsFile{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, hubURL+"/api/v1/fleet/enroll", bytes.NewReader(payload))
	if err != nil {
		return CredentialsFile{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := httpClient.Do(req)
	if err != nil {
		return CredentialsFile{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return CredentialsFile{}, fmt.Errorf("hub enroll returned %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	var enr struct {
		NodeID            domainfleet.NodeID `json:"node_id"`
		CryptoSuite       string             `json:"crypto_suite"`
		HPKESuite         string             `json:"hpke_suite"`
		SealedCredentials string             `json:"sealed_credentials"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&enr); err != nil {
		return CredentialsFile{}, err
	}
	info := []byte("ometsuke-hpke-v1:" + string(cfg.NodeID) + ":enroll")
	plain, err := pqc.OpenHPKE(id, info, enr.SealedCredentials)
	if err != nil {
		return CredentialsFile{}, fmt.Errorf("decrypt hpke enrollment credentials: %w", err)
	}
	var opened struct {
		NodeToken string             `json:"node_token"`
		Cluster   string             `json:"cluster"`
		Labels    map[string]string  `json:"labels"`
		HubPublic pqc.PublicIdentity `json:"hub_public"`
	}
	if err := json.Unmarshal(plain, &opened); err != nil || opened.NodeToken == "" {
		return CredentialsFile{}, errors.New("invalid decrypted enrollment credentials")
	}
	if err := opened.HubPublic.Check(); err != nil {
		return CredentialsFile{}, fmt.Errorf("invalid hub PQ public identity: %w", err)
	}
	cf := CredentialsFile{
		HubURL:             hubURL,
		NodeID:             cfg.NodeID,
		Hostname:           hostname,
		Cluster:            opened.Cluster,
		Labels:             opened.Labels,
		NodeToken:          opened.NodeToken,
		CryptoSuite:        pqc.SuiteCompositeV1,
		HPKESuite:          pqc.HPKESuiteV1,
		HubPublic:          opened.HubPublic,
		AgentSeeds:         seeds,
		AllowRemoteActions: cfg.AllowRemoteActions,
		EnrolledAt:         time.Now().UTC(),
	}
	if cfg.CredentialsPath != "" {
		if err := SaveCredentials(cfg.CredentialsPath, cf); err != nil {
			return CredentialsFile{}, err
		}
	}
	return cf, nil
}

// SaveCredentials writes cf atomically with mode 0600 using an exclusive temp file + fsync.
func SaveCredentials(path string, cf CredentialsFile) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(cf, "", "  ")
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".ometsuke-cred-*.tmp")
	if err != nil {
		return err
	}
	tmp := f.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmp)
		}
	}()
	if err := f.Chmod(0o600); err != nil {
		_ = f.Close()
		return err
	}
	if _, err := f.Write(raw); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		return err
	}
	cleanup = false
	return nil
}

// LoadCredentials reads a 0600 credentials file and reconstructs the agent's PQ Identity.
func LoadCredentials(path string) (CredentialsFile, *pqc.Identity, error) {
	info, err := os.Stat(path)
	if err != nil {
		return CredentialsFile{}, nil, err
	}
	if info.Mode().Perm()&0o077 != 0 {
		return CredentialsFile{}, nil, fmt.Errorf("credentials file %s has insecure permissions %o; run chmod 600", path, info.Mode().Perm())
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return CredentialsFile{}, nil, err
	}
	var cf CredentialsFile
	if err := json.Unmarshal(raw, &cf); err != nil {
		return CredentialsFile{}, nil, err
	}
	id, err := pqc.IdentityFromSeeds(cf.AgentSeeds)
	if err != nil {
		return CredentialsFile{}, nil, err
	}
	if err := cf.HubPublic.Check(); err != nil {
		return CredentialsFile{}, nil, err
	}
	return cf, id, nil
}

func isLoopbackHost(host string) bool {
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}
