package e2e

import (
	"crypto/sha256"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/policyschema"
	"github.com/egeominotti/ometsuke/internal/adapter/sqlite"
	"github.com/egeominotti/ometsuke/internal/adapter/tetragon"
	"github.com/egeominotti/ometsuke/internal/adapter/tetragon/tetragontest"
	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/policy"
)

func TestTheBinaryRestoresOnlyPreviouslyLoadedPolicies(t *testing.T) {
	root, err := repoRoot()
	if err != nil {
		t.Fatal(err)
	}
	schema := policyschema.New()
	fake := tetragontest.Start(t, tetragontest.Options{PolicySchema: schema,
		Recording: filepath.Join(root, "testdata", "recordings", "lab-docker-exec.jsonl")})
	read := func(name string) []byte {
		t.Helper()
		text, err := os.ReadFile(filepath.Join(root, "testdata", "policies", name+".yaml"))
		if err != nil {
			t.Fatal(err)
		}
		return text
	}
	dir := t.TempDir()
	imports := filepath.Join(dir, "policies")
	if err := os.Mkdir(imports, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(imports, "new.yaml"), read("ometsuke-lab-enforce"), 0o600); err != nil {
		t.Fatal(err)
	}
	text := read("ometsuke-lab-watch")
	spec, problems := schema.Parse(string(text))
	if len(problems) > 0 {
		t.Fatal(problems)
	}
	hash := fmt.Sprintf("%x", sha256.Sum256(text))
	then := time.Now().Add(-time.Minute)
	copy := policy.Copy{Spec: spec, Hash: hash, AddedAt: then, CheckedAt: then, LoadedAt: then,
		Binding: policy.LoadBinding{Socket: fake.Addr(), Session: "earlier session", Namespace: "", Domain: "grpc", PolicyID: 42, Hash: hash}}
	seedKeptPolicy(t, dir, copy)
	addr := freeAddr(t)
	p := spawn(t, "-listen", addr, "-data", dir, "-tetragon", fake.Addr(), "-docker", "off")
	p.base = "http://" + addr
	p.waitReady()
	p.count(53) // Reconcile runs before opening the event stream.
	var log struct{ Rows []wireAuditRow }
	p.getJSON("/api/v1/audit", &log)
	if len(log.Rows) != 1 || log.Rows[0].Target != spec.Name || log.Rows[0].What != "Loaded 1 policy again after Tetragon restarted" {
		t.Fatalf("audit after reconnect = %+v", log.Rows)
	}
	ctx := t.Context()
	agent, err := (tetragon.Dialer{}).Dial(ctx, fake.Addr())
	if err != nil {
		t.Fatal(err)
	}
	defer agent.Close()
	rows, err := agent.Policies(ctx)
	if err != nil || len(rows) != 1 || rows[0].Name != spec.Name || rows[0].Mode != policy.WatchOnly {
		t.Fatalf("policies after reconnect = %+v, %v", rows, err)
	}
}

func seedKeptPolicy(t *testing.T, dir string, copy policy.Copy) {
	t.Helper()
	store, err := sqlite.Open(filepath.Join(dir, "ometsuke.db"), slog.Default())
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	ctx := t.Context()
	if err := store.Do(ctx, func(r port.Repos) error { return r.Policies().Put(ctx, copy) }); err != nil {
		t.Fatal(err)
	}
}
