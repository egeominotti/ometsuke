import type { AgentApi } from '../api/pending/agent'

/** The filter of the Events mockup (Events:37). */
export const fixtureAgent: AgentApi = {
  filter: () => Promise.resolve("process.docker.startsWith('9c41') && process.in_init_tree"),
}
