package view

import (
	"context"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

// Containers returns the containers the ledger has seen: the named ones first
// by name, then the unnamed by ID.
func (s *Service) Containers(ctx context.Context) ([]ledger.Container, error) {
	var cs []ledger.Container
	err := s.uow.Read(ctx, func(r port.Repos) error {
		var err error
		cs, err = r.Containers().List(ctx)
		return err
	})
	return cs, err
}

// Density counts the entries of a window by bucket and severity. The window
// ends at the end of the bucket that holds the newest entry, so a replayed
// recording shows its own last minutes; an empty ledger ends it now. A zero
// window or bucket count means the default; an unusable one is
// errs.ErrInvalid. The newest entry and the counts are read in one unit of
// work.
func (s *Service) Density(ctx context.Context, window time.Duration, buckets int) (ledger.Density, error) {
	return s.density(ctx, window, buckets, false)
}

// DensityNow follows the server clock, allowing older entries to age out during quiet periods.
func (s *Service) DensityNow(ctx context.Context, window time.Duration, buckets int) (ledger.Density, error) {
	return s.density(ctx, window, buckets, true)
}

func (s *Service) density(ctx context.Context, window time.Duration, buckets int, realtime bool) (ledger.Density, error) {
	var d ledger.Density
	err := s.uow.Read(ctx, func(r port.Repos) error {
		end := s.now()
		newWindow := ledger.NewLiveDensityWindow
		if !realtime {
			newWindow = ledger.NewDensityWindow
			page, err := r.Entries().List(ctx, ledger.Query{Limit: 1})
			if err != nil {
				return err
			}
			if len(page.Entries) > 0 {
				end = page.Entries[0].At
			}
		}
		w, err := newWindow(end, window, buckets)
		if err != nil {
			return err
		}
		d, err = r.Entries().Density(ctx, w)
		return err
	})
	return d, err
}
