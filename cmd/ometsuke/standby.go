package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

const maxStandbySnapshotBytes int64 = 4 << 30 // 4 GiB

var sqliteHeaderMagic = []byte("SQLite format 3\x00")

// runStandbySync pulls verified hot SQLite snapshots from a primary Ometsuke hub
// (GET /api/v1/admin/ledger-snapshot) and atomically swaps the local standby DB
// for active-passive HA failover.
func runStandbySync(args []string, getenv func(string) string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("ometsuke standby-sync", flag.ContinueOnError)
	fs.SetOutput(stderr)
	hub := fs.String("hub", getenv("OMETSUKE_PRIMARY_HUB"), "primary hub base URL (OMETSUKE_PRIMARY_HUB)")
	dest := fs.String("dest", "/var/lib/ometsuke-standby/ometsuke.db", "destination standby ledger SQLite path")
	interval := fs.Duration("interval", 0, "sync interval (e.g. 60s); 0 performs one-shot sync and exits")
	hubCA := fs.String("hub-ca", getenv("OMETSUKE_HUB_CA"), "optional PEM CA bundle for primary hub TLS 1.3 verification")
	insecureHTTP := fs.Bool("insecure-allow-http", false, "allow plain http:// for non-loopback hub (closed lab VPN only)")
	operatorToken := fs.String("operator-token", getenv("OMETSUKE_OPERATOR_TOKEN"), "loopback operator token (prefer OMETSUKE_OPERATOR_TOKEN env var)")
	if err := fs.Parse(args); errors.Is(err, flag.ErrHelp) {
		return 0
	} else if err != nil || fs.NArg() != 0 {
		if err == nil {
			fmt.Fprintf(stderr, "ometsuke standby-sync: unexpected arguments: %v\n", fs.Args())
		}
		return 2
	}
	if *interval < 0 {
		fmt.Fprintln(stderr, "ometsuke standby-sync: -interval must be >= 0")
		return 2
	}
	base, err := validateStandbyHubURL(*hub, *insecureHTTP)
	if err != nil {
		fmt.Fprintf(stderr, "ometsuke standby-sync: %v\n", err)
		return 2
	}
	destPath := strings.TrimSpace(*dest)
	if destPath == "" {
		fmt.Fprintln(stderr, "ometsuke standby-sync: -dest is required")
		return 2
	}
	destPath = filepath.Clean(destPath)

	bearerToken := strings.TrimSpace(getenv("OMETSUKE_STANDBY_TOKEN"))
	opToken := strings.TrimSpace(*operatorToken)
	tlsCfg := &tls.Config{MinVersion: tls.VersionTLS13}
	if strings.TrimSpace(*hubCA) != "" {
		pemData, perr := os.ReadFile(*hubCA)
		if perr != nil {
			fmt.Fprintf(stderr, "ometsuke standby-sync: read -hub-ca: %v\n", perr)
			return 2
		}
		pool := x509.NewCertPool()
		if !pool.AppendCertsFromPEM(pemData) {
			fmt.Fprintln(stderr, "ometsuke standby-sync: -hub-ca contains no valid PEM certificates")
			return 2
		}
		tlsCfg.RootCAs = pool
	}
	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.TLSClientConfig = tlsCfg
	tr.ResponseHeaderTimeout = 30 * time.Second
	client := &http.Client{
		Transport: tr,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	syncOnce := func() error {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/api/v1/admin/ledger-snapshot", nil)
		if err != nil {
			return err
		}
		if bearerToken != "" {
			req.Header.Set("Authorization", "Bearer "+bearerToken)
		}
		if opToken != "" {
			req.Header.Set("Ometsuke-Token", opToken)
		}
		resp, err := client.Do(req)
		if err != nil {
			return err
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			msg, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
			return fmt.Errorf("primary returned HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(msg)))
		}
		wantSHA := strings.TrimSpace(resp.Header.Get("X-Ometsuke-Snapshot-SHA256"))
		if wantSHA == "" {
			return errors.New("primary response missing required X-Ometsuke-Snapshot-SHA256 header")
		}
		if sumBytes, err := hex.DecodeString(wantSHA); err != nil || len(sumBytes) != sha256.Size {
			return errors.New("primary response has invalid X-Ometsuke-Snapshot-SHA256 header")
		}
		n, gotSHA, err := writeStandbySnapshot(destPath, wantSHA, resp.Body, maxStandbySnapshotBytes)
		if err != nil {
			return err
		}
		fmt.Fprintf(stdout, "synced standby ledger %s (%d bytes, sha256:%s)\n", destPath, n, gotSHA[:16])
		return nil
	}

	if err := syncOnce(); err != nil {
		fmt.Fprintf(stderr, "ometsuke standby-sync: %v\n", err)
		if *interval <= 0 {
			return 1
		}
	}
	if *interval <= 0 {
		return 0
	}
	ticker := time.NewTicker(*interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return 0
		case <-ticker.C:
			if err := syncOnce(); err != nil {
				fmt.Fprintf(stderr, "ometsuke standby-sync: %v\n", err)
			}
		}
	}
}

func validateStandbyHubURL(raw string, insecureAllowHTTP bool) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", errors.New("-hub (or OMETSUKE_PRIMARY_HUB) is required")
	}
	u, err := url.Parse(trimmed)
	if err != nil || u.Host == "" || u.Hostname() == "" || (u.Scheme != "https" && u.Scheme != "http") || u.Opaque != "" {
		return "", errors.New("hub URL must be a valid https:// (or loopback http://) address")
	}
	if u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || strings.Contains(trimmed, "#") {
		return "", errors.New("hub URL must not contain userinfo, query, or fragment")
	}
	if u.Scheme == "http" && !insecureAllowHTTP && !isStandbyLoopback(u.Hostname()) {
		return "", errors.New("refusing plain http:// for non-loopback hub; use https:// or pass -insecure-allow-http")
	}
	return strings.TrimRight(u.String(), "/"), nil
}

