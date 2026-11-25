import type { StatusApi } from '../pending/status'

/**
 * The top bar's instruments over HTTP: none has a source yet. The host is the `node` of the newest
 * entry, read once for the top bar and the overview (`useNewest`), not here.
 */
export function createHttpStatus(): StatusApi {
  return {
    instruments: () => Promise.resolve({}),
  }
}
