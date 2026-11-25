import type { components } from '../generated/schema'
import type { HealthApi, HealthView } from '../pending/health'
import { createApi } from './api'
import { unwrap } from './problem'
import { toSentence } from './sentence'

type Wire = components['schemas']['Health']

export interface HealthDeps {
  fetch?: typeof fetch
}

/** The wire's report as the Health screen's view model, field by field. */
function toView(h: Wire): HealthView {
  return {
    summary: toSentence(h.summary),
    stages: h.stages.map((s) => ({ stage: s.stage, what: s.what, load: s.load, lost: { count: s.lost.count, at: s.lost.at }, tone: s.tone })),
    kernel: { line: h.kernel.line, probes: h.kernel.probes.map((p) => ({ name: p.name, note: p.note, state: p.state, tone: p.tone })) },
    agent: {
      version: h.agent.version,
      socket: h.agent.socket,
      ...(h.agent.connected_since === undefined ? {} : { connectedSince: h.agent.connected_since }),
      rows: h.agent.rows.map((r) => ({ label: r.label, value: r.value, mono: r.mono })),
      notice: { title: h.agent.notice.title, text: h.agent.notice.text },
    },
  }
}

/**
 * Health over HTTP: the screen from `getHealth`, which is not available without an agent and while
 * replaying (the server's `not_configured`, in its words), and the overview's clause.
 */
export function createHttpHealth(deps: HealthDeps = {}): HealthApi {
  const send: typeof fetch = (input, init) => (deps.fetch ?? globalThis.fetch)(input, init)
  const http = createApi(send)
  return {
    async overview() {
      return { clause: toSentence(unwrap('health', await http.GET('/api/v1/health/overview')).clause) }
    },
    async report() {
      return toView(unwrap('health', await http.GET('/api/v1/health')))
    },
  }
}
