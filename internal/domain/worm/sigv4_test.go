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

func TestSignPutObjectRejectsInvalidInputs(t *testing.T) {
	base := func() worm.PutSignInput {
		return worm.PutSignInput{
			Endpoint:      "https://s3.eu-central-1.amazonaws.com",
			Bucket:        "ometsuke-worm-prod",
			ObjectKey:     "ometsuke-worm/archive-20261130.tar.gz",
			Region:        "eu-central-1",
			AccessKey:     "AKIAEXAMPLE",
			SecretKey:     "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY",
			RetentionDays: 365,
			Payload:       []byte("payload"),
			Now:           time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC),
		}
	}

	cases := []struct {
		name   string
		mutate func(*worm.PutSignInput)
	}{
		{"endpoint userinfo", func(in *worm.PutSignInput) { in.Endpoint = "https://ak:sk@s3.eu-central-1.amazonaws.com" }},
		{"endpoint query", func(in *worm.PutSignInput) { in.Endpoint = "https://s3.eu-central-1.amazonaws.com?x=1" }},
		{"endpoint empty query", func(in *worm.PutSignInput) { in.Endpoint = "https://s3.eu-central-1.amazonaws.com?" }},
		{"endpoint fragment", func(in *worm.PutSignInput) { in.Endpoint = "https://s3.eu-central-1.amazonaws.com#frag" }},
		{"endpoint path traversal", func(in *worm.PutSignInput) { in.Endpoint = "https://s3.eu-central-1.amazonaws.com/a/../b" }},
		{"object key leading traversal", func(in *worm.PutSignInput) { in.ObjectKey = "../other-bucket/evil.tar.gz" }},
		{"object key nested traversal", func(in *worm.PutSignInput) { in.ObjectKey = "prefix/../evil.tar.gz" }},
		{"object key trailing traversal", func(in *worm.PutSignInput) { in.ObjectKey = "prefix/.." }},
		{"object key query char", func(in *worm.PutSignInput) { in.ObjectKey = "prefix/file?acl=public" }},
		{"object key fragment char", func(in *worm.PutSignInput) { in.ObjectKey = "prefix/file#frag" }},
		{"object key control char", func(in *worm.PutSignInput) { in.ObjectKey = "prefix/file\r\nX-Evil: 1" }},
		{"bucket too short", func(in *worm.PutSignInput) { in.Bucket = "ab" }},
		{"bucket too long", func(in *worm.PutSignInput) { in.Bucket = strings.Repeat("a", 64) }},
		{"bucket uppercase", func(in *worm.PutSignInput) { in.Bucket = "Ometsuke-Prod" }},
		{"bucket double dot", func(in *worm.PutSignInput) { in.Bucket = "ometsuke..prod" }},
		{"bucket leading hyphen", func(in *worm.PutSignInput) { in.Bucket = "-ometsuke-prod" }},
		{"bucket slash", func(in *worm.PutSignInput) { in.Bucket = "ometsuke/prod" }},
		{"region uppercase", func(in *worm.PutSignInput) { in.Region = "EU-CENTRAL-1" }},
		{"region slash injection", func(in *worm.PutSignInput) { in.Region = "eu-central-1/iam" }},
		{"region whitespace", func(in *worm.PutSignInput) { in.Region = "eu central 1" }},
		{"access key comma injection", func(in *worm.PutSignInput) { in.AccessKey = "AKIA,SignedHeaders=host" }},
		{"access key slash injection", func(in *worm.PutSignInput) { in.AccessKey = "AKIA/20261130" }},
		{"access key space", func(in *worm.PutSignInput) { in.AccessKey = "AKIA EXAMPLE" }},
		{"access key control char", func(in *worm.PutSignInput) { in.AccessKey = "AKIA\r\n" }},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			in := base()
			tc.mutate(&in)
			if _, err := worm.SignPutObject(in); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestSignPutObjectSigV4URIEncodingAndTrimmedAccessKey(t *testing.T) {
	now := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	signed, err := worm.SignPutObject(worm.PutSignInput{
		Endpoint:  "https://s3.eu-central-1.amazonaws.com",
		Bucket:    "ometsuke.worm-1",
		ObjectKey: "prefix/file name+v1(a)@host:1~ok_-.tar.gz",
		Region:    "eu-central-1",
		AccessKey: "  AKIAEXAMPLE  ",
		SecretKey: "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY",
		Payload:   []byte("payload"),
		Now:       now,
	})
	if err != nil {
		t.Fatalf("SignPutObject: %v", err)
	}
	wantURL := "https://s3.eu-central-1.amazonaws.com/ometsuke.worm-1/prefix/file%20name%2Bv1%28a%29%40host%3A1~ok_-.tar.gz"
	if signed.URL != wantURL {
		t.Fatalf("URL = %q, want %q", signed.URL, wantURL)
	}
	if !strings.HasPrefix(signed.Headers["Authorization"], "AWS4-HMAC-SHA256 Credential=AKIAEXAMPLE/20261130/eu-central-1/s3/aws4_request, ") {
		t.Fatalf("unexpected Authorization header: %q", signed.Headers["Authorization"])
	}
}
