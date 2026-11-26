import type { UsageFilter } from '../api/client'
import type { components } from '../api/generated/schema'

type S = components['schemas']
const empty: S['ModelUsageTotals'] = { calls: 0, latency_samples: 0, incomplete_cost_calls: 0, http_attempts: 0, retries: 0, failures: 0, duration_ms: 0, reported_input_tokens: 0, reported_output_tokens: 0,
  estimated_input_tokens: 0, estimated_output_tokens: 0, unknown_input_calls: 0, unknown_output_calls: 0, estimated_cost_micros: 0 }
const analyst = { protocol: 'openai-chat', model: 'local-analyst', operation: 'section-question' }
const judge = { protocol: 'jev', model: 'jev-1', operation: 'judgment' }
const recent: S['ModelUsageAttempt'][] = [
  { ...analyst, started_at: '2026-11-25T14:02:10Z', outcome: 'success', duration_known: true, cost_complete: true, http_attempts: 1, retries: 0, duration_ms: 240, input_tokens: 120, input_source: 'reported', output_tokens: 36, output_source: 'reported', estimated_cost_micros: 600 },
  { ...judge, started_at: '2026-11-25T13:58:42Z', outcome: 'success', duration_known: true, cost_complete: true, http_attempts: 1, retries: 0, duration_ms: 90, input_tokens: 64, input_source: 'estimated', output_tokens: 1, output_source: 'estimated', estimated_cost_micros: 250 },
  { ...analyst, started_at: '2026-11-25T13:46:23Z', outcome: 'upstream-error', duration_known: true, cost_complete: false, http_attempts: 2, retries: 1, duration_ms: 120, input_tokens: 0, input_source: 'unknown', output_tokens: 0, output_source: 'unknown', estimated_cost_micros: 250 },
]

export function fixtureModelUsage(from: string, to: string, filters: UsageFilter = {}): Promise<S['ModelUsageReport']> {
  const base = { from, to, retention_days: 90 }
  if (from > '2026-11-25' || to < '2026-11-25') return Promise.resolve({ ...base, totals: empty, groups: [], recent: [] })
  const groups = [
    { ...analyst, totals: { ...empty, calls: 2, latency_samples: 2, http_attempts: 3, retries: 1, failures: 1, duration_ms: 360, reported_input_tokens: 120, reported_output_tokens: 36, unknown_input_calls: 1, unknown_output_calls: 1, estimated_cost_micros: 850, incomplete_cost_calls: 1 } },
    { ...judge, totals: { ...empty, calls: 1, latency_samples: 1, http_attempts: 1, duration_ms: 90, estimated_input_tokens: 64, estimated_output_tokens: 1, estimated_cost_micros: 250 } },
  ]
  const matches = (row: S['ModelUsageAttempt'] | S['ModelUsageGroup']) => (!filters.protocol || row.protocol === filters.protocol)
    && (!filters.model || row.model === filters.model) && (!filters.operation || row.operation === filters.operation)
  const selected = groups.filter(matches)
  const totals = { ...empty }
  for (const group of selected) {
    for (const key of Object.keys(totals) as (keyof typeof totals)[]) totals[key] += group.totals[key]
  }
  return Promise.resolve({ ...base, totals, groups: selected, recent: recent.filter(matches) })
}
