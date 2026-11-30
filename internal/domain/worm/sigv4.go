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
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"
)

var (
	bucketRe = regexp.MustCompile(`^[a-z0-9][a-z0-9.-]{1,61}[a-z0-9]$`)
	regionRe = regexp.MustCompile(`^[a-z0-9-]+$`)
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
	u, err := validateEndpoint(in.Endpoint)
	if err != nil {
		return SignedPut{}, err
	}
	bucket, err := validateBucket(in.Bucket)
	if err != nil {
		return SignedPut{}, err
	}
	key, err := validateObjectKey(in.ObjectKey)
	if err != nil {
		return SignedPut{}, err
	}
	region, err := validateRegion(in.Region)
	if err != nil {
		return SignedPut{}, err
	}
	accessKey, err := validateAccessKey(in.AccessKey)
	if err != nil {
		return SignedPut{}, err
	}
	if strings.TrimSpace(in.SecretKey) == "" {
		return SignedPut{}, fmt.Errorf("worm s3 access key and secret key are required")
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
	if days > 36500 {
		return SignedPut{}, fmt.Errorf("worm retention days %d exceeds maximum 36500", days)
	}
	nowUTC := in.Now.UTC()
	if nowUTC.IsZero() {
		nowUTC = time.Now().UTC()
	}

	amzDate := nowUTC.Format("20060102T150405Z")
	dateStamp := nowUTC.Format("20060102")
	retainUntil := nowUTC.AddDate(0, 0, days).Format(time.RFC3339)

	shaSum := sha256.Sum256(in.Payload)
	payloadSHA := hex.EncodeToString(shaSum[:])
	md5Sum := md5.Sum(in.Payload)
	contentMD5 := base64.StdEncoding.EncodeToString(md5Sum[:])

	canonHost := canonicalHost(u)
	basePath := strings.TrimRight(u.Path, "/")
	rawPath := basePath + "/" + bucket + "/" + key
	canonicalURI := encodeS3Path(rawPath)
	targetURL := u.Scheme + "://" + canonHost + canonicalURI

	headers := map[string]string{
		"content-md5":                         contentMD5,
		"content-type":                        "application/gzip",
		"host":                                canonHost,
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
		accessKey, scope, signedHeaders, signature)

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

func validateEndpoint(raw string) (*url.URL, error) {
	ep := strings.TrimSpace(raw)
	if ep == "" {
		return nil, fmt.Errorf("worm s3 endpoint, bucket and object key are required")
	}
	u, err := url.Parse(ep)
	if err != nil || u.Host == "" || u.Hostname() == "" || strings.HasSuffix(u.Host, ":") || (u.Scheme != "http" && u.Scheme != "https") || u.Opaque != "" {
		return nil, fmt.Errorf("invalid worm s3 endpoint")
	}
	if u.User != nil {
		return nil, fmt.Errorf("worm s3 endpoint must not contain userinfo")
	}
	if u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || strings.Contains(ep, "#") {
		return nil, fmt.Errorf("worm s3 endpoint must not contain query or fragment")
	}
	for seg := range strings.SplitSeq(u.Path, "/") {
		if seg == ".." {
			return nil, fmt.Errorf("worm s3 endpoint path must not contain traversal segments")
		}
	}
	return u, nil
}

func canonicalHost(u *url.URL) string {
	p := u.Port()
	if (u.Scheme == "https" && p == "443") || (u.Scheme == "http" && p == "80") {
		h := u.Hostname()
		if strings.Contains(h, ":") {
			return "[" + h + "]"
		}
		return h
	}
	return u.Host
}

func validateBucket(raw string) (string, error) {
	bucket := strings.TrimSpace(raw)
	if bucket == "" {
		return "", fmt.Errorf("worm s3 endpoint, bucket and object key are required")
	}
	if !bucketRe.MatchString(bucket) || strings.Contains(bucket, "..") {
		return "", fmt.Errorf("invalid worm s3 bucket %q", bucket)
	}
	return bucket, nil
}

func validateObjectKey(raw string) (string, error) {
	for _, r := range raw {
		if r < 0x20 || r == 0x7f || r == '?' || r == '#' {
			return "", fmt.Errorf("invalid worm s3 object key")
		}
	}
	key := strings.TrimLeft(strings.TrimSpace(raw), "/")
	if key == "" {
		return "", fmt.Errorf("worm s3 endpoint, bucket and object key are required")
	}
	for seg := range strings.SplitSeq(key, "/") {
		if seg == ".." || seg == "." {
			return "", fmt.Errorf("worm s3 object key must not contain traversal segments")
		}
	}
	return key, nil
}

func validateRegion(raw string) (string, error) {
	region := strings.TrimSpace(raw)
	if region == "" {
		return "us-east-1", nil
	}
	if !regionRe.MatchString(region) {
		return "", fmt.Errorf("invalid worm s3 region %q", region)
	}
	return region, nil
}

func validateAccessKey(raw string) (string, error) {
	for _, r := range raw {
		if r < 0x20 || r == 0x7f {
			return "", fmt.Errorf("invalid worm s3 access key")
		}
	}
	ak := strings.TrimSpace(raw)
	if ak == "" {
		return "", fmt.Errorf("worm s3 access key and secret key are required")
	}
	for _, r := range ak {
		if unicode.IsSpace(r) || r == ',' || r == '/' {
			return "", fmt.Errorf("invalid worm s3 access key")
		}
	}
	return ak, nil
}

func hmacSHA256(key []byte, msg string) []byte {
	m := hmac.New(sha256.New, key)
	m.Write([]byte(msg))
	return m.Sum(nil)
}

func encodeS3Path(p string) string {
	const upperHex = "0123456789ABCDEF"
	var b strings.Builder
	b.Grow(len(p))
	for i := range len(p) {
		c := p[i]
		if isSigV4Unreserved(c) || c == '/' {
			b.WriteByte(c)
			continue
		}
		b.WriteByte('%')
		b.WriteByte(upperHex[c>>4])
		b.WriteByte(upperHex[c&0x0F])
	}
	return b.String()
}

func isSigV4Unreserved(c byte) bool {
	return (c >= 'A' && c <= 'Z') ||
		(c >= 'a' && c <= 'z') ||
		(c >= '0' && c <= '9') ||
		c == '-' || c == '_' || c == '.' || c == '~'
}
