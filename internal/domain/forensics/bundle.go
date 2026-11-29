package forensics

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/egeominotti/ometsuke/internal/domain/audit"
	"github.com/egeominotti/ometsuke/internal/domain/hardening"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
	"github.com/egeominotti/ometsuke/internal/domain/memmap"
)

// BundleInput gathers all read-only forensic evidence to archive into a signed .tar.gz dossier.
type BundleInput struct {
	GeneratedAt   time.Time
	Hostname      string
	CaseData      any
	Entries       []ledger.Entry
	MemoryProcess *memmap.ProcessReport
	Sweep         HostSweepReport
	IOC           IOCScanResult
	Hardening     hardening.Report
	AuditChain    audit.ChainReport
	SigningSeed   []byte // Optional 32-byte Ed25519 seed; when set, MANIFEST.sha256 is signed.
}

// BundleOutput holds the compressed forensic archive and its verification metadata.
type BundleOutput struct {
	Archive      []byte
	BundleSHA256 string
	ManifestHash string
	Signed       bool
	PublicKeyHex string
	FileCount    int
}

// BuildEvidenceBundle builds a deterministic, tamper-evident .tar.gz incident dossier.
func BuildEvidenceBundle(in BundleInput) (BundleOutput, error) {
	now := in.GeneratedAt.UTC()
	if now.IsZero() {
		now = time.Now().UTC()
	}
	files := map[string][]byte{}
	putJSON := func(name string, v any) error {
		b, err := json.MarshalIndent(v, "", "  ")
		if err != nil {
			return fmt.Errorf("marshal %s: %w", name, err)
		}
		files[name] = append(b, '\n')
		return nil
	}

	if err := putJSON("dfir-sweep.json", in.Sweep); err != nil {
		return BundleOutput{}, err
	}
	if err := putJSON("ioc-scan.json", in.IOC); err != nil {
		return BundleOutput{}, err
	}
	if err := putJSON("hardening-posture.json", in.Hardening); err != nil {
		return BundleOutput{}, err
	}
	if err := putJSON("audit-chain.json", in.AuditChain); err != nil {
		return BundleOutput{}, err
	}
	if err := putJSON("entries.json", in.Entries); err != nil {
		return BundleOutput{}, err
	}
	if in.CaseData != nil {
		if err := putJSON("case.json", in.CaseData); err != nil {
			return BundleOutput{}, err
		}
	}
	if in.MemoryProcess != nil {
		if err := putJSON("process-memory.json", in.MemoryProcess); err != nil {
			return BundleOutput{}, err
		}
	}
	if err := putJSON("stix-2.1.json", buildSTIXBundle(now, in.Hostname, in.Sweep, in.IOC)); err != nil {
		return BundleOutput{}, err
	}
	if err := putJSON("sarif-2.1.0.json", buildSARIFLog(in.Hostname, in.Sweep, in.IOC)); err != nil {
		return BundleOutput{}, err
	}
	files["REPORT.md"] = []byte(buildBundleReport(now, in))

	names := make([]string, 0, len(files))
	for k := range files {
		names = append(names, k)
	}
	slices.Sort(names)

	var manifest strings.Builder
	for _, name := range names {
		sum := sha256.Sum256(files[name])
		fmt.Fprintf(&manifest, "%s  %s\n", hex.EncodeToString(sum[:]), name)
	}
	manifestBytes := []byte(manifest.String())
	manifestSum := sha256.Sum256(manifestBytes)
	files["MANIFEST.sha256"] = manifestBytes

	out := BundleOutput{ManifestHash: hex.EncodeToString(manifestSum[:])}
	if len(in.SigningSeed) == ed25519.SeedSize {
		priv := ed25519.NewKeyFromSeed(in.SigningSeed)
		pub := priv.Public().(ed25519.PublicKey)
		sig := ed25519.Sign(priv, manifestBytes)
		files["MANIFEST.sha256.sig"] = []byte(hex.EncodeToString(sig) + "\n")
		files["SIGNING_PUBLIC_KEY.hex"] = []byte(hex.EncodeToString(pub) + "\n")
		out.Signed = true
		out.PublicKeyHex = hex.EncodeToString(pub)
	}

	allNames := make([]string, 0, len(files))
	for k := range files {
		allNames = append(allNames, k)
	}
	slices.Sort(allNames)

	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	gz.ModTime = now
	gz.Name = fmt.Sprintf("ometsuke-evidence-%s.tar", sanitizeHost(in.Hostname))
	tw := tar.NewWriter(gz)
	for _, name := range allNames {
		data := files[name]
		hdr := &tar.Header{
			Name:     "ometsuke-evidence/" + name,
			Mode:     0o600,
			Size:     int64(len(data)),
			ModTime:  now,
			Typeflag: tar.TypeReg,
		}
		if err := tw.WriteHeader(hdr); err != nil {
			return BundleOutput{}, err
		}
		if _, err := tw.Write(data); err != nil {
			return BundleOutput{}, err
		}
	}
	if err := tw.Close(); err != nil {
		return BundleOutput{}, err
	}
	if err := gz.Close(); err != nil {
		return BundleOutput{}, err
	}

	archiveSum := sha256.Sum256(buf.Bytes())
	out.Archive = buf.Bytes()
	out.BundleSHA256 = hex.EncodeToString(archiveSum[:])
	out.FileCount = len(allNames)
	return out, nil
}

