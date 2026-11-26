import type { SettingsApi } from '../pending/settings'
import { createApi } from './api'
import { unwrap } from './problem'

export function createHttpSettings(deps: { fetch?: typeof fetch } = {}): SettingsApi {
  const http = createApi((input, init) => (deps.fetch ?? globalThis.fetch)(input, init))
  return {
    async providers() {
      return unwrap('settings', await http.GET('/api/v1/settings/providers', { cache: 'no-store' }))
    },
    async saveProviders(body) {
      return unwrap('settings', await http.PUT('/api/v1/settings/providers', { body }))
    },
    async read() {
      const view = unwrap('settings', await http.GET('/api/v1/settings'))
      const { budget_percent, when_out, when_out_note, ...thresholds } = view.judgment
      return {
        links: view.links,
        linksNote: view.links_note,
        judgment: { ...thresholds, budgetPercent: budget_percent, whenOut: when_out, whenOutNote: when_out_note },
        access: view.access,
      }
    },
  }
}
