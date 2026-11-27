package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	"github.com/egeominotti/ometsuke/internal/domain/egress"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

type egressRepo struct{ tx querier }

func (r egressRepo) Targets(ctx context.Context, limit int) ([]egress.Target, error) {
	if limit < 1 {
		return nil, errs.ErrInvalid
	}
	return r.targets(ctx, "SELECT p.target FROM egress_latest l JOIN egress_profiles p ON p.rowid=l.profile_id ORDER BY l.profile_id DESC LIMIT ?", limit)
}
func (r egressRepo) Watched(ctx context.Context) ([]egress.Target, error) {
	return r.targets(ctx, "SELECT target FROM egress_profiles WHERE watched=1 ORDER BY rowid DESC")
}
func (r egressRepo) targets(ctx context.Context, q string, args ...any) ([]egress.Target, error) {
	rows, err := r.tx.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var targets []egress.Target
	for rows.Next() {
		var t egress.Target
		if err := readEgress(rows, &t); err != nil {
			return nil, err
		}
		targets = append(targets, t)
	}
	return targets, rows.Err()
}

func readEgress(s scanner, out any) error {
	var data string
	err := s.Scan(&data)
	if errors.Is(err, sql.ErrNoRows) {
		return errs.ErrNotFound
	}
	if err != nil {
		return err
	}
	return json.Unmarshal([]byte(data), out)
}
func (r egressRepo) Profile(ctx context.Context, t egress.Target) (p egress.Profile, err error) {
	if t.Generation == "" {
		err = readEgress(r.tx.QueryRowContext(ctx, "SELECT p.profile FROM egress_latest l JOIN egress_profiles p ON p.rowid=l.profile_id WHERE l.key=?", t.Key), &p)
		return
	}
	err = readEgress(r.tx.QueryRowContext(ctx, "SELECT profile FROM egress_profiles WHERE key=? AND generation=?", t.Key, t.Generation), &p)
	return
}
func (r egressRepo) Save(ctx context.Context, p egress.Profile) error {
	t, err := json.Marshal(p.Target)
	if err != nil {
		return err
	}
	data, err := json.Marshal(p)
	if err != nil {
		return err
	}
	_, err = r.tx.ExecContext(ctx, "INSERT INTO egress_profiles(key,generation,target,profile,watched) VALUES(?,?,?,?,?) ON CONFLICT(key,generation) DO UPDATE SET target=excluded.target,profile=excluded.profile,watched=excluded.watched", p.Target.Key, p.Target.Generation, string(t), string(data), p.Watched())
	return err
}
func (r egressRepo) History(ctx context.Context, t egress.Target) (h egress.History, err error) {
	err = readEgress(r.tx.QueryRowContext(ctx, "SELECT history FROM egress_profiles WHERE key=? AND generation=?", t.Key, t.Generation), &h)
	if errors.Is(err, errs.ErrNotFound) {
		err = nil
	}
	return
}
func (r egressRepo) SaveHistory(ctx context.Context, t egress.Target, h egress.History) error {
	b, err := json.Marshal(h)
	if err != nil {
		return err
	}
	res, err := r.tx.ExecContext(ctx, "UPDATE egress_profiles SET history=? WHERE key=? AND generation=?", string(b), t.Key, t.Generation)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err == nil && n == 0 {
		return errs.ErrNotFound
	}
	return err
}
func (r egressRepo) Operation(ctx context.Context, id string) (o egress.Operation, err error) {
	err = readEgress(r.tx.QueryRowContext(ctx, "SELECT operation FROM egress_operations WHERE id=?", id), &o)
	return
}
func (r egressRepo) SaveOperation(ctx context.Context, o egress.Operation) error {
	b, err := json.Marshal(o)
	if err != nil {
		return err
	}
	_, err = r.tx.ExecContext(ctx, "INSERT INTO egress_operations(id,operation) VALUES(?,?) ON CONFLICT(id) DO UPDATE SET operation=excluded.operation", o.ID, string(b))
	return err
}

func (r egressRepo) PriorDraft(ctx context.Context, t egress.Target) ([]egress.Rule, error) {
	p, err := r.Profile(ctx, egress.Target{Key: t.Key})
	if errors.Is(err, errs.ErrNotFound) && t.Kind == "docker" && t.Name != "" {
		err = readEgress(r.tx.QueryRowContext(ctx, "SELECT profile FROM egress_profiles WHERE json_extract(target, '$.Kind')=? AND json_extract(target, '$.Name')=? ORDER BY rowid DESC LIMIT 1", t.Kind, t.Name), &p)
	}
	if errors.Is(err, errs.ErrNotFound) {
		return nil, nil
	}
	return p.Rules, err
}
