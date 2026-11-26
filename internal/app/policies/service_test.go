package policies_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/policies"
	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/app/port/porttest"
	"github.com/egeominotti/ometsuke/internal/domain/audit"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/health"
	"github.com/egeominotti/ometsuke/internal/domain/policy"
)

const policyText = "the operator's text"
const watchText = "the validated monitor text"
const policyName = "managed"

type rig struct {
	service *policies.Service
	schema  *porttest.PolicySchema
	store   port.UnitOfWork
	fake    *porttest.Agent
	agent   port.Agent
	conn    health.Connection
}

func newRig(t *testing.T, dir string) *rig {
	t.Helper()
	f := &rig{schema: porttest.NewPolicySchema(), store: porttest.NewStore(), fake: porttest.NewAgent()}
	f.schema.Accept(policy.Spec{Name: policyName, Text: policyText, Actions: []string{"Sigkill"},
		Hooks: []policy.HookDecl{{Section: "kprobes", Call: "example"}}}, watchText)
	f.fake.SetPolicySchema(f.schema)
	f.agent = f.fake.Connect()
	f.conn = health.Connection{Socket: "unix:///run/tetragon.sock", State: health.ConnConnected, Since: time.Unix(1700000000, 0)}
	f.service = policies.New(func() (port.Agent, error) {
		if f.agent == nil {
			return nil, errs.NotConfigured("No agent", "")
		}
		return f.agent, nil
	}, f.schema, f.store, time.Now, policies.Options{Operator: "ada", Dir: dir, Connection: func() health.Connection { return f.conn }}, nil)
	return f
}

func (f *rig) records(t *testing.T) []audit.Record {
	t.Helper()
	ctx := t.Context()
	var rows []audit.Record
	if err := f.store.Read(ctx, func(r port.Repos) (err error) { rows, err = r.Audit().Newest(ctx, 20); return err }); err != nil {
		t.Fatal(err)
	}
	slices.Reverse(rows)
	return rows
}

