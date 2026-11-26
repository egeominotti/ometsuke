import { fixtureAssist } from './assist'
import type { ConsoleClient } from '../api/client'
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
export function createFixtureClient(): ConsoleClient {
  return {
    now: () => new Date(NOW),
    canOperate: () => Promise.resolve(true),
    assist: fixtureAssist,
    ledger: { ...fixtureLedger },
    status: { ...fixtureStatus },
    desk: { ...fixtureDesk },
    graphs: { ...fixtureGraphs },
    policies: { ...fixturePolicies },
    health: { ...fixtureHealth },
    audit: { ...fixtureAudit },
    settings: fixtureSettings(),
    agent: { ...fixtureAgent },
  }
}
