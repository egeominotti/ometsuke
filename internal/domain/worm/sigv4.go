// Package worm implements pure-stdlib AWS Signature Version 4 signing and
// S3 Object Lock (COMPLIANCE / GOVERNANCE) header construction for immutable
// Ometsuke audit archives.
package worm

import (
	"crypto/hmac"
	"crypto/md5"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"time"
)

// PutSignInput holds parameters for signing an S3 Object Lock PUT request.
type PutSignInput struct {
	Endpoint      string
	Bucket        string
	ObjectKey     string
	Region        string
	AccessKey     string
	SecretKey     string
	LockMode      string // COMPLIANCE (default) or GOVERNANCE
	RetentionDays int
	Payload       []byte
	Now           time.Time
}

// SignedPut carries the target URL and signed HTTP headers for an S3 PUT.
type SignedPut struct {
	URL     string
	Headers map[string]string
}

// SignPutObject builds an AWS Signature Version 4 signed PUT request with
// S3 Object Lock headers and Content-MD5 required for immutable COMPLIANCE retention.
func SignPutObject(in PutSignInput) (SignedPut, error) {
	ep := strings.TrimRight(strings.TrimSpace(in.Endpoint), "/")
	bucket := strings.Trim(strings.TrimSpace(in.Bucket), "/")
	key := strings.TrimLeft(strings.TrimSpace(in.ObjectKey), "/")
	if ep == "" || bucket == "" || key == "" {
		return SignedPut{}, fmt.Errorf("worm s3 endpoint, bucket and object key are required")
	}
	if strings.TrimSpace(in.AccessKey) == "" || strings.TrimSpace(in.SecretKey) == "" {
		return SignedPut{}, fmt.Errorf("worm s3 access key and secret key are required")
	}
	u, err := url.Parse(ep)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return SignedPut{}, fmt.Errorf("invalid worm s3 endpoint %q", in.Endpoint)
	}
	region := strings.TrimSpace(in.Region)
	if region == "" {
		region = "us-east-1"
	}
	mode := strings.ToUpper(strings.TrimSpace(in.LockMode))
	if mode == "" {
		mode = "COMPLIANCE"
	}
	if mode != "COMPLIANCE" && mode != "GOVERNANCE" {
		return SignedPut{}, fmt.Errorf("invalid s3 object lock mode %q", in.LockMode)
	}
	days := in.RetentionDays
	if days <= 0 {
		days = 365
	}
	nowUTC := in.Now.UTC()
	if nowUTC.IsZero() {
		nowUTC = time.Now().UTC()
	}

	amzDate := nowUTC.Format("20060102T150405Z")
	dateStamp := nowUTC.Format("20060102")
	retainUntil := nowUTC.Add(time.Duration(days) * 24 * time.Hour).Format(time.RFC3339)

	shaSum := sha256.Sum256(in.Payload)
	payloadSHA := hex.EncodeToString(shaSum[:])
	md5Sum := md5.Sum(in.Payload)
	contentMD5 := base64.StdEncoding.EncodeToString(md5Sum[:])

	basePath := strings.TrimRight(u.Path, "/")
	rawPath := basePath + "/" + bucket + "/" + key
	canonicalURI := encodeS3Path(rawPath)
	targetURL := u.Scheme + "://" + u.Host + canonicalURI

	headers := map[string]string{
		"content-md5":                         contentMD5,
		"content-type":                        "application/gzip",
		"host":                                u.Host,
		"x-amz-content-sha256":                payloadSHA,
		"x-amz-date":                          amzDate,
		"x-amz-object-lock-mode":              mode,
		"x-amz-object-lock-retain-until-date": retainUntil,
	}

	keys := make([]string, 0, len(headers))
	for k := range headers {
		keys = append(keys, k)
	}
	slices.Sort(keys)

	var canonHeaders strings.Builder
	for _, k := range keys {
		canonHeaders.WriteString(k)
		canonHeaders.WriteByte(':')
		canonHeaders.WriteString(strings.TrimSpace(headers[k]))
		canonHeaders.WriteByte('\n')
	}
	signedHeaders := strings.Join(keys, ";")

	canonicalReq := strings.Join([]string{
		"PUT",
		canonicalURI,
		"",
		canonHeaders.String(),
		signedHeaders,
		payloadSHA,
	}, "\n")

	scope := fmt.Sprintf("%s/%s/s3/aws4_request", dateStamp, region)
	canonHash := sha256.Sum256([]byte(canonicalReq))
	stringToSign := strings.Join([]string{
		"AWS4-HMAC-SHA256",
		amzDate,
		scope,
		hex.EncodeToString(canonHash[:]),
	}, "\n")

	kDate := hmacSHA256([]byte("AWS4"+in.SecretKey), dateStamp)
	kRegion := hmacSHA256(kDate, region)
	kService := hmacSHA256(kRegion, "s3")
	kSigning := hmacSHA256(kService, "aws4_request")
	signature := hex.EncodeToString(hmacSHA256(kSigning, stringToSign))

	authHeader := fmt.Sprintf("AWS4-HMAC-SHA256 Credential=%s/%s, SignedHeaders=%s, Signature=%s",
		in.AccessKey, scope, signedHeaders, signature)

	outHeaders := map[string]string{
		"Authorization":                       authHeader,
		"Content-MD5":                         contentMD5,
		"Content-Type":                        "application/gzip",
		"X-Amz-Content-Sha256":                payloadSHA,
		"X-Amz-Date":                          amzDate,
		"x-amz-object-lock-mode":              mode,
		"x-amz-object-lock-retain-until-date": retainUntil,
	}
	return SignedPut{URL: targetURL, Headers: outHeaders}, nil
}

func hmacSHA256(key []byte, msg string) []byte {
	m := hmac.New(sha256.New, key)
	m.Write([]byte(msg))
	return m.Sum(nil)
}

func encodeS3Path(p string) string {
	segs := strings.Split(p, "/")
	for i, s := range segs {
		segs[i] = url.PathEscape(s)
	}
	return strings.Join(segs, "/")
}
