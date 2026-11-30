import type { PoliciesApi } from '../pending/policies'
import { createApi } from './api'
import { unwrap } from './problem'
import { toSentence } from './sentence'

export function createHttpPolicies(deps: { fetch?: typeof fetch } = {}): PoliciesApi {
  const http = createApi((input, init) => (deps.fetch ?? globalThis.fetch)(input, init))
  function path(name: string) {
    return { path: { name } }
  }
  return {
    async overview() {
      const view = unwrap('policies', await http.GET('/api/v1/policies/overview'))
      return { clause: toSentence(view.clause), rows: view.rows }
    },
    async list() {
      const view = unwrap('policies', await http.GET('/api/v1/policies'))
      return {
        summary: toSentence(view.summary),
        rows: view.rows.map(({ hook_note, hook_tone, ...row }) => ({ ...row, hookNote: hook_note, hookTone: hook_tone })),
      }
    },
    async policy(name) {
      const { can_enforce, why_not, ...view } = unwrap('policies', await http.GET('/api/v1/policies/{name}', { params: path(name) }))
      return { ...view, canEnforce: can_enforce, ...(why_not !== undefined && { whyNot: why_not }) }
    },
    async enforcePreview(name, protectionRevision) {
      const { can_enforce, can_watch, why_not, sealed_as, require_four_eyes, ...view } = unwrap(
        'policies',
        await http.GET('/api/v1/policies/{name}/enforce', {
          params: { ...path(name), query: { protection_revision: protectionRevision } },
        }),
      )
      return {
        ...view,
        sealedAs: sealed_as,
        canWatch: can_watch,
        canEnforce: can_enforce,
        ...(why_not !== undefined && { whyNot: why_not }),
        ...(require_four_eyes !== undefined && { requireFourEyes: require_four_eyes }),
      }
    },
    async validate(text) {
      const { name, problems, sealed_as, schema_version } = unwrap(
        'policies',
        await http.POST('/api/v1/policies/validate', { body: { text } }),
      )
      return { name, problems, sealedAs: sealed_as, schemaVersion: schema_version }
    },
    async load(text, reason) {
      return unwrap('policies', await http.POST('/api/v1/policies/load', { body: { text, reason } }))
    },
    async switchToEnforce(name, reason, protectionRevision, fourEyesApprovalId) {
      const result = await http.POST('/api/v1/policies/{name}/enforce', {
        params: path(name),
        body: {
          reason,
          confirm: name,
          ...(protectionRevision !== undefined && { protection_revision: protectionRevision }),
          ...(fourEyesApprovalId ? { four_eyes_approval_id: fourEyesApprovalId } : {}),
        },
      })
      if (result.response.status !== 204) unwrap('policies', result)
    },
    async returnToWatching(name, reason) {
      const result = await http.POST('/api/v1/policies/{name}/watch', { params: path(name), body: { reason, confirm: name } })
      if (result.response.status !== 204) unwrap('policies', result)
    },
  }
}
