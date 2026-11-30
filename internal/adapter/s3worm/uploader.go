// Package s3worm pushes Ed25519-signed Ometsuke WORM audit archives to any
// S3-compatible bucket with Object Lock COMPLIANCE retention using pure stdlib SigV4.
package s3worm

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/worm"
)

const maxStatusErrorLen = 160

func noRedirects(*http.Request, []*http.Request) error {
	return http.ErrUseLastResponse
}

// Config defines the S3 Object Lock destination. Credentials are never exposed in Status.
type Config struct {
	Endpoint      string
	Bucket        string
	Region        string
	Prefix        string
	AccessKey     string
	SecretKey     string
	LockMode      string
	RetentionDays int
	HTTPClient    *http.Client
}

// PushResult describes one completed S3 Object Lock WORM archive upload.
type PushResult struct {
	PushedAt      time.Time `json:"pushed_at"`
	Bucket        string    `json:"bucket"`
	ObjectKey     string    `json:"object_key"`
	Bytes         int       `json:"bytes"`
	LockMode      string    `json:"lock_mode"`
	RetentionDays int       `json:"retention_days"`
	RetainUntil   string    `json:"retain_until"`
	ETag          string    `json:"etag,omitempty"`
}

// StatusSnapshot reports redacted S3 WORM status to operators and compliance audits.
type StatusSnapshot struct {
	Configured    bool      `json:"configured"`
	Endpoint      string    `json:"endpoint,omitempty"`
	Bucket        string    `json:"bucket,omitempty"`
	Region        string    `json:"region,omitempty"`
	Prefix        string    `json:"prefix,omitempty"`
	LockMode      string    `json:"lock_mode,omitempty"`
	RetentionDays int       `json:"retention_days,omitempty"`
	PushCount     int       `json:"push_count"`
	LastPushAt    time.Time `json:"last_push_at,omitzero"`
	LastObjectKey string    `json:"last_object_key,omitempty"`
	LastETag      string    `json:"last_etag,omitempty"`
	LastError     string    `json:"last_error,omitempty"`
}

// Uploader signs and uploads WORM archives to S3 Object Lock storage.
type Uploader struct {
	cfg    Config
	client *http.Client

	mu         sync.Mutex
	pushCount  int
	lastPushAt time.Time
	lastKey    string
	lastETag   string
	lastErr    string
}

// New constructs an Uploader with safe COMPLIANCE defaults.
func New(cfg Config) *Uploader {
	if strings.TrimSpace(cfg.Region) == "" {
		cfg.Region = "us-east-1"
	}
	if strings.TrimSpace(cfg.Prefix) == "" {
		cfg.Prefix = "ometsuke-worm/"
	}
	if !strings.HasSuffix(cfg.Prefix, "/") {
		cfg.Prefix += "/"
	}
	cfg.LockMode = strings.ToUpper(strings.TrimSpace(cfg.LockMode))
	if cfg.LockMode == "" {
		cfg.LockMode = "COMPLIANCE"
	}
	if cfg.RetentionDays <= 0 {
		cfg.RetentionDays = 365
	}
	client := cfg.HTTPClient
	if client == nil {
		client = &http.Client{
			Timeout:       30 * time.Second,
			CheckRedirect: noRedirects,
		}
	} else if client.CheckRedirect == nil {
		cloned := *client
		cloned.CheckRedirect = noRedirects
		client = &cloned
	}
	return &Uploader{cfg: cfg, client: client}
}

// Configured reports whether endpoint, bucket, and credentials are set.
func (u *Uploader) Configured() bool {
	if u == nil {
		return false
	}
	return strings.TrimSpace(u.cfg.Endpoint) != "" &&
		strings.TrimSpace(u.cfg.Bucket) != "" &&
		strings.TrimSpace(u.cfg.AccessKey) != "" &&
		strings.TrimSpace(u.cfg.SecretKey) != ""
}

