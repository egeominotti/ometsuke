import type { HealthApi } from '../api/pending/health'

/** The health's clause of the Overview mockup (Main:32). */
export const fixtureHealth: HealthApi = {
  overview: () => Promise.resolve({ clause: [{ tone: 'success', text: 'None were lost.' }] }),
}
