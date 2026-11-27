package workload

import (
	"cmp"
	"context"
	"errors"
	"runtime"
	"slices"
	"sync"

	"github.com/egeominotti/ometsuke/internal/domain/egress"
)

type candidate struct{ key, name, kind string }

// List returns running workloads. A workload that exits during enumeration
// or has an ambiguous identity stays visible with its coverage limitation.
func (d *Directory) List(ctx context.Context) ([]egress.Target, error) {
	if runtime.GOOS != "linux" {
		return nil, CheckRecoveryHost()
	}
	list, systemErr := serviceCandidates(ctx)
	var dockErr error
	if d.client != nil {
		var containers []candidate
		containers, dockErr = d.dockerCandidates(ctx)
		list = append(list, containers...)
	}
	if len(list) == 0 && (systemErr != nil || dockErr != nil) {
		return nil, errors.Join(systemErr, dockErr)
	}
	out := make([]egress.Target, len(list))
	var workers sync.WaitGroup
	jobs := make(chan int)
	for range min(6, len(list)) {
		workers.Go(func() {
			for index := range jobs {
				c := list[index]
				t, err := d.Resolve(ctx, c.key)
				if err != nil {
					t = egress.Target{Key: c.key, Name: c.name, Kind: c.kind, Limitation: err.Error()}
				}
				out[index] = t
			}
		})
	}
	for i := range list {
		select {
		case jobs <- i:
		case <-ctx.Done():
			close(jobs)
			workers.Wait()
			return nil, ctx.Err()
		}
	}
	close(jobs)
	workers.Wait()
	slices.SortFunc(out, func(a, b egress.Target) int {
		return cmp.Or(cmp.Compare(a.Kind, b.Kind), cmp.Compare(a.Name, b.Name), cmp.Compare(a.Key, b.Key))
	})
	return out, errors.Join(systemErr, dockErr)
}