func isStandbyLoopback(host string) bool {
	h := strings.TrimSuffix(strings.TrimPrefix(strings.TrimSpace(host), "["), "]")
	if strings.EqualFold(h, "localhost") {
		return true
	}
	ip := net.ParseIP(h)
	return ip != nil && ip.IsLoopback()
}

func writeStandbySnapshot(destPath, wantSHA string, body io.Reader, maxBytes int64) (int64, string, error) {
	hdr := make([]byte, len(sqliteHeaderMagic))
	if _, err := io.ReadFull(body, hdr); err != nil || !bytes.Equal(hdr, sqliteHeaderMagic) {
		return 0, "", errors.New("downloaded payload is not a valid SQLite database")
	}
	destDir := filepath.Dir(destPath)
	if err := os.MkdirAll(destDir, 0o700); err != nil {
		return 0, "", err
	}
	f, err := os.CreateTemp(destDir, ".ometsuke-standby-*.tmp")
	if err != nil {
		return 0, "", err
	}
	tmp := f.Name()
	closed := false
	renamed := false
	defer func() {
		if !closed {
			_ = f.Close()
		}
		if !renamed {
			_ = os.Remove(tmp)
		}
	}()
	if err := f.Chmod(0o600); err != nil {
		return 0, "", err
	}
	h := sha256.New()
	mw := io.MultiWriter(f, h)
	if _, err := mw.Write(hdr); err != nil {
		return 0, "", fmt.Errorf("write snapshot header: %w", err)
	}
	rem, err := io.Copy(mw, io.LimitReader(body, maxBytes-int64(len(hdr))+1))
	if err != nil {
		return 0, "", fmt.Errorf("write snapshot: %w", err)
	}
	n := int64(len(hdr)) + rem
	if n > maxBytes {
		return 0, "", fmt.Errorf("snapshot exceeds maximum allowed size (%d bytes)", maxBytes)
	}
	gotSHA := hex.EncodeToString(h.Sum(nil))
	if !strings.EqualFold(wantSHA, gotSHA) {
		return 0, "", fmt.Errorf("snapshot SHA-256 mismatch: got %s want %s", gotSHA, wantSHA)
	}
	if err := f.Sync(); err != nil {
		return 0, "", fmt.Errorf("sync snapshot: %w", err)
	}
	closed = true
	if err := f.Close(); err != nil {
		return 0, "", fmt.Errorf("close snapshot: %w", err)
	}
	for _, sidecar := range []string{destPath + "-wal", destPath + "-shm"} {
		if err := os.Remove(sidecar); err != nil && !errors.Is(err, os.ErrNotExist) {
			return 0, "", fmt.Errorf("remove stale sidecar %s: %w", sidecar, err)
		}
	}
	if err := os.Rename(tmp, destPath); err != nil {
		return 0, "", err
	}
	renamed = true
	if err := syncDir(destDir); err != nil {
		return 0, "", fmt.Errorf("sync standby directory: %w", err)
	}
	return n, gotSHA, nil
}

func syncDir(dir string) error {
	d, err := os.Open(dir)
	if err != nil {
		return err
	}
	defer d.Close()
	return d.Sync()
}
