import type { AgentApi } from '../api/pending/agent'

/** The filter of the Events mockup (Events:37); connecting succeeds and changes nothing. */
export const fixtureAgent: AgentApi = {
  filter: () => Promise.resolve("process.docker.startsWith('9c41') && process.in_init_tree"),
  connect: () => Promise.resolve(),
}
