package fleethttp

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"sync"
)

type cachedBinHash struct {
	size   int64
	modNS  int64
	digest string
}

var (
	binHashMu    sync.Mutex
	binHashCache = map[string]cachedBinHash{}
)

func cachedFileSHA256(path string, f *os.File, info os.FileInfo) (string, error) {
	modNS := info.ModTime().UnixNano()
	binHashMu.Lock()
	if hit, ok := binHashCache[path]; ok && hit.size == info.Size() && hit.modNS == modNS {
		binHashMu.Unlock()
		return hit.digest, nil
	}
	binHashMu.Unlock()
	hasher := sha256.New()
	if _, err := io.Copy(hasher, f); err != nil {
		return "", err
	}
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return "", err
	}
	digest := hex.EncodeToString(hasher.Sum(nil))
	binHashMu.Lock()
	binHashCache[path] = cachedBinHash{size: info.Size(), modNS: modNS, digest: digest}
	binHashMu.Unlock()
	return digest, nil
}
