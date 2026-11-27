package bootstrap

import (
	"context"
	"time"

	"github.com/egeominotti/ometsuke/internal/app/port"
	"github.com/egeominotti/ometsuke/internal/domain/egress"
)

// seedDemoEgress writes a synthetic, archived generation to the demo ledger.
// Relative timestamps keep the sample in the console's initial review window.
func seedDemoEgress(ctx context.Context, store port.UnitOfWork, now time.Time) error {
	target := egress.Target{
		Key: "systemd:checkout-demo.service", Name: "checkout-demo.service", Kind: "systemd",
		Generation: "checkout-demo-01", Cgroup: "/sys/fs/cgroup/system.slice/checkout-demo.service",
		BootID: "demo-boot", Inode: 2401,
	}
	database := egress.Rule{Address: "192.0.2.12", Port: 5432}
	rules := []egress.Rule{database}
	revision := egress.Revision(rules)
	since := now.Add(-time.Hour)
	profile := egress.Profile{Target: target, Rules: rules, Archived: true, ObservedSince: &since}
	history := egress.History{LastPoll: now}
	history.Append([]egress.Attempt{
		{Address: database.Address, Port: database.Port, At: now.Add(-9 * time.Minute), Verdict: "allowed", Revision: revision, Count: 4},
		{Address: "198.51.100.24", Port: 443, At: now.Add(-4 * time.Minute), Verdict: "outside", Revision: revision, Count: 2},
		{Address: database.Address, Port: database.Port, At: now.Add(-time.Minute), Verdict: "allowed", Revision: revision, Count: 2},
	}, now)
	return store.Do(ctx, func(r port.Repos) error {
		repo := r.Egress()
		if err := repo.Save(ctx, profile); err != nil {
			return err
		}
		return repo.SaveHistory(ctx, target, history)
	})
}