func (f *rig) load(t *testing.T) policy.Policy {
	t.Helper()
	name, err := f.service.Load(t.Context(), policyText, "reviewed the hooks")
	if err != nil || name != policyName {
		t.Fatalf("load = %q, %v", name, err)
	}
	p, err := f.service.Get(t.Context(), name)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestLoadPersistsOriginalAndProvesTheWatchedReadback(t *testing.T) {
	f := newRig(t, "")
	p := f.load(t)
	if p.Copy == nil || p.Copy.Spec.Text != policyText || p.Copy.LoadedAt.IsZero() || p.Status.Mode != policy.Watch || !p.Proof()[1].Done {
		t.Fatalf("policy after load = %+v, proof = %+v", p, p.Proof())
	}
	rows := f.records(t)
	if len(rows) != 1 || rows[0].Action != audit.ActPolicyLoad || rows[0].Actor != audit.Operator("ada") || rows[0].Verdict != audit.Approved {
		t.Fatalf("audit = %+v", rows)
	}
}

func TestRejectedLoadsReachNeitherTheAgentNorTheAuditLog(t *testing.T) {
	f := newRig(t, "")
	f.schema.Refuse("invalid", policy.Problem{Path: "/spec", Message: "wrong hook"})
	if _, err := f.service.Load(t.Context(), "invalid", "reason"); !errors.Is(err, errs.ErrInvalid) || !strings.Contains(err.Error(), "/spec: wrong hook") {
		t.Fatalf("invalid = %v", err)
	}
	if _, err := f.service.Load(t.Context(), policyText, ""); !errors.Is(err, errs.ErrSealRequired) {
		t.Fatalf("empty reason = %v", err)
	}
	if rows, err := f.agent.Policies(t.Context()); err != nil || len(rows) != 0 || len(f.records(t)) != 0 {
		t.Fatalf("policies = %v, %v", rows, err)
	}
}

func TestSwitchKeepsTheApprovedSealOnlyForTheBoundPolicy(t *testing.T) {
	f := newRig(t, "")
	f.load(t)
	ctx := t.Context()
	if err := f.service.Enforce(ctx, policyName, "checked", policyName); err != nil {
		t.Fatal(err)
	}
	p, err := f.service.Get(ctx, policyName)
	if err != nil || p.Status.Mode != policy.Enforce || p.Copy.Enforce == nil || !p.Proof()[4].Done {
		t.Fatalf("enforcing = %+v, %v", p, err)
	}
	if err := f.service.Watch(ctx, policyName, "return to monitoring", policyName); err != nil {
		t.Fatal(err)
	}
	p, err = f.service.Get(ctx, policyName)
	if err != nil || p.Status.Mode != policy.Watch || p.Copy.Enforce != nil {
		t.Fatalf("watching = %+v, %v", p, err)
	}
	rows := f.records(t)
	if len(rows) != 3 || rows[1].Action != audit.ActPolicyEnforce || rows[2].Action != audit.ActPolicyWatch {
		t.Fatalf("audit = %+v", rows)
	}
}

func TestAReplacementUnderTheSameNameHasNoLoadProof(t *testing.T) {
	f := newRig(t, "")
	old := f.load(t)
	ctx := t.Context()
	if err := f.agent.DeletePolicy(ctx, policyName); err != nil {
		t.Fatal(err)
	}
	if err := f.agent.AddPolicy(ctx, watchText); err != nil {
		t.Fatal(err)
	}
	p, err := f.service.Get(ctx, policyName)
	if err != nil || p.Status.ID == old.Status.ID || p.Standing() != "watching" || p.Proof()[1].Done {
		t.Fatalf("replacement = %+v, proof = %+v, %v", p, p.Proof(), err)
	}
	if err := f.service.Enforce(ctx, policyName, "checked old copy", policyName); !errors.Is(err, errs.ErrConflict) || len(f.records(t)) != 1 {
		t.Fatalf("replacement enforce = %v, audit = %+v", err, f.records(t))
	}
}

func TestARefusedSwitchDoesNotKeepTheNewSeal(t *testing.T) {
	f := newRig(t, "")
	f.load(t)
	f.fake.FailNext("ConfigureTracingPolicy", errs.Unavailable("Agent refused", "could not switch"))
	ctx := t.Context()
	if err := f.service.Enforce(ctx, policyName, "checked", policyName); !errors.Is(err, errs.ErrUnavailable) {
		t.Fatalf("enforce = %v", err)
	}
	p, err := f.service.Get(ctx, policyName)
	if err != nil || p.Status.Mode != policy.Watch || p.Copy.Enforce != nil {
		t.Fatalf("refused = %+v, %v", p, err)
	}
	rows := f.records(t)
	if len(rows) != 3 || rows[2].Action != audit.ActPolicyRefused || rows[2].Detail != audit.RefusedEnforce {
		t.Fatalf("audit = %+v", rows)
	}
}

func TestReconcileDoesNotClaimAnOldConnectionAndRestoresMissingCopyInWatch(t *testing.T) {
	f := newRig(t, "")
	f.load(t)
	ctx := t.Context()
	f.conn.Since = f.conn.Since.Add(time.Second)
	f.service.Reconcile(ctx, f.agent)
	p, err := f.service.Get(ctx, policyName)
	if err != nil || p.Status.Mode != policy.Watch || p.Proof()[1].Done {
		t.Fatalf("old connection = %+v, %v", p, err)
	}
	if err := f.agent.DeletePolicy(ctx, policyName); err != nil {
		t.Fatal(err)
	}
	f.service.Reconcile(ctx, f.agent)
	p, err = f.service.Get(ctx, policyName)
	if err != nil || p.Status.Mode != policy.Watch || !p.Proof()[1].Done {
		t.Fatalf("restored = %+v, %v", p, err)
	}
	rows := f.records(t)
	if len(rows) != 2 || rows[1].Action != audit.ActPolicyReload {
		t.Fatalf("audit = %+v", rows)
	}
}

func TestImportKeepsAValidFileWithoutLoadingIt(t *testing.T) {
	dir := t.TempDir()
	f := newRig(t, dir)
	path := filepath.Join(dir, "saved.yaml")
	if err := os.WriteFile(path, []byte(policyText), 0o600); err != nil {
		t.Fatal(err)
	}
	ctx := t.Context()
	if err := f.service.Import(ctx); err != nil {
		t.Fatal(err)
	}
	rows, err := f.service.List(ctx)
	if err != nil || len(rows) != 1 || rows[0].Status != nil || rows[0].Copy.Spec.Text != policyText || rows[0].Standing() != "unproven" {
		t.Fatalf("import = %+v, %v", rows, err)
	}
}

func TestReadsRequireAnAgent(t *testing.T) {
	f := newRig(t, "")
	f.agent = nil
	if _, err := f.service.List(context.Background()); !errors.Is(err, errs.ErrNotConfigured) {
		t.Fatalf("list = %v", err)
	}
}
