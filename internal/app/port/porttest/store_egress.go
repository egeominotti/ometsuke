package porttest

import (
	"context"
	"encoding/json"
	"slices"

	"github.com/egeominotti/ometsuke/internal/domain/egress"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

type egressRepo repos

func (r egressRepo) get(key string, dst any) error {
	buf, ok := r.d.egress[key]
	if !ok {
		return errs.ErrNotFound
	}
	return json.Unmarshal(buf, dst)
}
func (r egressRepo) put(key string, value any) error {
	if r.readOnly {
		return errReadOnly
	}
	buf, err := json.Marshal(value)
	if err == nil {
		r.d.egress[key] = buf
	}
	return err
}
func bindingKey(t egress.Target) string { return t.Key + "\x00" + t.Generation }
func (r egressRepo) all() ([]egress.Target, error) {
	out := make([]egress.Target, 0, len(r.d.bindings))
	for _, key := range slices.Backward(r.d.bindings) {
		var t egress.Target
		if err := r.get("target:"+key, &t); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, nil
}
func (r egressRepo) Profile(_ context.Context, t egress.Target) (p egress.Profile, err error) {
	if t.Generation == "" {
		all, err := r.all()
		if err != nil {
			return p, err
		}
		for _, candidate := range all {
			if candidate.Key == t.Key {
				return r.Profile(context.Background(), candidate)
			}
		}
		return p, errs.ErrNotFound
	}
	err = r.get("profile:"+bindingKey(t), &p)
	return
}
func (r egressRepo) Save(_ context.Context, p egress.Profile) error {
	k := bindingKey(p.Target)
	if err := r.put("profile:"+k, p); err != nil {
		return err
	}
	if _, ok := r.d.egress["target:"+k]; !ok {
		r.d.bindings = append(r.d.bindings, k)
	}
	return r.put("target:"+k, p.Target)
}
func (r egressRepo) History(_ context.Context, t egress.Target) (h egress.History, err error) {
	err = r.get("history:"+bindingKey(t), &h)
	if err == errs.ErrNotFound {
		err = nil
	}
	return
}
func (r egressRepo) SaveHistory(_ context.Context, t egress.Target, h egress.History) error {
	return r.put("history:"+bindingKey(t), h)
}
func (r egressRepo) Operation(_ context.Context, id string) (o egress.Operation, err error) {
	err = r.get("op:"+id, &o)
	return
}
func (r egressRepo) SaveOperation(_ context.Context, o egress.Operation) error {
	return r.put("op:"+o.ID, o)
}

func (r egressRepo) Watched(ctx context.Context) ([]egress.Target, error) {
	targets, err := r.all()
	if err != nil {
		return nil, err
	}
	var out []egress.Target
	for _, t := range targets {
		p, err := r.Profile(ctx, t)
		if err != nil {
			return nil, err
		}
		if p.Watched() {
			out = append(out, t)
		}
	}
	return out, nil
}

func (r egressRepo) Targets(_ context.Context, limit int) ([]egress.Target, error) {
	if limit < 1 {
		return nil, errs.ErrInvalid
	}
	targets, err := r.all()
	if err != nil {
		return nil, err
	}
	var out []egress.Target
	seen := map[string]bool{}
	for _, t := range targets {
		if !seen[t.Key] {
			out = append(out, t)
			seen[t.Key] = true
		}
		if len(out) == limit {
			break
		}
	}
	return out, nil
}
func (r egressRepo) PriorDraft(ctx context.Context, t egress.Target) ([]egress.Rule, error) {
	p, err := r.Profile(ctx, egress.Target{Key: t.Key})
	if err == nil {
		return p.Rules, nil
	}
	if err != errs.ErrNotFound {
		return nil, err
	}
	if t.Kind != "docker" || t.Name == "" {
		return nil, nil
	}
	all, err := r.all()
	if err != nil {
		return nil, err
	}
	for _, old := range all {
		if old.Kind == t.Kind && old.Name == t.Name {
			p, err := r.Profile(ctx, old)
			return p.Rules, err
		}
	}
	return nil, nil
}
