package defense_test

import (
	"strings"
	"testing"

	"github.com/egeominotti/ometsuke/internal/domain/defense"
)

func TestDelegatedDirectoryMatchesOnlyItsDescendants(t *testing.T) {
	for _, scope := range []string{"/", "/usr", "/tmp/", "/tmp/../usr", "relative", "/tmp/cache\n", "/tmp/" + strings.Repeat("x", 255)} {
		if defense.ValidScope(scope) {
			t.Errorf("invalid scope accepted: %q", scope)
		}
	}
	for _, root := range []string{"/tmp", "/var/tmp/app", "/dev/shm/example"} {
		if !defense.ValidScope(root) || !defense.InScope(root, root+"/sub/client") || defense.InScope(root, root+"/../other/client") || defense.InScope(root, root+"-other/client") || defense.InScope(root, root) {
			t.Fatal("directory delegation crossed its boundary")
		}
	}
}

func TestAutonomousPoliciesHaveOneBoundedActionAndQuotedSelectors(t *testing.T) {
	const target = "/tmp/exam\"ple/client"
	obs, err := defense.Observer("example", "/tmp/exam\"ple")
	if err != nil || !strings.Contains(obs, `values: ["/tmp/exam\"ple/"]`) || !strings.Contains(obs, "action: Post") || strings.Contains(obs, "Override") {
		t.Fatal("observer must only post inside its selected directory")
	}
	for _, active := range []bool{false, true} {
		text, err := defense.SocketPolicy("example", target, active)
		if err != nil || !strings.Contains(text, `values: ["/tmp/exam\"ple/client"]`) || !strings.Contains(text, "operator: In") || strings.Count(text, "action: Override") != 1 || strings.Contains(text, "Sigkill") {
			t.Fatal("response must have one exact socket override")
		}
		if strings.Contains(text, "value: enforce") != active {
			t.Fatal("wrong kernel mode")
		}
	}
	if _, err := defense.SocketPolicy("bad\nname", target, true); err == nil {
		t.Fatal("invalid policy name accepted")
	}
	if _, err := defense.SocketPolicy("example", "/usr/bin/python", true); err == nil {
		t.Fatal("out-of-scope executable accepted")
	}
}
