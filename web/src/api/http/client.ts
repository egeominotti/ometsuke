import type { ConsoleClient } from '../client'
import { createApi, heldToken } from './api'
import { unwrap } from './problem'
import { createHttpDesk } from './desk'
import { createHttpGraphs } from './graphs'
import { createHttpPolicies } from './policies'
import { createHttpSettings } from './settings'
import { createHttpAgent } from './agent'
import { createHttpAudit } from './audit'
import { createHttpHealth } from './health'
import { createHttpLedger } from './ledger'
import { createHttpStatus } from './status'

export interface HttpDeps {
  fetch?: typeof fetch
  openStream?: (url: string) => EventSource
  now?: () => Date
}

/** The browser client of the running Ometsuke server. */
export function createHttpClient(deps: HttpDeps = {}): ConsoleClient {
  const http = createApi((input, init) => (deps.fetch ?? globalThis.fetch)(input, init))
  const ledger = createHttpLedger(deps)
  return {
    now: deps.now ?? (() => new Date()),
    async canOperate() {
      if (!heldToken()) return false
      return (await http.POST('/api/v1/session', { body: {} })).response.status === 204
    },
    async assist(body) {
      return unwrap(undefined, await http.POST('/api/v1/assist', { body }))
    },
    ledger,
    status: createHttpStatus(deps),
    desk: createHttpDesk(deps),
    graphs: createHttpGraphs(deps),
    policies: createHttpPolicies(deps),
    health: createHttpHealth(deps),
    audit: createHttpAudit(deps),
    settings: createHttpSettings(deps),
    agent: createHttpAgent(deps),
  }
}
