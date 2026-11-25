import { type ConsoleClient, ProblemError } from '../api/client'
import type { AgentApi } from '../api/pending/agent'
import type { AuditApi } from '../api/pending/audit'
import type { DeskApi } from '../api/pending/desk'
import type { GraphsApi } from '../api/pending/graphs'
import type { HealthApi } from '../api/pending/health'
import type { PoliciesApi } from '../api/pending/policies'
import type { SettingsApi } from '../api/pending/settings'
import { createUnavailable } from '../api/unavailable'
import { fixtureStatus } from './status'

const NOW = '2026-11-25T14:02:30Z'

const notFound = () => Promise.reject(new ProblemError({ title: 'Not found', status: 404 }))

/** A client with no network: the clock stands still, the ledger is empty, later areas are unavailable. */
export function createFixtureClient(): ConsoleClient {
  return {
    now: () => new Date(NOW),
    ledger: {
      entries: () => Promise.resolve({ entries: [], next: null }),
      entry: notFound,
      tree: notFound,
      containers: () => Promise.resolve([]),
      density: () =>
        Promise.resolve({ from: '2026-11-25T13:47:30Z', until: NOW, bucket_seconds: 30, total: 0, buckets: [] }),
      stream: (h) => {
        h.onStatus({ state: 'live', perMinute: 0 })
        return { close() {} }
      },
    },
    status: fixtureStatus,
    desk: createUnavailable<DeskApi>('decisions'),
    graphs: createUnavailable<GraphsApi>('graphs'),
    policies: createUnavailable<PoliciesApi>('policies'),
    health: createUnavailable<HealthApi>('health'),
    audit: createUnavailable<AuditApi>('audit'),
    settings: createUnavailable<SettingsApi>('settings'),
    agent: createUnavailable<AgentApi>('agent'),
  }
}
