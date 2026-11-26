package tetragontest_test

import (
	"os"
	"path/filepath"
	"testing"

	api "github.com/cilium/tetragon/api/v1/tetragon"
	"github.com/egeominotti/ometsuke/internal/adapter/tetragon/tetragontest"
	"github.com/egeominotti/ometsuke/internal/integration/policytest"
)

func TestPreloadPoliciesInWatchBeforeServing(t *testing.T) {
	dir := t.TempDir()
	name := "ometsuke-lab-enforce"
	text, err := os.ReadFile(filepath.Join("../../../../testdata/policies", name+".yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "fixture.yaml"), text, 0600); err != nil {
		t.Fatal(err)
	}
	s := tetragontest.Start(t, tetragontest.Options{PoliciesDir: dir, PolicySchema: policytest.Schema()})
	got, err := client(t, s).ListTracingPolicies(call(t), &api.ListTracingPoliciesRequest{})
	if err != nil || len(got.GetPolicies()) != 1 {
		t.Fatalf("preloaded policy count: %d, %v", len(got.GetPolicies()), err)
	}
	p := got.GetPolicies()[0]
	if p.GetName() != name || p.GetMode() != api.TracingPolicyMode_TP_MODE_MONITOR {
		t.Fatalf("unexpected initial policy: %s %s", p.GetName(), p.GetMode())
	}
	if err := os.WriteFile(filepath.Join(dir, "invalid.yaml"), []byte("kind: Wrong"), 0600); err != nil {
		t.Fatal(err)
	}
	sock := filepath.Join(t.TempDir(), "refused.sock")
	bad, err := tetragontest.Serve(t.Context(), sock, tetragontest.Options{PoliciesDir: dir, PolicySchema: policytest.Schema()})
	if err == nil {
		bad.Stop()
		t.Fatal("invalid fixture accepted")
	}
	if _, err := os.Lstat(sock); !os.IsNotExist(err) {
		t.Fatal("invalid fixture opened a socket")
	}
}
