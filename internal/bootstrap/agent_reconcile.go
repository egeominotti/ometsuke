package bootstrap

import (
	"context"
	"log/slog"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/policyschema"
	appfleet "github.com/egeominotti/ometsuke/internal/app/fleet"
	"github.com/egeominotti/ometsuke/internal/app/port"
	domainfleet "github.com/egeominotti/ometsuke/internal/domain/fleet"
	"github.com/egeominotti/ometsuke/internal/domain/policy"
)

// resolveDesiredPrecedence deduplicates global (node_id=="") and node-specific
// policy rows by Name so a node-specific assignment always overrides a global
// default instead of flapping enforce/monitor across heartbeats.
func resolveDesiredPrecedence(desired []domainfleet.DesiredPolicy) []domainfleet.DesiredPolicy {
	idxByName := make(map[string]int, len(desired))
	out := make([]domainfleet.DesiredPolicy, 0, len(desired))
	for _, p := range desired {
		if idx, exists := idxByName[p.Name]; exists {
			prev := out[idx]
			prevNode := prev.NodeID != ""
			curNode := p.NodeID != ""
			if (curNode && !prevNode) || (curNode == prevNode && p.Revision > prev.Revision) {
				out[idx] = p
			}
			continue
		}
		idxByName[p.Name] = len(out)
		out = append(out, p)
	}
	return out
}

func reconcileFleetPolicies(ctx context.Context, client agentTransport, live port.Agent, dm *appfleet.DeadManSwitch, log *slog.Logger) {
	desired, err := client.FetchDesiredPolicies(ctx)
	if err != nil {
		log.Warn("fleet policy fetch failed", "err", err)
		return
	}
	if live == nil || len(desired) == 0 {
		return
	}
	desired = resolveDesiredPrecedence(desired)
	existing, err := live.Policies(ctx)
	if err != nil {
		log.Warn("list local tetragon policies failed", "err", err)
		return
	}
	byName := make(map[string]policy.Status, len(existing))
	for _, st := range existing {
		byName[st.Name] = st
	}
	schema := policyschema.New()
	now := time.Now().UTC()
	for _, p := range desired {
		cur, loaded := byName[p.Name]
		if !loaded {
			// Hard Rule #4: ALWAYS load in monitor mode first regardless of desired mode.
			watchYAML, err := schema.InWatch(p.YAML)
			if err != nil {
				log.Warn("fleet policy failed monitor rewrite", "policy", p.Name, "err", err)
				continue
			}
			if err := live.AddPolicy(ctx, watchYAML); err != nil {
				log.Warn("fleet policy load failed", "policy", p.Name, "err", err)
				continue
			}
			log.Info("fleet policy loaded in monitor mode", "policy", p.Name)
			continue
		}
		if p.Mode == "enforce" && cur.Mode == policy.Watch && cur.State == policy.Enabled && p.SealedBy != "" {
			if dm != nil && dm.IsTripped(p.Name, p.Revision) {
				log.Warn("dead-man switch tripped this policy revision; refusing automatic re-enforce until a new human-sealed revision is published",
					"policy", p.Name, "revision", p.Revision)
				continue
			}
			if err := live.SetPolicyMode(ctx, p.Name, policy.Enforce); err != nil {
				log.Warn("fleet policy enforce transition refused", "policy", p.Name, "err", err)
			} else {
				if dm != nil {
					dm.Arm(p.Name, p.Revision, now)
				}
				log.Info("fleet policy switched to sealed enforce (dead-man switch armed)", "policy", p.Name, "revision", p.Revision, "sealed_by", p.SealedBy)
			}
		} else if p.Mode == "monitor" {
			if cur.Mode == policy.Enforce {
				if err := live.SetPolicyMode(ctx, p.Name, policy.Watch); err == nil && dm != nil {
					dm.Disarm(p.Name)
				}
			} else if dm != nil {
				dm.Disarm(p.Name)
			}
		}
	}
}

func rollbackDeadManPolicies(ctx context.Context, live port.Agent, dm *appfleet.DeadManSwitch, policies []string, log *slog.Logger) {
	if live == nil || len(policies) == 0 {
		return
	}
	for _, name := range policies {
		if err := live.SetPolicyMode(ctx, name, policy.Watch); err != nil {
			log.Error("dead-man switch rollback to monitor failed", "policy", name, "err", err)
		} else {
			if dm != nil {
				dm.MarkRolledBack(name)
			}
			log.Warn("dead-man switch automatically reverted policy to monitor mode after hub heartbeat loss", "policy", name)
		}
	}
}
