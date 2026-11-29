import createClient from 'openapi-fetch'
import { MissingTokenError } from '../client'
import type { paths } from '../generated/schema'
import { withRemoteNodeScope } from '../nodeScope'
import { SESSION_READY, SESSION_TOKEN_KEY } from '../session'

/** The header that carries the run's mutation token on a request that changes something. */
export const TOKEN_HEADER = 'Ometsuke-Token'

const READS = new Set(['GET', 'HEAD', 'OPTIONS'])
const PARAM = 'k'
const SPELLING = /^[A-Za-z0-9_-]{16,128}$/

/** Runs `access` on a storage of the page, or answers `fallback` when the browser refuses it. */
function stored<T>(access: () => T, fallback: T): T {
  try {
    return access()
  } catch {
    return fallback
  }
}

/** What became of a link's token: `kept`, it is this run's; `refused`, it is not, and nothing held was replaced. */
export type LinkOutcome = 'none' | 'kept' | 'refused'

/** The guarded no-op of the API: 204 when `token` is this run's, 403 `forbidden_token` otherwise. */
async function isThisRunsToken(send: typeof fetch, origin: string, token: string): Promise<boolean> {
  try {
    const response = await send(
      new Request(`${origin}/api/v1/session`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json', [TOKEN_HEADER]: token },
        body: '{}',
      }),
    )
    await response.body?.cancel()
    return response.status === 204
  } catch {
    return false
  }
}

/**
 * Takes the run's mutation token from the operator link Ometsuke issued at startup
 * (`http://<listen>/#k=<token>`): removes `k` from the address at once, leaving the rest of the
 * fragment as it was, then asks the API whether the token is this run's, and only then keeps it in
 * the session and the browser storage of this origin, replacing the one held. A token that is not
 * this run's is refused and replaces nothing, so a page that opens a link of its own with a token it
 * made up cannot take the place of one that works. The fragment never reaches a server, and no page
 * or answer carries the token.
 */
export async function captureToken(win: Window = window, send: typeof fetch = (input, init) => win.fetch(input, init)): Promise<LinkOutcome> {
  const hash = win.location.hash.replace(/^#/, '')
  if (!/(^|&)k=/.test(hash)) return 'none'
  const params = new URLSearchParams(hash)
  const token = params.get(PARAM) ?? ''
  params.delete(PARAM)
  const rest = params.toString()
  const { pathname, search, origin } = win.location
  win.history.replaceState(win.history.state, '', `${pathname}${search}${rest === '' ? '' : `#${rest}`}`)
  if (!SPELLING.test(token) || !(await isThisRunsToken(send, origin, token))) return 'refused'
  for (const storage of [win.sessionStorage, win.localStorage]) stored(() => storage.setItem(SESSION_TOKEN_KEY, token), undefined)
  win.dispatchEvent(new Event(SESSION_READY))
  return 'kept'
}

/**
 * Captures the token now and whenever the fragment changes: opening the new link of a restarted
 * Ometsuke in a tab already on the console only changes the fragment, and reloads nothing. A link
 * whose token is refused calls `onRefused`. Returns the function that stops watching.
 */
export function watchToken(win: Window = window, onRefused: () => void = () => undefined, send?: typeof fetch): () => void {
  const capture = () =>
    void captureToken(win, send).then((outcome) => {
      if (outcome === 'refused') onRefused()
    })
  capture()
  win.addEventListener('hashchange', capture)
  return () => win.removeEventListener('hashchange', capture)
}

/** The token the console holds: this session's, else the one this browser kept; '' when it holds none. */
export function heldToken(win: Window = window): string {
  for (const storage of [win.sessionStorage, win.localStorage]) {
    const token = stored(() => storage.getItem(SESSION_TOKEN_KEY), null)
    if (token !== null && SPELLING.test(token)) return token
  }
  return ''
}

/** Whether the current page is backed by an authenticated OIDC or token session (no loopback operator token needed). */
let sessionAuthenticated = false

export function setSessionAuthenticated(active: boolean): void {
  sessionAuthenticated = active
}

export function isSessionAuthenticated(): boolean {
  return sessionAuthenticated
}

/**
 * The API of the page's own origin; a request that changes something carries the token, and without
 * one (unless an OIDC/token session is active) it is not sent: it rejects with `MissingTokenError`.
 * The header is set in the fetch it is handed, not in a middleware, which would delay every request by a turn.
 */
export function createApi(send: typeof fetch, token: () => string = heldToken, allowSession: () => boolean = isSessionAuthenticated) {
  const signed: typeof fetch = (input, init) => {
    const method = init?.method ?? (input instanceof Request ? input.method : 'GET')
    if (READS.has(method.toUpperCase())) return send(withRemoteNodeScope(input), init)
    const value = token()
    if (value === '') {
      if (allowSession()) return send(input, init)
      return Promise.reject(new MissingTokenError())
    }
    const request = new Request(input, init)
    request.headers.set(TOKEN_HEADER, value)
    return send(request)
  }
  // A Request needs an absolute URL; the page's own origin is the only one used.
  return createClient<paths>({ baseUrl: globalThis.location?.origin ?? 'http://localhost', fetch: signed })
}
