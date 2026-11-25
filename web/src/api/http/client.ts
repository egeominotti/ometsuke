import type { ConsoleClient, Why } from '../client'
import type { AgentApi } from '../pending/agent'
import type { AuditApi } from '../pending/audit'
import type { DeskApi } from '../pending/desk'
import type { GraphsApi } from '../pending/graphs'
import type { HealthApi } from '../pending/health'
import type { PoliciesApi } from '../pending/policies'
import type { SettingsApi } from '../pending/settings'
import { createUnavailable } from '../unavailable'
import { createHttpLedger } from './ledger'
import { createHttpStatus } from './status'

export interface HttpDeps {
  fetch?: typeof fetch
  openStream?: (url: string) => EventSource
  now?: () => Date
}

/** What an area says until the task of the plan that builds it replaces it (Task 20 removes the last). */
export const NOT_BUILT: Why = { heading: 'Not built yet', text: 'This section arrives with a later task of the plan.' }

/** The production client: the ledger over HTTP, every other area not built yet. */
export function createHttpClient(deps: HttpDeps = {}): ConsoleClient {
  const ledger = createHttpLedger(deps)
  return {
    now: deps.now ?? (() => new Date()),
    ledger,
    status: createHttpStatus(),
    desk: createUnavailable<DeskApi>('decisions', NOT_BUILT),
    graphs: createUnavailable<GraphsApi>('graphs', NOT_BUILT),
    policies: createUnavailable<PoliciesApi>('policies', NOT_BUILT),
    health: createUnavailable<HealthApi>('health', NOT_BUILT),
    audit: createUnavailable<AuditApi>('audit', NOT_BUILT),
    settings: createUnavailable<SettingsApi>('settings', NOT_BUILT),
    agent: createUnavailable<AgentApi>('agent', NOT_BUILT),
  }
}
