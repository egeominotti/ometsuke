import createClient from 'openapi-fetch'
import { type EntryQuery, type LedgerApi, ProblemError } from '../client'
import type { paths } from '../generated/schema'
import { openLedgerStream } from './stream'

export interface LedgerDeps {
  fetch?: typeof fetch
  openStream?: (url: string) => EventSource
}

function isProblem(value: unknown): value is { title: string; status: number; detail?: string } {
  if (typeof value !== 'object' || value === null) return false
  const v = value as { title?: unknown; status?: unknown }
  return typeof v.title === 'string' && typeof v.status === 'number'
}

/** Unwraps an openapi-fetch answer: the data, or the failure as `ProblemError` or `Error`. */
function unwrap<T>(answer: { data?: T; error?: unknown; response: Response }): T {
  if (answer.error === undefined && answer.data !== undefined) return answer.data
  if (isProblem(answer.error)) throw new ProblemError(answer.error)
  throw new Error(`The API answered ${answer.response.status}`)
}

function query(q: EntryQuery) {
  // Keys in the order the contract lists them; unset ones are left out.
  return {
    ...(q.kind?.length ? { kind: q.kind } : {}),
    ...(q.minSeverity ? { min_severity: q.minSeverity } : {}),
    ...(q.container ? { container: q.container } : {}),
    ...(q.policy ? { policy: q.policy } : {}),
    ...(q.before ? { before: q.before } : {}),
    ...(q.limit ? { limit: q.limit } : {}),
  }
}

/** The ledger over the HTTP API of the same origin. */
export function createHttpLedger(deps: LedgerDeps = {}): LedgerApi {
  const send: typeof fetch = (input, init) => (deps.fetch ?? globalThis.fetch)(input, init)
  // A Request needs an absolute URL; the page's own origin is the only one used.
  const http = createClient<paths>({ baseUrl: globalThis.location?.origin ?? 'http://localhost', fetch: send })
  const openStream = deps.openStream ?? ((url: string) => new EventSource(url))

  return {
    async entries(q, signal) {
      return unwrap(await http.GET('/api/v1/entries', { params: { query: query(q) }, signal }))
    },
    async entry(id, signal) {
      return unwrap(await http.GET('/api/v1/entries/{id}', { params: { path: { id } }, signal }))
    },
    async tree(containerId, signal) {
      return unwrap(await http.GET('/api/v1/containers/{id}/tree', { params: { path: { id: containerId } }, signal }))
    },
    async containers(signal) {
      return unwrap(await http.GET('/api/v1/containers', { signal })).containers
    },
    async density(signal) {
      return unwrap(await http.GET('/api/v1/density', { signal }))
    },
    stream: (h) => openLedgerStream(openStream, h),
  }
}
