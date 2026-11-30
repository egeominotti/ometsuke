package worm_test

import (
	"strings"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/worm"
)

func TestSignPutObjectBuildsComplianceSigV4Headers(t *testing.T) {
	now := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	signed, err := worm.SignPutObject(worm.PutSignInput{
		Endpoint:      "https://s3.eu-central-1.amazonaws.com",
		Bucket:        "ometsuke-worm-prod",
		ObjectKey:     "ometsuke-worm/archive-20261130.tar.gz",
		Region:        "eu-central-1",
		AccessKey:     "AKIAEXAMPLE",
		SecretKey:     "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY",
		RetentionDays: 365,
		Payload:       []byte("signed-worm-archive-payload"),
		Now:           now,
	})
	if err != nil {
		t.Fatalf("SignPutObject: %v", err)
	}
	if signed.URL != "https://s3.eu-central-1.amazonaws.com/ometsuke-worm-prod/ometsuke-worm/archive-20261130.tar.gz" {
		t.Fatalf("URL = %q", signed.URL)
	}
	if got := signed.Headers["x-amz-object-lock-mode"]; got != "COMPLIANCE" {
		t.Fatalf("lock mode = %q, want COMPLIANCE", got)
	}
	if got := signed.Headers["x-amz-object-lock-retain-until-date"]; got != "2027-11-30T12:00:00Z" {
		t.Fatalf("retain-until = %q", got)
	}
	auth := signed.Headers["Authorization"]
	if !strings.HasPrefix(auth, "AWS4-HMAC-SHA256 Credential=AKIAEXAMPLE/20261130/eu-central-1/s3/aws4_request, SignedHeaders=") || !strings.Contains(auth, "x-amz-object-lock-mode") {
		t.Fatalf("unexpected Authorization header: %q", auth)
	}
	if signed.Headers["Content-MD5"] == "" || signed.Headers["X-Amz-Content-Sha256"] == "" {
		t.Fatalf("missing digest headers: %+v", signed.Headers)
	}
}
