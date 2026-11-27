import { fixtureAlerts } from './alerts'
import { fixtureAutonomy, fixtureReview } from './autonomy'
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
