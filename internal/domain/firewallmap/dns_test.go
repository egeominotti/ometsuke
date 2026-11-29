package firewallmap_test

import (
	"testing"

	"github.com/egeominotti/ometsuke/internal/domain/firewallmap"
)

func TestClassifyDomainDetectsTunnelingAndTor(t *testing.T) {
	ent, bad, tag, mitre := firewallmap.ClassifyDomain("a9f8c7b6e5d41234567890abcdef987654.exfil.example.com")
	if !bad || tag != "dns-tunneling-candidate" || mitre != "T1071.004" || ent < 3.8 {
		t.Fatalf("expected DNS tunneling flag, got ent=%v bad=%v tag=%q mitre=%q", ent, bad, tag, mitre)
	}
	_, badTor, tagTor, _ := firewallmap.ClassifyDomain("abcd1234.onion")
	if !badTor || tagTor != "tor-hidden-service" {
		t.Fatalf("expected tor flag, got bad=%v tag=%q", badTor, tagTor)
	}
	_, badNormal, _, _ := firewallmap.ClassifyDomain("api.github.com")
	if badNormal {
		t.Fatal("expected api.github.com to be clean")
	}
}

func TestExtractDNSFromCommandFiltersSystemFiles(t *testing.T) {
	if got := firewallmap.ExtractDNSFromCommand("/usr/lib/systemd/systemd", "/sys/fs/cgroup/memory.oom.group /tmp/live-bundle.tar.gz"); len(got) != 0 {
		t.Fatalf("expected 0 domains from systemd/cgroup paths, got %v", got)
	}
	if got := firewallmap.ExtractDNSFromCommand("/usr/bin/python3", "import sys; sys.stdin.read()"); len(got) != 0 {
		t.Fatalf("expected 0 domains from python snippet, got %v", got)
	}
	got := firewallmap.ExtractDNSFromCommand("/usr/bin/dig", "+short a9f8c7b6e5d41234567890abcdef987654.exfil.example.com")
	if len(got) != 1 || got[0] != "a9f8c7b6e5d41234567890abcdef987654.exfil.example.com" {
		t.Fatalf("expected tunneling domain from dig, got %v", got)
	}
	gotURL := firewallmap.ExtractDNSFromCommand("/usr/bin/python3", "urllib.request.urlopen('https://api.example.org/v1')")
	if len(gotURL) != 1 || gotURL[0] != "api.example.org" {
		t.Fatalf("expected URL host extraction, got %v", gotURL)
	}
}