func sanitizeHost(h string) string {
	if h == "" {
		return "host"
	}
	var b strings.Builder
	for _, r := range h {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			b.WriteRune(r)
		}
	}
	if b.Len() == 0 {
		return "host"
	}
	return b.String()
}

func buildBundleReport(now time.Time, in BundleInput) string {
	var b strings.Builder
	totalChecks := in.Hardening.Hardened + in.Hardening.Exposed + in.Hardening.Unavailable
	fmt.Fprintf(&b, "# Ometsuke Incident Evidence Bundle\n\n")
	fmt.Fprintf(&b, "- **Host:** `%s`\n", in.Hostname)
	fmt.Fprintf(&b, "- **Generated (UTC):** `%s`\n", now.Format(time.RFC3339))
	fmt.Fprintf(&b, "- **DFIR Risk Score:** `%d/100` (`%d` findings, chain SHA-256 `%s`)\n", in.Sweep.RiskScore, in.Sweep.TotalFindings, in.Sweep.ChainHashSHA256)
	fmt.Fprintf(&b, "- **IOC Hunter Matches:** `%d` (`%d` critical, `%d` high)\n", in.IOC.TotalMatches, in.IOC.CriticalMatches, in.IOC.HighMatches)
	fmt.Fprintf(&b, "- **Hardening Score:** `%d%%` (`%d/%d` hardened)\n", in.Hardening.Score, in.Hardening.Hardened, totalChecks)
	fmt.Fprintf(&b, "- **Audit Hash Chain:** `valid=%t` (`%d` chained rows, head `%s`)\n", in.AuditChain.Valid, in.AuditChain.ChainedRows, in.AuditChain.HeadHash)
	fmt.Fprintf(&b, "- **Ledger Entries Included:** `%d`\n", len(in.Entries))
	if in.MemoryProcess != nil {
		fmt.Fprintf(&b, "- **Target PID Memory Report:** PID `%d` (`%s`, SHA-256 `%s`)\n", in.MemoryProcess.PID, in.MemoryProcess.Binary, in.MemoryProcess.ExeSHA256)
	}
	fmt.Fprintf(&b, "\nVerify file integrity with `sha256sum -c MANIFEST.sha256` inside `ometsuke-evidence/`.\n")
	return b.String()
}

