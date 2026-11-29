package forensics_test

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/audit"
	"github.com/egeominotti/ometsuke/internal/domain/forensics"
	"github.com/egeominotti/ometsuke/internal/domain/hardening"
)

func TestBuildEvidenceBundleDeterministicAndSigned(t *testing.T) {
	now := time.Date(2026, 11, 29, 15, 0, 0, 0, time.UTC)
	seed := bytes.Repeat([]byte{0x42}, ed25519.SeedSize)
	sweep := forensics.BuildSweepReport(now, forensics.RawHostSweep{
		Hostname: "lab-node",
		Live:     true,
		Persistence: []forensics.PersistenceArtifact{
			{Category: "ld-preload", Path: "/etc/ld.so.preload", Detail: "/tmp/evil.so"},
		},
	}, 4)

	out, err := forensics.BuildEvidenceBundle(forensics.BundleInput{
		GeneratedAt: now,
		Hostname:    "lab-node",
		Sweep:       sweep,
		Hardening:   hardening.Report{Score: 75, Hardened: 9, Exposed: 3},
		AuditChain:  audit.ChainReport{Valid: true, ChainedRows: 3, HeadHash: "abcd1234"},
		SigningSeed: seed,
	})
	if err != nil {
		t.Fatalf("BuildEvidenceBundle: %v", err)
	}
	if !out.Signed || out.PublicKeyHex == "" || len(out.BundleSHA256) != 64 {
		t.Fatalf("unexpected bundle output: %+v", out)
	}

	// Unpack tar.gz and cryptographically verify MANIFEST.sha256 and Ed25519 signature.
	gr, err := gzip.NewReader(bytes.NewReader(out.Archive))
	if err != nil {
		t.Fatalf("gzip reader: %v", err)
	}
	tr := tar.NewReader(gr)
	extracted := map[string][]byte{}
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatalf("tar next: %v", err)
		}
		data, err := io.ReadAll(tr)
		if err != nil {
			t.Fatalf("tar read: %v", err)
		}
		extracted[strings.TrimPrefix(hdr.Name, "ometsuke-evidence/")] = data
	}

	manifest := extracted["MANIFEST.sha256"]
	if len(manifest) == 0 {
		t.Fatal("missing MANIFEST.sha256")
	}
	for line := range strings.SplitSeq(strings.TrimSpace(string(manifest)), "\n") {
		parts := strings.Fields(line)
		if len(parts) != 2 {
			t.Fatalf("malformed manifest line: %q", line)
		}
		sum := sha256.Sum256(extracted[parts[1]])
		if hex.EncodeToString(sum[:]) != parts[0] {
			t.Fatalf("hash mismatch for %s", parts[1])
		}
	}

	pubBytes, _ := hex.DecodeString(strings.TrimSpace(string(extracted["SIGNING_PUBLIC_KEY.hex"])))
	sigBytes, _ := hex.DecodeString(strings.TrimSpace(string(extracted["MANIFEST.sha256.sig"])))
	if !ed25519.Verify(ed25519.PublicKey(pubBytes), manifest, sigBytes) {
		t.Fatal("Ed25519 signature on MANIFEST.sha256 failed verification")
	}
}