// Push signs and uploads archiveBytes as a new immutable S3 Object Lock object.
func (u *Uploader) Push(ctx context.Context, archiveBytes []byte, now time.Time) (PushResult, error) {
	if !u.Configured() {
		return PushResult{}, fmt.Errorf("s3 worm uploader is not configured")
	}
	nowUTC := now.UTC()
	if nowUTC.IsZero() {
		nowUTC = time.Now().UTC()
	}
	key := fmt.Sprintf("%sometsuke-worm-%s-%d.tar.gz", u.cfg.Prefix, nowUTC.Format("20060102-150405"), nowUTC.UnixNano()%1_000_000)
	signed, err := worm.SignPutObject(worm.PutSignInput{
		Endpoint:      u.cfg.Endpoint,
		Bucket:        u.cfg.Bucket,
		ObjectKey:     key,
		Region:        u.cfg.Region,
		AccessKey:     u.cfg.AccessKey,
		SecretKey:     u.cfg.SecretKey,
		LockMode:      u.cfg.LockMode,
		RetentionDays: u.cfg.RetentionDays,
		Payload:       archiveBytes,
		Now:           nowUTC,
	})
	if err != nil {
		u.recordErr(err)
		return PushResult{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPut, signed.URL, bytes.NewReader(archiveBytes))
	if err != nil {
		u.recordErr(err)
		return PushResult{}, err
	}
	req.ContentLength = int64(len(archiveBytes))
	for k, v := range signed.Headers {
		req.Header.Set(k, v)
	}
	resp, err := u.client.Do(req)
	if err != nil {
		u.recordErr(err)
		return PushResult{}, fmt.Errorf("s3 worm put: %w", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		snippet := truncateError(string(body))
		if snippet != "" {
			err = fmt.Errorf("s3 worm put returned HTTP %d: %s", resp.StatusCode, snippet)
		} else {
			err = fmt.Errorf("s3 worm put returned HTTP %d", resp.StatusCode)
		}
		u.recordErr(err)
		return PushResult{}, err
	}
	res := PushResult{
		PushedAt:      nowUTC,
		Bucket:        u.cfg.Bucket,
		ObjectKey:     key,
		Bytes:         len(archiveBytes),
		LockMode:      u.cfg.LockMode,
		RetentionDays: u.cfg.RetentionDays,
		RetainUntil:   signed.Headers["x-amz-object-lock-retain-until-date"],
		ETag:          strings.Trim(resp.Header.Get("ETag"), `"`),
	}
	u.mu.Lock()
	u.pushCount++
	u.lastPushAt = res.PushedAt
	u.lastKey = res.ObjectKey
	u.lastETag = res.ETag
	u.lastErr = ""
	u.mu.Unlock()
	return res, nil
}

// Status returns the current redacted configuration and last upload telemetry.
func (u *Uploader) Status() StatusSnapshot {
	if u == nil || !u.Configured() {
		return StatusSnapshot{Configured: false}
	}
	u.mu.Lock()
	defer u.mu.Unlock()
	return StatusSnapshot{
		Configured:    true,
		Endpoint:      sanitizeEndpoint(u.cfg.Endpoint),
		Bucket:        u.cfg.Bucket,
		Region:        u.cfg.Region,
		Prefix:        u.cfg.Prefix,
		LockMode:      u.cfg.LockMode,
		RetentionDays: u.cfg.RetentionDays,
		PushCount:     u.pushCount,
		LastPushAt:    u.lastPushAt,
		LastObjectKey: u.lastKey,
		LastETag:      u.lastETag,
		LastError:     truncateError(u.lastErr),
	}
}

// RunScheduler periodically invokes buildArchive and uploads WORM bundles to S3 Object Lock.
func (u *Uploader) RunScheduler(ctx context.Context, interval time.Duration, buildArchive func(context.Context) ([]byte, error), log *slog.Logger) {
	if u == nil || !u.Configured() || interval <= 0 {
		return
	}
	if log == nil {
		log = slog.Default()
	}
	pushOnce := func() {
		data, err := buildArchive(ctx)
		if err != nil {
			log.Warn("scheduled worm archive build failed", "err", err)
			return
		}
		res, err := u.Push(ctx, data, time.Now().UTC())
		if err != nil {
			log.Warn("scheduled s3 worm push failed", "err", err)
			return
		}
		log.Info("pushed signed WORM audit archive to S3 Object Lock",
			"bucket", res.Bucket, "key", res.ObjectKey, "bytes", res.Bytes, "lock_mode", res.LockMode)
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			pushOnce()
		}
	}
}

func (u *Uploader) recordErr(err error) {
	u.mu.Lock()
	u.lastErr = truncateError(err.Error())
	u.mu.Unlock()
}

func sanitizeEndpoint(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	u, err := url.Parse(trimmed)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return ""
	}
	return u.Scheme + "://" + u.Host + u.Path
}

func truncateError(msg string) string {
	clean := strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7f {
			return ' '
		}
		return r
	}, msg)
	clean = strings.Join(strings.Fields(clean), " ")
	runes := []rune(clean)
	if len(runes) <= maxStatusErrorLen {
		return clean
	}
	return string(runes[:maxStatusErrorLen-3]) + "..."
}
