package s3worm_test

import (
	"crypto/md5"
	"encoding/base64"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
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
