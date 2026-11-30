package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

var sqliteHeaderMagic = []byte("SQLite format 3\x00")

// runStandbySync pulls verified hot SQLite snapshots from a primary Ometsuke hub
// (GET /api/v1/admin/ledger-snapshot) and atomically swaps the local standby DB
// for active-passive HA failover.
func runStandbySync(args []string, getenv func(string) string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("ometsuke standby-sync", flag.ContinueOnError)
	fs.SetOutput(stderr)
	hub := fs.String("hub", getenv("OMETSUKE_PRIMARY_HUB"), "primary hub base URL (OMETSUKE_PRIMARY_HUB)")
	dest := fs.String("dest", "/var/lib/ometsuke-standby/ledger.db", "destination standby ledger SQLite path")
	interval := fs.Duration("interval", 0, "sync interval (e.g. 60s); 0 performs one-shot sync and exits")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	base := strings.TrimRight(strings.TrimSpace(*hub), "/")
	if base == "" {
		fmt.Fprintln(stderr, "ometsuke standby-sync: -hub (or OMETSUKE_PRIMARY_HUB) is required")
		return 2
	}
	token := strings.TrimSpace(getenv("OMETSUKE_STANDBY_TOKEN"))
	client := &http.Client{Timeout: 60 * time.Second}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	syncOnce := func() error {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/api/v1/admin/ledger-snapshot", nil)
		if err != nil {
			return err
		}
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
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
		if err := os.MkdirAll(filepath.Dir(*dest), 0o700); err != nil {
			return err
		}
		tmp := *dest + ".standby.tmp"
		f, err := os.OpenFile(tmp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
		if err != nil {
			return err
		}
		h := sha256.New()
		n, copyErr := io.Copy(io.MultiWriter(f, h), resp.Body)
		syncErr := f.Sync()
		closeErr := f.Close()
		if copyErr != nil || syncErr != nil || closeErr != nil {
			_ = os.Remove(tmp)
			return fmt.Errorf("write snapshot: %v / %v / %v", copyErr, syncErr, closeErr)
		}
		gotSHA := hex.EncodeToString(h.Sum(nil))
		if wantSHA != "" && !strings.EqualFold(wantSHA, gotSHA) {
			_ = os.Remove(tmp)
			return fmt.Errorf("snapshot SHA-256 mismatch: got %s want %s", gotSHA, wantSHA)
		}
		hdr := make([]byte, len(sqliteHeaderMagic))
		rf, err := os.Open(tmp)
		if err != nil {
			_ = os.Remove(tmp)
			return err
		}
		_, rerr := io.ReadFull(rf, hdr)
		_ = rf.Close()
		if rerr != nil || !bytes.Equal(hdr, sqliteHeaderMagic) {
			_ = os.Remove(tmp)
			return fmt.Errorf("downloaded payload is not a valid SQLite database")
		}
		if err := os.Rename(tmp, *dest); err != nil {
			_ = os.Remove(tmp)
			return err
		}
		fmt.Fprintf(stdout, "synced standby ledger %s (%d bytes, sha256:%s)\n", *dest, n, gotSHA[:16])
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
