package porttest

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/audit"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/policy"
)

func policyCopiesRoundTrip(t *testing.T, u port.UnitOfWork) {
	ctx := context.Background()
	at := time.Unix(10, 4).UTC()
	seal, err := audit.NewSeal(audit.Operator("ada"), at, audit.Approved, "reviewed", "reviewed")
	if err != nil {
		t.Fatal(err)
	}
	p := policy.Copy{
		Spec: policy.Spec{Name: "beta", Text: "text", Description: "description", Hooks: []policy.HookDecl{{Section: "kprobes", Call: "call"}}, Actions: []string{"Post"}, Lines: 4},
		Hash: "hash", AddedAt: at, CheckedAt: at, LoadedAt: at, Enforce: &seal, Problems: []policy.Problem{{Path: "/spec", Message: "sample"}},
		Binding: policy.LoadBinding{Socket: "unix:///run/tetragon.sock", Session: "test-session", PolicyID: 1, Domain: "grpc", Hash: "hash"},
	}
	repoRead := func(fn func(port.PolicyRepository) error) error {
		return u.Read(ctx, func(r port.Repos) error { return fn(r.Policies()) })
	}
	if err := repoRead(func(repo port.PolicyRepository) error { _, err := repo.Get(ctx, "absent"); return err }); !errors.Is(err, errs.ErrNotFound) {
		t.Fatalf("missing = %v", err)
	}
	do(t, u, func(ctx context.Context, r port.Repos) error {
		if err := r.Policies().Put(ctx, p); err != nil {
			return err
		}
		return r.Policies().Put(ctx, policy.Copy{Spec: policy.Spec{Name: "alpha"}})
	})
	if err := repoRead(func(repo port.PolicyRepository) error {
		got, err := repo.Get(ctx, "beta")
		if err != nil {
			return err
		}
		if !reflect.DeepEqual(got, p) {
			t.Errorf("copy = %+v; seal = %+v", got, got.Enforce)
		}
		got.Spec.Actions[0] = "changed by caller"
		got.Enforce.Source = audit.Written
		all, err := repo.List(ctx)
		if err != nil {
			return err
		}
		if len(all) != 2 || all[0].Spec.Name != "alpha" || !reflect.DeepEqual(all[1], p) || all[1].Spec.Actions[0] != "Post" || all[1].Enforce.Source != audit.DraftAccepted {
			t.Fatalf("list = %+v", all)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	p.Spec.Text = "updated"
	p.Enforce = nil
	p.ResetAt = at
	p.ResetSealAt = at.Add(-time.Second)
	p.LoadedAt = time.Time{}
	p.Binding = policy.LoadBinding{}
	do(t, u, func(ctx context.Context, r port.Repos) error { return r.Policies().Put(ctx, p) })
	if err := repoRead(func(repo port.PolicyRepository) error {
		got, err := repo.Get(ctx, "beta")
		if !reflect.DeepEqual(got, p) {
			t.Errorf("replaced = %+v", got)
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if err := repoRead(func(repo port.PolicyRepository) error { return repo.Put(ctx, p) }); err == nil {
		t.Error("wrote copy in read-only transaction")
	}
}