func buildSTIXBundle(now time.Time, host string, sweep HostSweepReport, ioc IOCScanResult) map[string]any {
	ts := now.Format(time.RFC3339)
	objs := []map[string]any{{
		"type": "identity", "spec_version": "2.1", "id": "identity--ometsuke-sensor",
		"created": ts, "modified": ts, "name": "Ometsuke Runtime Security (" + host + ")", "identity_class": "system",
	}}
	idx := 0
	for _, p := range sweep.Persistence {
		if !p.Suspicious {
			continue
		}
		idx++
		objs = append(objs, map[string]any{
			"type": "indicator", "spec_version": "2.1", "id": fmt.Sprintf("indicator--dfir-pers-%04d", idx),
			"created": ts, "modified": ts, "name": p.Category + ": " + p.Path, "description": p.Reason,
			"pattern_type": "ometsuke", "pattern": fmt.Sprintf("[file:path = '%s']", p.Path),
			"valid_from": ts, "labels": []string{p.Severity, p.Category, p.MITRE},
		})
	}
	for _, s := range sweep.SUIDBinaries {
		if !s.Suspicious {
			continue
		}
		idx++
		objs = append(objs, map[string]any{
			"type": "indicator", "spec_version": "2.1", "id": fmt.Sprintf("indicator--dfir-suid-%04d", idx),
			"created": ts, "modified": ts, "name": "Suspicious SUID: " + s.Path, "description": s.Reason,
			"pattern_type": "ometsuke", "pattern": fmt.Sprintf("[file:path = '%s']", s.Path),
			"valid_from": ts, "labels": []string{s.Severity, "suid", s.MITRE},
		})
	}
	for i, m := range ioc.Matches {
		objs = append(objs, map[string]any{
			"type": "indicator", "spec_version": "2.1", "id": fmt.Sprintf("indicator--ioc-%04d", i+1),
			"created": ts, "modified": ts, "name": m.Title, "description": m.Evidence,
			"pattern_type": "ometsuke", "pattern": fmt.Sprintf("[x-ometsuke:indicator = '%s' AND x-ometsuke:source = '%s']", m.Indicator, m.Source),
			"valid_from": ts, "labels": []string{m.Severity, m.Kind, m.MITRE},
		})
	}
	return map[string]any{"type": "bundle", "id": "bundle--ometsuke-" + sanitizeHost(host), "objects": objs}
}

func buildSARIFLog(host string, sweep HostSweepReport, ioc IOCScanResult) map[string]any {
	results := make([]map[string]any, 0, sweep.TotalFindings+len(ioc.Matches))
	levelOf := func(sev string) string {
		if sev == "critical" || sev == "high" {
			return "error"
		}
		if sev == "medium" {
			return "warning"
		}
		return "note"
	}
	for _, p := range sweep.Persistence {
		if p.Suspicious {
			results = append(results, map[string]any{
				"ruleId": "DFIR-PERS-" + strings.ToUpper(p.Category), "level": levelOf(p.Severity),
				"message":   map[string]string{"text": p.Path + ": " + p.Reason},
				"locations": []map[string]any{{"physicalLocation": map[string]any{"artifactLocation": map[string]string{"uri": p.Path}}}},
			})
		}
	}
	for _, s := range sweep.SUIDBinaries {
		if s.Suspicious {
			results = append(results, map[string]any{
				"ruleId": "DFIR-SUID", "level": levelOf(s.Severity),
				"message":   map[string]string{"text": s.Path + ": " + s.Reason},
				"locations": []map[string]any{{"physicalLocation": map[string]any{"artifactLocation": map[string]string{"uri": s.Path}}}},
			})
		}
	}
	for _, m := range ioc.Matches {
		results = append(results, map[string]any{
			"ruleId": m.RuleID, "level": levelOf(m.Severity),
			"message":   map[string]string{"text": m.Title + " (" + m.Indicator + "): " + m.Evidence},
			"locations": []map[string]any{{"physicalLocation": map[string]any{"artifactLocation": map[string]string{"uri": m.Subject}}}},
		})
	}
	return map[string]any{
		"$schema": "https://json.schemastore.org/sarif-2.1.0.json",
		"version": "2.1.0",
		"runs": []map[string]any{{
			"tool":       map[string]any{"driver": map[string]any{"name": "Ometsuke", "informationUri": "https://github.com/egeominotti/ometsuke"}},
			"results":    results,
			"properties": map[string]any{"hostname": host},
		}},
	}
}
