import { ProblemError, type ConsoleClient } from '../api/client'
import type { components } from '../api/generated/schema'

export function fixtureProtection(): ConsoleClient['protection'] {
  const candidate = { name: 'shadow-write-guard', binding: 'fixture-proof-1',
    scope: 'All selectors in the saved policy. Review its definition before arming.',
    effect: 'Refuse writes to the protected account file selected by this policy.' }
  let view: components['schemas']['ProtectionView'] = {
    revision: '1', state: 'manual', policy_name: '', operator: '', reason: '', detail: 'An operator reviews each proposed response.',
    trigger: 'A new live intervention withheld in watch mode on this exact policy load.', candidates: [candidate],
  }
  return {
    read: () => Promise.resolve(view),
    update: (request) => {
      if (request.revision !== view.revision || request.confirm_name !== request.policy_name || !request.reason.trim()
        || request.policy_name !== candidate.name || (request.mode === 'automatic' && request.binding !== candidate.binding)) {
        return Promise.reject(new ProblemError({ status: 409, title: 'Review the current protection profile.' }))
      }
      const armed = request.mode === 'automatic'
      view = { ...view, revision: String(Number(view.revision) + 1), state: armed ? 'armed' : 'manual', policy_name: armed ? candidate.name : '',
        reason: request.reason, operator: 'Operator', detail: armed ? 'Watching for new withheld interventions on the approved load.' : 'An operator reviews each proposed response.' }
      return Promise.resolve(view)
    },
  }
}
