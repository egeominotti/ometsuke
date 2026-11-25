import { NotAvailableError, type Why } from '../client'
import type { AgentApi } from '../pending/agent'
import { createApi } from './api'
import { unwrap } from './problem'

/**
 * What the filter says when no agent is read (contract section 2). The server writes these words
 * too, in `internal/app/agent/words.go`, whose test checks that this copy is the same.
 */
const NOT_CONNECTED: Why = {
  heading: 'Not connected to Tetragon',
  text: 'Start Ometsuke with -tetragon unix:///var/run/tetragon/tetragon.sock, or connect from the first run screen. Nothing is enforced from here until then.',
}
const REPLAYING: Why = {
  heading: 'This instance replays a recording',
  text: 'A recording has no kernel behind it, so there is nothing to list, load, switch or measure. Start Ometsuke with -tetragon instead of -replay.',
}

export interface AgentDeps {
  fetch?: typeof fetch
}

/**
 * The agent over HTTP. `filter` reads `getAgent` and answers its filter only while connected; in any
 * other state it is the area's `NotAvailableError`. `connect` posts the socket and rejects with the
 * problem the server answered, or with `MissingTokenError` when the console holds no token.
 */
export function createHttpAgent(deps: AgentDeps = {}): AgentApi {
  const send: typeof fetch = (input, init) => (deps.fetch ?? globalThis.fetch)(input, init)
  const http = createApi(send)
  return {
    async filter() {
      const agent = unwrap('agent', await http.GET('/api/v1/agent'))
      if (agent.state === 'connected') return agent.filter
      throw new NotAvailableError('agent', agent.state === 'replay' ? REPLAYING : NOT_CONNECTED)
    },
    async connect(socket) {
      const answer = await http.POST('/api/v1/agent/connect', { body: { socket } })
      if (answer.response.status === 204) return
      unwrap('agent', answer)
    },
  }
}
