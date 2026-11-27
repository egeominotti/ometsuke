package porttest

import (
	"cmp"
	"context"
	"fmt"
	"iter"
	"slices"

	"github.com/egeominotti/ometsuke/internal/domain/audit"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
)

// auditLog is the fake's port.AuditLog: a slice in the order appended, so
// by rising ID, that only ever grows.
type auditLog repos

func (l auditLog) Append(_ context.Context, r audit.Record) (audit.Record, error) {
	if l.readOnly {
		return audit.Record{}, errReadOnly
	}
	if err := r.Check(); err != nil {
		return audit.Record{}, err
	}
	r.ID = 1
	if n := len(l.d.audit); n > 0 {
		r.ID = l.d.audit[n-1].ID + 1
	}
	// Each Do works on a clone, so appending never reaches a state a Read
	// holds.
	l.d.audit = append(l.d.audit, r)
	return r, nil
}

func (l auditLog) Newest(_ context.Context, limit int) ([]audit.Record, error) {
	if limit < 1 {
		return nil, fmt.Errorf("%w: limit %d is below 1", errs.ErrInvalid, limit)
	}
	out := l.oldestFirst()
	slices.Reverse(out)
	return out[:min(limit, len(out))], nil
}

func (l auditLog) LastID(context.Context) (int64, error) {
	if len(l.d.audit) == 0 {
		return 0, nil
	}
	return l.d.audit[len(l.d.audit)-1].ID, nil
}

func (l auditLog) ExportPage(_ context.Context, through int64, after *audit.Record, limit int) ([]audit.Record, error) {
	if limit < 1 {
		return nil, fmt.Errorf("%w: limit %d is below 1", errs.ErrInvalid, limit)
	}
	var out []audit.Record
	for _, record := range l.oldestFirst() {
		if record.ID > through || (after != nil && compareAudit(record, *after) <= 0) {
			continue
		}
		out = append(out, record)
		if len(out) == limit {
			break
		}
	}
	return out, nil
}

func (l auditLog) All(context.Context) iter.Seq2[audit.Record, error] {
	records := l.oldestFirst()
	return func(yield func(audit.Record, error) bool) {
		for _, r := range records {
			if !yield(r, nil) {
				return
			}
		}
	}
}

// oldestFirst is a copy of the records by (At, ID).
func (l auditLog) oldestFirst() []audit.Record {
	out := slices.Clone(l.d.audit)
	slices.SortFunc(out, compareAudit)
	return out
}

func compareAudit(a, b audit.Record) int {
	return cmp.Or(a.At.Compare(b.At), cmp.Compare(a.ID, b.ID))
}
