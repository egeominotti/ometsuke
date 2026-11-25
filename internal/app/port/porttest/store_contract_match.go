package porttest

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/errs"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

// containersMatch checks Match: IDs from entries, processes and containers
// alike, by prefix in either direction, in ID order, bounded by limit.
func containersMatch(t *testing.T, u port.UnitOfWork) {
	const (
		full     = ledger.ContainerID("79468db89ca1f24eedc282e9a74ba9342ccc977f9f6a867393ba020b956195d1")
		fromProc = ledger.ContainerID("79468db89ca1f24eedc282e9a74ba93")         // a process
		twin     = ledger.ContainerID("79468db89ca1ffffffffffffffffffff")        // a stored container, same 12
		onlyLog  = ledger.ContainerID("4b7e19c03fa2d6815e0c9a7b3d2f1e6")         // an entry alone, as before migration 3
		short    = ledger.ContainerID("4b7e19c03fa")                             // 11 characters: never a prefix match
		other    = ledger.ContainerID("79468db89ca2000000000000000000000000000") // differs at 12
	)
	do(t, u, func(ctx context.Context, r port.Repos) error {
		if _, err := r.Entries().Add(ctx, MakeEntry(t, Spec{Kind: ledger.KindKprobe, Exec: "l", Container: onlyLog, Hook: "h", At: epoch})); err != nil {
			return err
		}
		if err := r.Processes().Upsert(ctx, []ledger.Process{
			{ExecID: "p", Container: fromProc}, {ExecID: "q", Container: short}, {ExecID: "h"},
		}); err != nil {
			return err
		}
		for _, id := range []ledger.ContainerID{twin, other} {
			if err := r.Containers().Put(ctx, ledger.Container{ID: id}); err != nil {
				return err
			}
		}
		return nil
	})
	for _, c := range []struct {
		ref   ledger.ContainerID
		limit int
		want  []ledger.ContainerID
	}{
		{full, 10, []ledger.ContainerID{fromProc}},
		{fromProc, 10, []ledger.ContainerID{fromProc}},
		{full[:12], 10, []ledger.ContainerID{fromProc, twin}},
		{full[:12], 1, []ledger.ContainerID{fromProc}},
		{onlyLog[:12], 10, []ledger.ContainerID{onlyLog}},
		{onlyLog + "0", 10, []ledger.ContainerID{onlyLog}},
		{"4b7e19c03fa0", 10, nil},
		{"0123456789ab", 10, nil},
	} {
		do(t, u, func(ctx context.Context, r port.Repos) error {
			got, err := r.Containers().Match(ctx, c.ref, c.limit)
			if err != nil || !slices.Equal(got, c.want) {
				t.Errorf("Match(%s, %d) = %v, %v, want %v", c.ref, c.limit, got, err, c.want)
			}
			return nil
		})
	}
	err := u.Do(context.Background(), func(r port.Repos) error {
		_, err := r.Containers().Match(context.Background(), full[:12], 0)
		return err
	})
	if !errors.Is(err, errs.ErrInvalid) {
		t.Errorf("Match with limit 0 = %v, want ErrInvalid", err)
	}
	// Match takes a reference from ledger.ParseContainerRef only: upper case,
	// a short or a malformed one, even one stored as it is, is refused.
	for _, ref := range []ledger.ContainerID{ledger.ContainerID(strings.ToUpper(string(fromProc))), "", "q", short, "79468db89ca1-x"} {
		err := u.Do(context.Background(), func(r port.Repos) error {
			_, err := r.Containers().Match(context.Background(), ref, 10)
			return err
		})
		if !errors.Is(err, errs.ErrInvalid) {
			t.Errorf("Match(%q), not a parsed reference, = %v, want ErrInvalid", ref, err)
		}
	}
}
