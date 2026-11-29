package firewallmap

import (
	"math"
	"path"
	"regexp"
	"strings"
)

// DNSObservation represents one domain or DNS query correlated from runtime ledger or host resolver telemetry.
type DNSObservation struct {
	Domain       string  `json:"domain"`
	Destination  string  `json:"destination"`
	Process      string  `json:"process"`
	Hits         int     `json:"hits"`
	Entropy      float64 `json:"entropy"`
	Suspicious   bool    `json:"suspicious"`
	SuspicionTag string  `json:"suspicion_tag,omitempty"`
	MITRE        string  `json:"mitre,omitempty"`
}

var (
	urlHostRe   = regexp.MustCompile(`(?:https?|wss?|ftp)://([a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?(?:\.[a-zA-Z0-9-]{1,63})+\.[a-zA-Z]{2,12})(?:[:/]|$)`)
	plainHostRe = regexp.MustCompile(`(?:^|[\s'"=@])([a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?(?:\.[a-zA-Z0-9-]{2,63})+\.[a-zA-Z]{2,12})(?:$|[\s'":,/])`)
)

var dnsCapableBins = map[string]bool{
	"dig": true, "nslookup": true, "host": true, "drill": true, "dog": true,
	"curl": true, "wget": true, "ping": true, "ping6": true,
	"nc": true, "ncat": true, "netcat": true, "socat": true,
	"ssh": true, "scp": true, "sftp": true, "rsync": true, "git": true,
	"apt": true, "apt-get": true, "pip": true, "pip3": true, "npm": true,
	"bun": true, "go": true, "docker": true, "crictl": true, "openssl": true,
}

var nonDomainTLDs = map[string]bool{
	"so": true, "conf": true, "yaml": true, "yml": true, "json": true, "jsonl": true,
	"service": true, "timer": true, "socket": true, "target": true, "slice": true,
	"scope": true, "mount": true, "gz": true, "bz2": true, "xz": true, "tar": true,
	"zip": true, "deb": true, "rpm": true, "log": true, "tmp": true, "new": true,
	"old": true, "bak": true, "pid": true, "lock": true, "db": true, "wal": true,
	"shm": true, "py": true, "go": true, "js": true, "ts": true, "sh": true,
	"out": true, "bin": true, "max": true, "min": true, "low": true, "high": true,
	"group": true, "current": true, "stat": true, "events": true, "pressure": true,
	"writeback": true, "read": true, "write": true, "close": true, "open": true,
	"txt": true, "md": true, "html": true, "css": true, "svg": true, "png": true,
}

// ExtractDNSFromCommand extracts plausible external domain names from a process execution
// without producing false positives on filesystem paths, cgroup files, or code snippets.
func ExtractDNSFromCommand(binary, blob string) []string {
	if strings.TrimSpace(blob) == "" {
		return nil
	}
	seen := map[string]struct{}{}
	add := func(raw string) {
		d := strings.TrimSuffix(strings.ToLower(strings.TrimSpace(raw)), ".")
		if d == "" || strings.HasPrefix(d, "localhost.") {
			return
		}
		parts := strings.Split(d, ".")
		if len(parts) < 2 {
			return
		}
		if nonDomainTLDs[parts[len(parts)-1]] {
			return
		}
		seen[d] = struct{}{}
	}
	for _, m := range urlHostRe.FindAllStringSubmatch(blob, -1) {
		add(m[1])
	}
	base := strings.ToLower(path.Base(binary))
	if dnsCapableBins[base] {
		for _, m := range plainHostRe.FindAllStringSubmatch(blob, -1) {
			add(m[1])
		}
	}
	out := make([]string, 0, len(seen))
	for d := range seen {
		out = append(out, d)
	}
	return out
}

// ShannonEntropy returns the Shannon entropy in bits/char of s.
func ShannonEntropy(s string) float64 {
	if len(s) == 0 {
		return 0
	}
	freq := map[rune]float64{}
	var n float64
	for _, r := range s {
		freq[r]++
		n++
	}
	var h float64
	for _, c := range freq {
		p := c / n
		h -= p * math.Log2(p)
	}
	return math.Round(h*100) / 100
}

// ClassifyDomain evaluates a domain for DNS tunneling (long/high-entropy subdomain labels) or risky TLDs.
func ClassifyDomain(domain string) (entropy float64, suspicious bool, tag, mitre string) {
	d := strings.TrimSuffix(strings.ToLower(strings.TrimSpace(domain)), ".")
	if d == "" {
		return 0, false, "", ""
	}
	labels := strings.Split(d, ".")
	left := labels[0]
	ent := ShannonEntropy(left)
	if len(left) >= 28 && ent >= 3.8 {
		return ent, true, "dns-tunneling-candidate", "T1071.004"
	}
	if len(d) >= 75 {
		return ent, true, "oversized-dns-name", "T1048.003"
	}
	if strings.HasSuffix(d, ".onion") {
		return ent, true, "tor-hidden-service", "T1090.003"
	}
	return ent, false, "", ""
}
