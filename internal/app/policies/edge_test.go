package policies_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/audit"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/policy"
)

func TestARefusedLoadKeepsOnlyTheUnprovenCopy(t *testing.T) {
	f := newRig(t, "")
	ctx := t.Context()
	f.fake.FailNext("AddTracingPolicy", errs.Unavailable("Agent refused", "could not attach the hook"))
	if _, err := f.service.Load(ctx, policyText, "checked"); !errors.Is(err, errs.ErrUnavailable) {
		t.Fatalf("load = %v", err)
	}
	p, err := f.service.Get(ctx, policyName)
	if err != nil || p.Status != nil || p.Copy == nil || !p.Copy.LoadedAt.IsZero() {
		t.Fatalf("unproven copy = %+v, %v", p, err)
	}
	rows := f.records(t)
	if len(rows) != 2 || rows[1].Action != audit.ActPolicyRefused || rows[1].Detail != audit.RefusedLoad || rows[1].Reason != "could not attach the hook" {
		t.Fatalf("audit = %+v", rows)
	}
}

func TestAnExistingAgentPolicyCannotBeAdoptedByName(t *testing.T) {
	f := newRig(t, "")
	ctx := t.Context()
	if err := f.agent.AddPolicy(ctx, watchText); err != nil {
		t.Fatal(err)
	}
	p, err := f.service.Get(ctx, policyName)
	if err != nil || p.Copy != nil || p.Standing() != "watching" {
		t.Fatalf("observed external policy = %+v, %v", p, err)
	}
	if _, err := f.service.Load(ctx, policyText, "checked"); !errors.Is(err, errs.ErrConflict) || len(f.records(t)) != 0 {
		t.Fatalf("adoption = %v, audit = %+v", err, f.records(t))
	}
}

func TestTwoConcurrentRequestsMakeOneModeChange(t *testing.T) {
	f := newRig(t, "")
	f.load(t)
	results := make(chan error, 2)
	var workers sync.WaitGroup
	for range 2 {
		workers.Go(func() { results <- f.service.Enforce(t.Context(), policyName, "checked", policyName) })
	}
	workers.Wait()
	close(results)
	var ok, conflict int
	for err := range results {
		switch {
		case err == nil:
			ok++
		case errors.Is(err, errs.ErrConflict):
			conflict++
		default:
			t.Errorf("switch returned %v", err)
		}
	}
	if ok != 1 || conflict != 1 || len(f.records(t)) != 2 {
		t.Fatalf("successes = %d, conflicts = %d, audit = %+v", ok, conflict, f.records(t))
	}
}

type changesNoMode struct{ port.Agent }

func (changesNoMode) SetPolicyMode(context.Context, string, policy.Mode) error { return nil }

func TestAnAcknowledgedButUnchangedModeIsARefusal(t *testing.T) {
	f := newRig(t, "")
	f.load(t)
	f.agent = changesNoMode{Agent: f.agent}
	ctx := t.Context()
	if err := f.service.Enforce(ctx, policyName, "checked", policyName); !errors.Is(err, errs.ErrUnavailable) {
		t.Fatalf("switch = %v", err)
	}
	p, err := f.service.Get(ctx, policyName)
	if err != nil || p.Status.Mode != policy.Watch || p.Copy.Enforce != nil {
		t.Fatalf("read back = %+v, %v", p, err)
	}
}

func TestAReinstatedWatchRemembersTheOldSealAsHistory(t *testing.T) {
	f := newRig(t, "")
	f.load(t)
	ctx := t.Context()
	if err := f.service.Enforce(ctx, policyName, "checked", policyName); err != nil {
		t.Fatal(err)
	}
	before, err := f.service.Get(ctx, policyName)
	if err != nil || before.Copy.Enforce == nil {
		t.Fatalf("before = %+v, %v", before, err)
	}
	if err := f.agent.DeletePolicy(ctx, policyName); err != nil {
		t.Fatal(err)
	}
	f.conn.Since = f.conn.Since.Add(time.Second)
	f.service.Reconcile(ctx, f.agent)
	after, err := f.service.Get(ctx, policyName)
	if err != nil || after.Status.Mode != policy.Watch || after.Copy.Enforce != nil || after.Copy.ResetAt.IsZero() ||
		!after.Copy.ResetSealAt.Equal(before.Copy.Enforce.At) || after.Proof()[4].Done {
		t.Fatalf("after = %+v, %v", after, err)
	}
}

func TestImportSkipsSymlinksAndOversizeFiles(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "policies")
	f := newRig(t, dir)
	ctx := t.Context()
	if err := f.service.Import(ctx); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(dir)
	if err != nil || info.Mode().Perm() != 0o700 {
		t.Fatalf("directory = %v, %v", info, err)
	}
	oversize := strings.Repeat("a", policy.MaxTextBytes+1)
	f.schema.Accept(policy.Spec{Name: "oversize", Text: oversize}, "oversize monitor")
	if err := os.WriteFile(filepath.Join(dir, "large.yml"), []byte(oversize), 0o600); err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(t.TempDir(), "outside.yaml")
	if err := os.WriteFile(outside, []byte(policyText), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(dir, "alias.yaml")); err != nil {
		t.Fatal(err)
	}
	if err := f.service.Import(ctx); err != nil {
		t.Fatal(err)
	}
	rows, err := f.service.List(ctx)
	if err != nil || len(rows) != 0 {
		t.Fatalf("list = %+v, %v", rows, err)
	}
}
