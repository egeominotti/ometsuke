package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/md5"
	"encoding/base64"
	"encoding/hex"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
)

type wormObjectReceipt struct {
	Key         string    `json:"key"`
	Bytes       int       `json:"bytes"`
	LockMode    string    `json:"lock_mode"`
	RetainUntil string    `json:"retain_until"`
	ETag        string    `json:"etag"`
	StoredAt    time.Time `json:"stored_at"`
}

// registerS3WORMReceiver mounts a local S3 Object Lock COMPLIANCE simulator at /_worm/
// inside the isolated compose lab, validating AWS SigV4 headers, Content-MD5, archive
// integrity (worm-manifest.json + manifest.sig.json), and immutability (403 on overwrite).
func registerS3WORMReceiver(mux *http.ServeMux) {
	var (
		mu      sync.Mutex
		objects = map[string]wormObjectReceipt{}
	)

	mux.HandleFunc("GET /_worm/objects", func(w http.ResponseWriter, _ *http.Request) {
		mu.Lock()
		list := make([]wormObjectReceipt, 0, len(objects))
		for _, v := range objects {
			list = append(list, v)
		}
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_ = writeJSON(w, map[string]any{"count": len(list), "objects": list})
	})

	mux.HandleFunc("PUT /_worm/", func(w http.ResponseWriter, r *http.Request) {
		key := strings.TrimPrefix(r.URL.Path, "/_worm/")
		auth := r.Header.Get("Authorization")
		mode := r.Header.Get("x-amz-object-lock-mode")
		retain := r.Header.Get("x-amz-object-lock-retain-until-date")
		wantMD5 := r.Header.Get("Content-MD5")
		if !strings.HasPrefix(auth, "AWS4-HMAC-SHA256 ") || mode != "COMPLIANCE" || retain == "" || wantMD5 == "" {
			http.Error(w, "missing required SigV4 or S3 Object Lock COMPLIANCE headers", http.StatusBadRequest)
			return
		}
		body, err := io.ReadAll(io.LimitReader(r.Body, 32<<20))
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		sum := md5.Sum(body)
		if base64.StdEncoding.EncodeToString(sum[:]) != wantMD5 {
			http.Error(w, "Content-MD5 digest mismatch", http.StatusBadRequest)
			return
		}
		gz, err := gzip.NewReader(bytes.NewReader(body))
		if err != nil {
			http.Error(w, "invalid gzip archive", http.StatusBadRequest)
			return
		}
		defer gz.Close()
		tr := tar.NewReader(gz)
		seen := map[string]bool{}
		for {
			hdr, err := tr.Next()
			if err == io.EOF {
				break
			}
			if err != nil {
				http.Error(w, "invalid tar archive", http.StatusBadRequest)
				return
			}
			seen[hdr.Name] = true
		}
		if !seen["worm-manifest.json"] || !seen["manifest.sig.json"] {
			http.Error(w, "missing WORM manifest or Ed25519 signature", http.StatusBadRequest)
			return
		}
		etag := hex.EncodeToString(sum[:])
		mu.Lock()
		if _, exists := objects[key]; exists {
			mu.Unlock()
			http.Error(w, "AccessDenied: S3 Object Lock COMPLIANCE forbids overwriting immutable object", http.StatusForbidden)
			return
		}
		objects[key] = wormObjectReceipt{
			Key:         key,
			Bytes:       len(body),
			LockMode:    mode,
			RetainUntil: retain,
			ETag:        etag,
			StoredAt:    time.Now().UTC(),
		}
		mu.Unlock()
		w.Header().Set("ETag", `"`+etag+`"`)
		w.WriteHeader(http.StatusOK)
	})
}
