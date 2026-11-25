import type { LedgerApi } from '../client'
import type { StatusApi } from '../pending/status'

/** The top bar's instruments over HTTP: the host is the `node` of the newest entry. */
export function createHttpStatus(ledger: LedgerApi): StatusApi {
  return {
    async instruments(signal) {
      const page = await ledger.entries({ limit: 1 }, signal)
      const host = page.entries[0]?.node
      return host ? { host } : {}
    },
  }
}
