//go:build linux

package e2e

import (
	"crypto/rand"
	"net/url"
	"os"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/shared/apitypes"
)

// Reusing a container name must never reuse even an observation attachment.
func TestLabDockerEgressReplacement(t *testing.T) {
	if os.Getenv("OMETSUKE_LAB_WORKLOAD_EGRESS") != "1" {
		t.Skip("requires a disposable Linux host and the local Debian image")
	}
	localDecisionEnv(t)
	t.Setenv("OMETSUKE_BUDGET_USD", "0")
	const socket = "unix:///var/run/docker.sock"
	const allowedPort, outsidePort = 12345, 12346
	name := "ometsuke-egress-api-" + strings.ToLower(rand.Text()[:12])
	docker := func(args ...string) string {
		t.Helper()
		return strings.TrimSpace(string(labCommand(t, "docker", append([]string{"-H", socket}, args...)...)))
	}
	create := func() string {
		t.Helper()
		return docker("run", "--pull", "never", "--network", "none", "--cap-drop", "ALL", "--read-only", "--detach", "--name", name,
			"debian:trixie-slim", "perl", "-MIO::Socket::INET", "-MIO::Select", "-e", dockerLoopbackServer, strconv.Itoa(allowedPort), strconv.Itoa(outsidePort))
	}
	data := t.TempDir()
	p := startSettingsIn(t, data, nil, "-docker", socket)
	id := create()
	var v apitypes.EgressView
	read := func(key string) {
		t.Helper()
		v = apitypes.EgressView{}
		p.getJSON("/api/v1/egress?target="+url.QueryEscape(key), &v)
	}
	key := "docker:" + id
	// The daemon stays up until the disappeared binding has been retired.
	t.Cleanup(func() {
		if id != "" {
			docker("rm", "-f", id)
		}
	})
	connect := func(port int) string {
		t.Helper()
		return docker("exec", id, "perl", "-MSocket", "-e", dockerLoopbackConnect, strconv.Itoa(port))
	}
	waitListening := func() {
		t.Helper()
		labWait(t, "the private container's two listeners", 5*time.Second, func() bool {
			return connect(allowedPort) == "0" && connect(outsidePort) == "0"
		})
	}
	waitListening()
	read(key)
	if v.Target == nil || !v.Target.Enforceable {
		t.Fatalf("missing dedicated Docker identity: %+v", v.Target)
	}
	gen := v.Target.Generation
	change := func(action string) {
		t.Helper()
		body := map[string]any{"key": key, "generation": gen, "revision": v.Revision, "operation_id": rand.Text(), "action": action, "reason": "Test this disposable container's observed destinations."}
		if action == "save" {
			body["rules"] = []map[string]any{{"address": "127.0.0.1", "port": allowedPort}}
		}
		if code, response := putJSON(t, p, "/api/v1/egress", body, true); code != 200 {
			t.Fatalf("%s HTTP %d: %s", action, code, response)
		}
		read(key)
	}
	change("save")
	change("observe")
	waitListening()
	labWait(t, "both container destinations in observation", 12*time.Second, func() bool {
		read(key)
		return v.Preview.Allowed >= 1 && v.Preview.Outside >= 1 && v.Coverage == "complete"
	})
	if os.Getenv("OMETSUKE_LAB_ALLOW_EGRESS_ENFORCE") == "private-loopback-container" {
		change("trial")
		if v.Status.Mode != "trial" || v.Status.Revision != v.PolicyRevision {
			t.Fatalf("unexpected Docker trial state: %+v", v.Status)
		}
		if got := connect(allowedPort); got != "0" {
			t.Fatalf("Docker allowed connection returned errno %s", got)
		}
		if got := connect(outsidePort); got != strconv.Itoa(int(syscall.EPERM)) {
			t.Fatalf("Docker outside connection returned errno %s, want EPERM", got)
		}
		labWait(t, "the Docker refusal at the reviewed revision", 12*time.Second, func() bool {
			read(key)
			for _, dst := range v.Destinations {
				if dst.Port == outsidePort && dst.Address == "127.0.0.1" && slices.ContainsFunc(dst.Attempts, func(a apitypes.EgressAttempt) bool {
					return a.Verdict == "denied" && a.Count > 0 && a.Revision == v.PolicyRevision
				}) {
					return true
				}
			}
			return false
		})
		change("restore")
		waitListening()
		t.Log("The Docker client reached its allowed port, received EPERM on its other listening port, and reached both again after restore.")
	}
	docker("rm", "-f", id)
	id = ""
	id = create()
	waitListening()
	newKey := "docker:" + id
	read(newKey)
	if v.Target == nil || v.Target.Generation == gen || v.Status.Mode != "inactive" || v.ObservedSince != nil || len(v.Rules) != 1 || int(v.Rules[0].Port) != allowedPort {
		t.Fatalf("replacement inherited unexpected state: target=%+v status=%+v observed=%v rules=%v", v.Target, v.Status, v.ObservedSince, v.Rules)
	}
	read(key)
	if !v.ReadOnly || v.DataSource == nil || *v.DataSource != apitypes.EgressDataSourceStored || v.Preview.Allowed < 1 {
		t.Fatal("prior generation lost its read-only evidence")
	}
	labWait(t, "retirement of the original owned attachment", 12*time.Second, func() bool {
		var audit apitypes.Audit
		p.getJSON("/api/v1/audit", &audit)
		return slices.ContainsFunc(audit.Rows, func(row apitypes.AuditRow) bool {
			return row.Verdict == "machine" && row.Target == key && strings.Contains(row.What, "retire generation="+gen)
		})
	})
}

// The private network namespace contains only loopback. Each connection probe
// reports its own syscall result so a closed port cannot masquerade as a deny.
const dockerLoopbackConnect = `
socket(my $client, PF_INET, SOCK_STREAM, 0) or die "socket: $!";
my $peer = sockaddr_in($ARGV[0], inet_aton("127.0.0.1"));
print connect($client, $peer) ? 0 : 0 + $!;
`

const dockerLoopbackServer = `
alarm 180;
my $listeners = IO::Select->new;
for my $port (@ARGV) {
    my $socket = IO::Socket::INET->new(LocalAddr => "127.0.0.1", LocalPort => $port, Proto => "tcp", Listen => 8) or die "listen: $!";
    $listeners->add($socket);
}
while (1) {
    for my $socket ($listeners->can_read) {
        my $client = $socket->accept or die "accept: $!";
        close $client;
    }
}
`
