import type { ConsoleClient } from '../api/client'
import type { AuditApi } from '../api/pending/audit'
import type { GraphsApi } from '../api/pending/graphs'
import type { SettingsApi } from '../api/pending/settings'
import { createUnavailable } from '../api/unavailable'
import { fixtureAgent } from './agent'
import { fixtureDesk } from './desk'
import { fixtureHealth } from './health'
import { fixtureLedger } from './ledger'
import { fixturePolicies } from './policies'
import { fixtureStatus } from './status'

/** The end of the fixture density window: the mockups' "now". */
const NOW = '2026-11-25T14:02:30Z'

/**
 * A client with no network: the clock stands still and the ledger, the desk, the policies, the
 * health and the agent answer what the mockups show; the other areas are unavailable. Each client
 * has its own objects, so a test may replace or spy on a method of one.
 */
export function createFixtureClient(): ConsoleClient {
  return {
    now: () => new Date(NOW),
    ledger: { ...fixtureLedger },
    status: { ...fixtureStatus },
    desk: { ...fixtureDesk },
    graphs: createUnavailable<GraphsApi>('graphs'),
    policies: { ...fixturePolicies },
    health: { ...fixtureHealth },
    audit: createUnavailable<AuditApi>('audit'),
    settings: createUnavailable<SettingsApi>('settings'),
    agent: { ...fixtureAgent },
  }
}
