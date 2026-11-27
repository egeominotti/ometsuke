package workload

import (
	"strings"
	"testing"
)

func TestDockerMembershipRequiresTheExactRuntimeID(t *testing.T) {
	id := strings.Repeat("a", 64)
	for _, row := range []struct {
		membership string
		ok         bool
	}{
		{"/system.slice/docker-" + id + ".scope", true}, {"/docker/" + id, true},
		{"/system.slice/docker-" + id[:31] + ".scope", false}, {"/system.slice", false},
		{"/system.slice/docker-" + id + ".scope/other", false},
		{"/docker/" + strings.Repeat("b", 64), false},
	} {
		if got := dedicatedDockerCgroup(row.membership, id); got != row.ok {
			t.Errorf("%s: matched=%t", row.membership, got)
		}
	}
}

func TestGuardMustRunFirstAndInspectTheCorrectTarget(t *testing.T) {
	const exe = "/usr/local/bin/ometsuke"
	expected := []string{exe, "egress-prepare", "-data", "/var/lib/ometsuke", "-target", "systemd:backup.service"}
	good := condition{Path: exe, Arguments: expected, Flags: []string{"privileged"}}
	if !hasGuard([]condition{good}, exe, "/var/lib/ometsuke", "systemd:backup.service") {
		t.Fatal("expected the root guard for this unit to match")
	}
	for _, c := range [][]condition{{}, {{Path: "/bin/true"}, good}, {{Path: exe, Arguments: expected, Flags: []string{"ignore-failure", "privileged"}}}, {{Path: exe, Arguments: expected[:3], Flags: good.Flags}}} {
		if hasGuard(c, exe, "/var/lib/ometsuke", "systemd:backup.service") {
			t.Fatalf("accepted unverified guard: %#v", c)
		}
	}
}
