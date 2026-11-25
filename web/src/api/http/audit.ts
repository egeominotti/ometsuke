import type { components } from '../generated/schema'
import type { AuditApi, AuditRow } from '../pending/audit'
import { createApi } from './api'
import { unwrap } from './problem'

type Wire = components['schemas']['AuditRow']

/** The path of the export, which the page offers as a download. */
export const AUDIT_EXPORT = '/api/v1/audit/export'

/** A wire row as the screen's row, field by field: `id` and `reason_source` are the server's, not the screen's. */
function toRow(r: Wire): AuditRow {
  return { at: r.at, verdict: r.verdict, what: r.what, target: r.target, reason: r.reason, by: r.by }
}

export interface AuditDeps {
  fetch?: typeof fetch
}

/** The audit log over HTTP: the newest rows from `listAudit`, and the path of `exportAudit` for the page's link. */
export function createHttpAudit(deps: AuditDeps = {}): AuditApi {
  const send: typeof fetch = (input, init) => (deps.fetch ?? globalThis.fetch)(input, init)
  const http = createApi(send)
  return {
    async entries() {
      return { rows: unwrap('audit', await http.GET('/api/v1/audit')).rows.map(toRow) }
    },
    exportTo: () => AUDIT_EXPORT,
  }
}
