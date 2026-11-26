import { ProblemError, type ConsoleClient } from '../api/client'
import type { components } from '../api/generated/schema'

type View = components['schemas']['AutonomyView']
const off: View = {
  revision: '1', state: 'off', scope: '', operator: '', reason: '', detail: 'Activate a directory investigation to begin observing new executions.',
  target: '', observer_policy: '', monitor_policy: '', enforcement_policy: '', model: '', withheld: 0, blocked: 0,
  operator_available: true, agent_connected: true, targets: [], capacity: 4, saturated: false,
}
const path = '/tmp/review-tools/worker'
const target: View['targets'][number] = {
  state: 'review', target: path, detail: 'The monitor recorded a connection it would have refused.',
  monitor_policy: 'watch-worker', enforcement_policy: '', model: 'local-analyst', withheld: 1, blocked: 0,
}
export const fixtureReview: View = {
  ...off, revision: '2', state: 'review', scope: '/tmp/review-tools', operator: 'Operator', reason: 'Investigate unexpected connections.',
  detail: 'Review the proposed effect for this executable.', target: path, observer_policy: 'observe-review-tools',
  monitor_policy: target.monitor_policy, model: target.model, withheld: 1, targets: [target],
}

export function fixtureAutonomy(initial: View = off): ConsoleClient['autonomy'] {
  let view = initial
  let updates = 0
  const stale = () => Promise.reject<View>(new ProblemError({ status: 409, title: 'Review the current investigation.' }))
  return {
    read: () => Promise.resolve(view),
    update: (request) => {
      if (request.revision !== view.revision || !request.reason.trim() || request.scope !== request.confirm_scope
        || (request.action !== 'arm' && request.scope !== view.scope)) return stale()
      const revision = 'fixture-update-' + String(++updates)
      if (request.action === 'approve') {
        const selected = view.targets.find((item) => item.target === request.target && item.state === 'review')
        if (!selected || selected.target !== request.confirm_target || ['off', 'paused', 'cleanup'].includes(view.state)) return stale()
        const targets = view.targets.map((item) => item !== selected ? item : { ...item, state: 'enforcing' as const, detail: 'Operator-approved enforcement verified.', enforcement_policy: 'block-reviewed-executable' })
        view = { ...view, state: 'enforcing', revision, detail: 'Operator-approved socket protection is active.', targets }
      } else if (request.action === 'disarm' && view.state !== 'off') view = { ...off, revision }
      else if (request.action === 'arm' && view.state === 'off') view = { ...off, revision, state: 'observing', scope: request.scope,
        detail: 'Monitoring new executions and TCP connections in the selected directory.', operator: 'Operator', reason: request.reason, observer_policy: 'sample-socket-observer' }
      else return stale()
      return Promise.resolve(view)
    },
  }
}
