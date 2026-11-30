package worm

import (
	"strings"
	"testing"
	"time"
)

func TestSignPutObjectDefaultPortAndRetentionOverflowGuards(t *testing.T) {
	now := time.Date(2026, 11, 1, 12, 0, 0, 0, time.UTC)
	base := PutSignInput{
		Endpoint: "https://s3.eu-central-1.amazonaws.com:443",
		Bucket:   "ometsuke-worm", ObjectKey: "audit/2026.tar.gz", Region: "eu-central-1",
		AccessKey: "AKIAEXAMPLE", SecretKey: "secret", RetentionDays: 10000,
		Payload: []byte("archive"), Now: now,
	}
	got, err := SignPutObject(base)
	if err != nil {
		t.Fatalf("SignPutObject: %v", err)
	}
	if strings.Contains(got.URL, ":443") {
		t.Fatalf("default :443 port was not stripped from URL: %s", got.URL)
	}
	if got.Headers["x-amz-object-lock-retain-until-date"] != now.AddDate(0, 0, 10000).Format(time.RFC3339) {
		t.Fatalf("retain-until = %q, want %q", got.Headers["x-amz-object-lock-retain-until-date"], now.AddDate(0, 0, 10000).Format(time.RFC3339))
	}

	badColon := base
	badColon.Endpoint = "https://s3.amazonaws.com:"
	if _, err := SignPutObject(badColon); err == nil {
		t.Fatal("trailing colon in endpoint must be rejected")
	}

	tooLong := base
	tooLong.RetentionDays = 400000
	if _, err := SignPutObject(tooLong); err == nil {
		t.Fatal("excessive retention days must be rejected")
	}
}
