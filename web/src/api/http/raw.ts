import { MissingTokenError } from '../client'
import { withRemoteNodeScope } from '../nodeScope'
import { heldToken, isSessionAuthenticated } from './api'
import { parseResponseError } from './problem'

const TOKEN_HEADER = 'Ometsuke-Token'

/** Fetches JSON from a hub or remote-node-scoped API path with same-origin credentials and ProblemError parsing. */
export async function getRawJSON<T>(path: string, opts: { scoped?: boolean; signal?: AbortSignal } = {}): Promise<T> {
  const target = opts.scoped ? withRemoteNodeScope(path) : path
  const res = await fetch(target, {
    headers: { Accept: 'application/json' },
    credentials: 'same-origin',
    signal: opts.signal,
  })
  if (!res.ok) throw await parseResponseError(res, `${path} failed (${String(res.status)})`)
  return (await res.json()) as T
}

/** Sends an authenticated mutating JSON request, failing fast with MissingTokenError when neither operator link nor OIDC/token session is active. */
export async function mutateRawJSON<T>(
  method: 'POST' | 'DELETE' | 'PUT',
  path: string,
  body?: unknown,
  opts: { signal?: AbortSignal } = {},
): Promise<T> {
  const tok = heldToken()
  if (tok === '' && !isSessionAuthenticated()) {
    throw new MissingTokenError()
  }
  const headers: Record<string, string> = {
    'Content-Type': 'application/json',
    Accept: 'application/json',
  }
  if (tok !== '') headers[TOKEN_HEADER] = tok
  const res = await fetch(path, {
    method,
    headers,
    credentials: 'same-origin',
    body: body !== undefined ? JSON.stringify(body) : '{}',
    signal: opts.signal,
  })
  if (!res.ok) throw await parseResponseError(res, `${method} ${path} failed (${String(res.status)})`)
  if (res.status === 204) return undefined as T
  return (await res.json()) as T
}
