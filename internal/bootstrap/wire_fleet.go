package bootstrap

import (
	"context"
	"net/http"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/cri"
	"github.com/egeominotti/ometsuke/internal/adapter/fleethttp"
	"github.com/egeominotti/ometsuke/internal/adapter/response"
	"github.com/egeominotti/ometsuke/internal/adapter/sqlite"
	"github.com/egeominotti/ometsuke/internal/app/actions"
	appfleet "github.com/egeominotti/ometsuke/internal/app/fleet"
	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/ledger"
)

type fleetEntrySink struct {
	uow port.UnitOfWork
	pub port.Publisher
}

func (s fleetEntrySink) RecordBatch(ctx context.Context, entries []ledger.Entry) error {
	var stored []ledger.Entry
	err := s.uow.Do(ctx, func(r port.Repos) error {
		for _, e := range entries {
			inserted, err := r.Entries().Add(ctx, e)
			if err != nil {
				return err
			}
			if inserted {
				stored = append(stored, e)
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	for _, e := range stored {
		s.pub.Publish(e)
	}
	return nil
}

func wireFleet(cfg Config, store *sqlite.Store, pub port.Publisher) (*appfleet.Service, http.Handler) {
	svc := appfleet.New(store, fleetEntrySink{uow: store, pub: pub}, time.Now)
	h := fleethttp.New(svc, cfg.FleetNodeToken.Reveal(), cfg.Operator)
	h.SetForensicsStore(store)
	return svc, h
}

func wireActions(cfg Config, store *sqlite.Store) *actions.Service {
	exec := response.New(cfg.Docker)
	if rt := cri.Detect(cfg.Enterprise.CRI); rt != nil {
		exec.SetCRIRuntime(rt)
	}
	return actions.New(exec, store, cfg.Operator, time.Now)
}
