import type { ConsoleClient } from '../client'
import { createApi, heldToken, setSessionAuthenticated } from './api'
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
      if (heldToken()) {
        const res = await http.POST('/api/v1/session', { body: {} })
        if (res.response.status === 204) return true
      }
      try {
        const me = unwrap(undefined, await http.GET('/api/v1/auth/me'))
        if (me.source !== 'loopback') {
          setSessionAuthenticated(true)
          return me.role === 'operator' || me.role === 'admin'
        }
      } catch {
        // Unauthenticated or unavailable: no operator access.
      }
      return false
    },
    async assist(body) {
      return unwrap(undefined, await http.POST('/api/v1/assist', { body }))
    },
    async modelUsage(from, to, filters) {
      return unwrap(undefined, await http.GET('/api/v1/model-usage', { params: { query: { from, to, ...filters } } }))
    },
    alerts: {
      async read() {
        return unwrap(undefined, await http.GET('/api/v1/alerts'))
      },
      async update(body) {
        return unwrap(undefined, await http.PUT('/api/v1/alerts/settings', { body }))
      },
      async updateChannel(channel, body) {
        return unwrap(undefined, await http.PUT('/api/v1/alerts/channels/{channel}', { params: { path: { channel } }, body }))
      },
      async resolveEmail(id, body) {
        const result = await http.POST('/api/v1/alerts/{id}/email/resolve', { params: { path: { id } }, body })
        if (result.response.status !== 204) unwrap(undefined, result)
      },
      async uncertainEmails(after) {
        return unwrap(undefined, await http.GET('/api/v1/alerts/email/uncertain', { params: { query: { after } } }))
      },
    },
    async threats() {
      return unwrap(undefined, await http.GET('/api/v1/threat-signals'))
    },
    autonomy: {
      async read() {
        return unwrap(undefined, await http.GET('/api/v1/autonomy'))
      },
      async update(body, fourEyesApprovalId) {
        return unwrap(
          undefined,
          await http.PUT('/api/v1/autonomy', {
            body,
            ...(fourEyesApprovalId ? { headers: { 'X-Ometsuke-Four-Eyes-Approval': fourEyesApprovalId } } : {}),
          }),
        )
      },
    },
    egress: {
      async read(query, signal) {
        return unwrap(undefined, await http.GET('/api/v1/egress', { params: { query }, signal }))
      },
      async update(body, fourEyesApprovalId) {
        return unwrap(
          undefined,
          await http.PUT('/api/v1/egress', {
            body,
            ...(fourEyesApprovalId ? { headers: { 'X-Ometsuke-Four-Eyes-Approval': fourEyesApprovalId } } : {}),
          }),
        )
      },
    },
    protection: {
      async read() {
        return unwrap(undefined, await http.GET('/api/v1/protection'))
      },
      async update(body) {
        return unwrap(undefined, await http.PUT('/api/v1/protection', { body }))
      },
    },
    auth: {
      async me() {
        const me = unwrap(undefined, await http.GET('/api/v1/auth/me'))
        setSessionAuthenticated(me.source !== 'loopback')
        return me
      },
    },
    fleet: {
      async listNodes() {
        return unwrap(undefined, await http.GET('/api/v1/nodes')).nodes
      },
      async node(id) {
        return unwrap(undefined, await http.GET('/api/v1/nodes/{id}', { params: { path: { id } } }))
      },
      async policies(id) {
        return unwrap(undefined, await http.GET('/api/v1/nodes/{id}/policies', { params: { path: { id } } })).policies
      },
      async assignPolicy(id, body) {
        return unwrap(undefined, await http.POST('/api/v1/nodes/{id}/policies', { params: { path: { id } }, body }))
      },
    },
    actions: {
      async execute(body) {
        return unwrap(undefined, await http.POST('/api/v1/actions/execute', { body }))
      },
    },
    catalog: {
      async policies() {
        return unwrap(undefined, await http.GET('/api/v1/catalog/policies')).policies
      },
      async packs() {
        return unwrap(undefined, await http.GET('/api/v1/catalog/packs')).packs
      },
      async loadPack(id, body) {
        return unwrap(undefined, await http.POST('/api/v1/policies/packs/{id}/load', { params: { path: { id } }, body }))
      },
      async allowlistDraft(body) {
        return unwrap(undefined, await http.POST('/api/v1/policies/allowlist-draft', { body }))
      },
      async graphs() {
        return unwrap(undefined, await http.GET('/api/v1/catalog/graphs')).graphs
      },
    },
    hardening: {
      async posture() {
        return unwrap(undefined, await http.GET('/api/v1/hardening/posture'))
      },
    },
    incidents: {
      async timeline() {
        return unwrap(undefined, await http.GET('/api/v1/incidents/timeline'))
      },
    },
    kernelLive: {
      async snapshot() {
        return unwrap(undefined, await http.GET('/api/v1/kernel/live'))
      },
    },
    firewallLive: {
      async snapshot() {
        return unwrap(undefined, await http.GET('/api/v1/firewall/live'))
      },
    },
    memory: {
      async overview() {
        return unwrap(undefined, await http.GET('/api/v1/memory/processes'))
      },
      async process(pid) {
        return unwrap(undefined, await http.GET('/api/v1/memory/processes/{pid}', { params: { path: { pid } } }))
      },
    },
    forensics: {
      async sweep() {
        return unwrap(undefined, await http.GET('/api/v1/forensics/sweep'))
      },
      async iocScan(query) {
        return unwrap(undefined, await http.GET('/api/v1/forensics/ioc-scan', { params: { query } }))
      },
    },
    proposals: {
      async policyDrafts() {
        return unwrap(undefined, await http.GET('/api/v1/proposals/policies')).drafts
      },
      async caseRecommendations(id) {
        return unwrap(undefined, await http.GET('/api/v1/decisions/{id}/recommendations', { params: { path: { id } } })).recommendations
      },
      async draftCasePolicy(id) {
        return unwrap(undefined, await http.GET('/api/v1/decisions/{id}/policy-draft', { params: { path: { id } } }))
      },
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
