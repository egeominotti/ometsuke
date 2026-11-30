package s3worm_test

import (
	"crypto/md5"
	"encoding/base64"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/s3worm"
)

func TestUploaderPushesSignedComplianceArchive(t *testing.T) {
	var gotPath, gotAuth, gotMode, gotRetain, gotMD5 string
	var gotBody []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		gotPath = r.URL.Path
		gotAuth = r.Header.Get("Authorization")
		gotMode = r.Header.Get("x-amz-object-lock-mode")
		gotRetain = r.Header.Get("x-amz-object-lock-retain-until-date")
		gotMD5 = r.Header.Get("Content-MD5")
		gotBody, _ = io.ReadAll(r.Body)
		w.Header().Set("ETag", `"deadbeef1234"`)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	up := s3worm.New(s3worm.Config{
		Endpoint:      srv.URL,
		Bucket:        "audit-worm",
		Region:        "eu-west-1",
		AccessKey:     "test-ak",
		SecretKey:     "test-sk-super-secret",
		RetentionDays: 365,
	})
	payload := []byte("ometsuke-worm-tar-gz-bytes")
	res, err := up.Push(t.Context(), payload, time.Date(2026, 11, 30, 10, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("Push: %v", err)
	}
	if res.ETag != "deadbeef1234" || res.LockMode != "COMPLIANCE" || !strings.HasPrefix(gotPath, "/audit-worm/ometsuke-worm/") {
		t.Fatalf("unexpected result=%+v path=%q", res, gotPath)
	}
	if gotMode != "COMPLIANCE" || gotRetain != "2027-11-30T10:00:00Z" {
		t.Fatalf("unexpected object lock headers mode=%q retain=%q", gotMode, gotRetain)
	}
	if !strings.HasPrefix(gotAuth, "AWS4-HMAC-SHA256 Credential=test-ak/20261130/eu-west-1/s3/aws4_request") {
		t.Fatalf("unexpected auth header: %q", gotAuth)
	}
	sum := md5.Sum(gotBody)
	if gotMD5 != base64.StdEncoding.EncodeToString(sum[:]) {
		t.Fatalf("Content-MD5 mismatch: got %q", gotMD5)
	}
	st := up.Status()
	if !st.Configured || st.PushCount != 1 || st.LastETag != "deadbeef1234" {
		t.Fatalf("unexpected status: %+v", st)
	}
}

func TestUploaderDoesNotFollow307Redirect(t *testing.T) {
	var targetHits atomic.Int32
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		targetHits.Add(1)
		w.WriteHeader(http.StatusOK)
	}))
	defer target.Close()

	redirector := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, target.URL+"/replayed-put", http.StatusTemporaryRedirect)
	}))
	defer redirector.Close()

	up := s3worm.New(s3worm.Config{
		Endpoint:      redirector.URL,
		Bucket:        "audit-worm",
		Region:        "eu-west-1",
		AccessKey:     "test-ak",
		SecretKey:     "test-sk-super-secret",
		RetentionDays: 365,
	})
	_, err := up.Push(t.Context(), []byte("signed-payload"), time.Date(2026, 11, 30, 10, 0, 0, 0, time.UTC))
	if err == nil {
		t.Fatal("expected error when S3 endpoint returns 307 redirect, got nil")
	}
	if !strings.Contains(err.Error(), "HTTP 307") {
		t.Fatalf("expected HTTP 307 error, got %v", err)
	}
	if got := targetHits.Load(); got != 0 {
		t.Fatalf("redirect target was hit %d times, want 0", got)
	}
	if st := up.Status(); st.PushCount != 0 || st.LastError == "" {
		t.Fatalf("unexpected status after refused redirect: %+v", st)
	}
}

func TestUploaderStatusSanitizesEndpointAndTruncatesError(t *testing.T) {
	longBody := "<Error><Message>" + strings.Repeat("SECRET_UPSTREAM_BODY_", 25) + "</Message></Error>"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
		_, _ = io.WriteString(w, longBody)
	}))
	defer srv.Close()

	up := s3worm.New(s3worm.Config{
		Endpoint:  srv.URL,
		Bucket:    "audit-worm",
		Region:    "eu-west-1",
		AccessKey: "test-ak",
		SecretKey: "test-sk-super-secret",
	})
	if _, err := up.Push(t.Context(), []byte("payload"), time.Date(2026, 11, 30, 10, 0, 0, 0, time.UTC)); err == nil {
		t.Fatal("expected HTTP 502 error")
	}
	st := up.Status()
	if len([]rune(st.LastError)) > 160 {
		t.Fatalf("LastError length = %d, want <= 160: %q", len([]rune(st.LastError)), st.LastError)
	}
	if !strings.HasSuffix(st.LastError, "...") {
		t.Fatalf("expected truncated LastError ending with ..., got %q", st.LastError)
	}

	dirty := s3worm.New(s3worm.Config{
		Endpoint:  "https://ak:supersecret@s3.eu-central-1.amazonaws.com/custom?token=leak#frag",
		Bucket:    "audit-worm",
		Region:    "eu-central-1",
		AccessKey: "test-ak",
		SecretKey: "test-sk-super-secret",
	})
	dirtyStatus := dirty.Status()
	if dirtyStatus.Endpoint != "https://s3.eu-central-1.amazonaws.com/custom" {
		t.Fatalf("sanitized Endpoint = %q", dirtyStatus.Endpoint)
	}
	if strings.Contains(dirtyStatus.Endpoint, "supersecret") || strings.Contains(dirtyStatus.Endpoint, "leak") {
		t.Fatalf("Endpoint leaked secret/query: %q", dirtyStatus.Endpoint)
	}
}
