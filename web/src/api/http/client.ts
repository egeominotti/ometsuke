import type { ConsoleClient } from '../client'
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

/** The production client: the ledger over HTTP, every other area unavailable. */
export function createHttpClient(deps: HttpDeps = {}): ConsoleClient {
  const ledger = createHttpLedger(deps)
  return {
    now: deps.now ?? (() => new Date()),
    ledger,
    status: createHttpStatus(ledger),
    desk: createUnavailable<DeskApi>('decisions'),
    graphs: createUnavailable<GraphsApi>('graphs'),
    policies: createUnavailable<PoliciesApi>('policies'),
    health: createUnavailable<HealthApi>('health'),
    audit: createUnavailable<AuditApi>('audit'),
    settings: createUnavailable<SettingsApi>('settings'),
    agent: createUnavailable<AgentApi>('agent'),
  }
}
