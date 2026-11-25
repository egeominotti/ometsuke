import type { components } from '../generated/schema'
import type { Instruments, Reading, StatusApi } from '../pending/status'
import { createApi } from './api'
import { unwrap } from './problem'

type Wire = components['schemas']['Status']

export interface StatusDeps {
  fetch?: typeof fetch
}

const reading = (r: components['schemas']['Reading'] | undefined): Reading | undefined => r && { text: r.text, tone: r.tone }

/** The wire's readings as the top bar's, field by field; an absent one stays absent. */
function toInstruments(s: Wire): Instruments {
  const out: Instruments = {}
  if (s.host !== undefined) out.host = s.host
  const tetragon = reading(s.tetragon)
  if (tetragon) out.tetragon = tetragon
  const lost = reading(s.lost)
  if (lost) out.lost = lost
  if (s.enforcing !== undefined) out.enforcing = s.enforcing
  if (s.budget !== undefined) out.budget = s.budget
  if (s.waiting !== undefined) out.waiting = s.waiting
  return out
}

/**
 * The top bar's instruments over HTTP (`getStatus`). The server leaves the host out: the top bar takes
 * the `node` of the newest entry, read once for the top bar and the overview (`useNewest`), not here.
 */
export function createHttpStatus(deps: StatusDeps = {}): StatusApi {
  const send: typeof fetch = (input, init) => (deps.fetch ?? globalThis.fetch)(input, init)
  const http = createApi(send)
  return {
    async instruments(signal) {
      return toInstruments(unwrap(undefined, await http.GET('/api/v1/status', { signal })))
    },
  }
}
