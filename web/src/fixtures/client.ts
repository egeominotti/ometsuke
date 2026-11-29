import { fixtureAlerts } from './alerts'
import { fixtureAutonomy, fixtureReview } from './autonomy'
import { fixtureCatalog, fixturePosture, fixtureTimeline } from './catalog'
import { fixtureFirewallLive } from './firewallLive'
import { fixtureForensicsSweep, fixtureIOCScan } from './forensics'
import { fixtureKernelLive } from './kernelLive'
import { fixtureMemoryOverview, fixtureProcessMemory } from './memory'
import { fixtureFleet } from './fleet'
import { fixtureProposals } from './proposals'
import { fixtureModelUsage } from './usage'
import { fixtureThreats } from './threats'
import { fixtureEgress } from './egress'
import { fixtureProtection } from './protection'
import { fixtureAssist } from './assist'
import { ProblemError, type ConsoleClient } from '../api/client'
import { fixtureAgent } from './agent'
import { fixtureAudit } from './audit'
import { fixtureDesk } from './desk'
import { fixtureGraphs } from './graphs'
import { fixtureHealth } from './health'
import { fixtureLedger } from './ledger'
import { fixturePolicies } from './policies'
import { fixtureSettings } from './settings'
import { fixtureStatus } from './status'

/** The end of the fixture density window: the mockups' "now". */
const NOW = '2026-11-25T14:02:30Z'

/**
 * A client with no network: the clock stands still and every area answers what the mockups show.
 * Each client has its own objects, so a test may replace or spy on a method of one.
 */
export function createFixtureClient(options: { reviewExecutable?: boolean } = {}): ConsoleClient {
  const protection = fixtureProtection()
  async function checkProposal(name: string, revision?: string) {
    if (revision === undefined) return
    const current = await protection.read()
    if (current.state !== 'review' || current.policy_name !== name || current.revision !== revision) {
      throw new ProblemError({ status: 409, title: 'The protection proposal is no longer current.' })
    }
  }
  return {
    now: () => new Date(NOW),
    canOperate: () => Promise.resolve(true),
    assist: fixtureAssist,
    modelUsage: fixtureModelUsage,
    threats: () => Promise.resolve(fixtureThreats),
    alerts: fixtureAlerts(),
    protection,
    egress: fixtureEgress(),
    autonomy: fixtureAutonomy(options.reviewExecutable ? fixtureReview : undefined),
    auth: {
      me: () => Promise.resolve({ subject: '', name: 'operator', email: '', role: 'admin', source: 'loopback' }),
    },
    fleet: fixtureFleet(),
    actions: {
      execute: (req) =>
        Promise.resolve({
          executed_at: NOW,
          kind: req.kind,
          target:
            req.kind === 'kill-process' || req.kind === 'freeze-process'
              ? `pid:${String(req.pid ?? 0)}`
              : `container:${req.container_id ?? ''}`,
          success: true,
          detail: `Simulated ${req.kind} sealed for fixture review.`,
        }),
    },
    catalog: fixtureCatalog(),
    hardening: { posture: () => Promise.resolve(fixturePosture) },
    incidents: { timeline: () => Promise.resolve(fixtureTimeline) },
    kernelLive: { snapshot: () => Promise.resolve(fixtureKernelLive) },
    firewallLive: { snapshot: () => Promise.resolve(fixtureFirewallLive) },
    memory: {
      overview: () => Promise.resolve(fixtureMemoryOverview),
      process: (pid) => Promise.resolve(fixtureProcessMemory(pid)),
    },
    forensics: {
      sweep: () => Promise.resolve(fixtureForensicsSweep),
      iocScan: () => Promise.resolve(fixtureIOCScan),
    },
    proposals: fixtureProposals(),
    ledger: { ...fixtureLedger },
    status: { ...fixtureStatus },
    desk: { ...fixtureDesk },
    graphs: { ...fixtureGraphs },
    policies: {
      ...fixturePolicies,
      async enforcePreview(name, revision) {
        await checkProposal(name, revision)
        return fixturePolicies.enforcePreview(name)
      },
      async switchToEnforce(name, reason, revision) {
        await checkProposal(name, revision)
        return fixturePolicies.switchToEnforce(name, reason)
      },
    },
    health: { ...fixtureHealth },
    audit: { ...fixtureAudit },
    settings: fixtureSettings(),
    agent: { ...fixtureAgent },
  }
}
