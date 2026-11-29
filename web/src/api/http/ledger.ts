import type { EntryQuery, LedgerApi } from '../client'
import { createApi } from './api'
import { unwrap } from './problem'
import { openLedgerStream } from './stream'

export interface LedgerDeps {
  fetch?: typeof fetch
  openStream?: (url: string) => EventSource
}

function query(q: EntryQuery) {
  // Keys in the order the contract lists them; unset ones are left out.
  return {
    ...(q.kind?.length ? { kind: q.kind } : {}),
    ...(q.minSeverity ? { min_severity: q.minSeverity } : {}),
    ...(q.container ? { container: q.container } : {}),
    ...(q.policy ? { policy: q.policy } : {}),
    ...(q.node ? { node: q.node } : {}),
    ...(q.before ? { before: q.before } : {}),
    ...(q.limit ? { limit: q.limit } : {}),
  }
}

/** The ledger over the HTTP API of the same origin. */
export function createHttpLedger(deps: LedgerDeps = {}): LedgerApi {
  const send: typeof fetch = (input, init) => (deps.fetch ?? globalThis.fetch)(input, init)
  const http = createApi(send)
  const openStream = deps.openStream ?? ((url: string) => new EventSource(url))

  return {
    async entries(q, signal) {
      return unwrap(undefined, await http.GET('/api/v1/entries', { params: { query: query(q) }, signal }))
    },
    async entry(id, signal) {
      return unwrap(undefined, await http.GET('/api/v1/entries/{id}', { params: { path: { id } }, signal }))
    },
    async tree(containerId, signal) {
      return unwrap(undefined, await http.GET('/api/v1/containers/{id}/tree', { params: { path: { id: containerId } }, signal }))
    },
    async containers(signal) {
      return unwrap(undefined, await http.GET('/api/v1/containers', { signal })).containers
    },
    async density(signal, windowSeconds, realtime) {
      const query = { window_seconds: windowSeconds, realtime: realtime || undefined }
      return unwrap(undefined, await http.GET('/api/v1/density', { params: { query }, signal }))
    },
    stream: (h) => openLedgerStream(openStream, h),
  }
}
