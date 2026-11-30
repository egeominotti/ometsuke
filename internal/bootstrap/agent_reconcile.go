package bootstrap

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"log/slog"
	"time"

	"github.com/egeominotti/ometsuke/internal/adapter/policyschema"
	appfleet "github.com/egeominotti/ometsuke/internal/app/fleet"
	"github.com/egeominotti/ometsuke/internal/app/port"
	domainfleet "github.com/egeominotti/ometsuke/internal/domain/fleet"
	"github.com/egeominotti/ometsuke/internal/domain/policy"
)

func policyScopeRank(p domainfleet.DesiredPolicy) int {
	if p.NodeID != "" {
		return 2
	}
	if p.Cluster != "" {
		return 1
	}
	return 0
}

// resolveDesiredPrecedence deduplicates global, cluster, and node-specific
// policy rows by Name with strict 3-tier precedence (node > cluster > global),
// breaking ties by highest revision so enforce/monitor modes never flap.
func resolveDesiredPrecedence(desired []domainfleet.DesiredPolicy) []domainfleet.DesiredPolicy {
	idxByName := make(map[string]int, len(desired))
	out := make([]domainfleet.DesiredPolicy, 0, len(desired))
	for _, p := range desired {
		if idx, exists := idxByName[p.Name]; exists {
			prev := out[idx]
			prevRank := policyScopeRank(prev)
			curRank := policyScopeRank(p)
			if curRank > prevRank || (curRank == prevRank && p.Revision > prev.Revision) {
				out[idx] = p
			}
			continue
		}
		idxByName[p.Name] = len(out)
		out = append(out, p)
	}
	return out
}

func yamlDigest(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

func allHooksLoaded(st policy.Status) bool {
	if st.Error != "" || len(st.Hooks) == 0 {
		return false
	}
	for _, hk := range st.Hooks {
		if hk.State != policy.HookLoaded {
			return false
		}
	}
	return true
}

func reconcileFleetPolicies(ctx context.Context, client agentTransport, live port.Agent, dm *appfleet.DeadManSwitch, loadedHashes map[string]string, log *slog.Logger) {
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
		wantHash := yamlDigest(p.YAML)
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
			if loadedHashes != nil {
				loadedHashes[p.Name] = wantHash
			}
			log.Info("fleet policy loaded in monitor mode", "policy", p.Name)
			continue
		}
		// If the operator updated the policy YAML (e.g. adding an allowlist after a dead-man trip),
		// reload it in monitor mode for at least one cycle before any enforce transition.
		if loadedHashes != nil && loadedHashes[p.Name] != "" && loadedHashes[p.Name] != wantHash {
			watchYAML, err := schema.InWatch(p.YAML)
			if err != nil {
				log.Warn("updated fleet policy failed monitor rewrite", "policy", p.Name, "err", err)
				continue
			}
			if err := live.DeletePolicy(ctx, p.Name); err != nil {
				log.Warn("delete stale fleet policy before reload failed", "policy", p.Name, "err", err)
				continue
			}
			if err := live.AddPolicy(ctx, watchYAML); err != nil {
				log.Warn("reload updated fleet policy failed", "policy", p.Name, "err", err)
				continue
			}
			loadedHashes[p.Name] = wantHash
			if dm != nil {
				dm.Disarm(p.Name)
			}
			log.Info("fleet policy YAML updated and reloaded in monitor mode", "policy", p.Name, "revision", p.Revision)
			continue
		}
		if loadedHashes != nil && loadedHashes[p.Name] == "" {
			loadedHashes[p.Name] = wantHash
		}
		if p.Mode == "enforce" && cur.Mode == policy.Watch && cur.State == policy.Enabled && p.SealedBy != "" && allHooksLoaded(cur) {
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
