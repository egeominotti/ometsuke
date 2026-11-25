import createClient from 'openapi-fetch'
import { MissingTokenError } from '../client'
import type { paths } from '../generated/schema'

/** The header that carries the run's mutation token on a request that changes something. */
export const TOKEN_HEADER = 'Ometsuke-Token'

const READS = new Set(['GET', 'HEAD', 'OPTIONS'])
const KEY = 'ometsuke-token'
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

/**
 * Takes the run's mutation token from the link Ometsuke printed when it started
 * (`http://<listen>/#k=<token>`): keeps it in the session and the browser storage of this origin, and
 * removes `k` from the address, leaving the rest of the fragment as it was. The fragment never reaches
 * a server, and no page or answer carries the token.
 */
export function captureToken(win: Window = window): void {
  const hash = win.location.hash.replace(/^#/, '')
  if (!/(^|&)k=/.test(hash)) return
  const params = new URLSearchParams(hash)
  const token = params.get(PARAM) ?? ''
  params.delete(PARAM)
  if (SPELLING.test(token)) {
    for (const storage of [win.sessionStorage, win.localStorage]) stored(() => storage.setItem(KEY, token), undefined)
  }
  const rest = params.toString()
  const { pathname, search } = win.location
  win.history.replaceState(win.history.state, '', `${pathname}${search}${rest === '' ? '' : `#${rest}`}`)
}

/**
 * Captures the token now and whenever the fragment changes: opening the new link of a restarted
 * Ometsuke in a tab already on the console only changes the fragment, and reloads nothing. Returns
 * the function that stops watching.
 */
export function watchToken(win: Window = window): () => void {
  const capture = () => captureToken(win)
  capture()
  win.addEventListener('hashchange', capture)
  return () => win.removeEventListener('hashchange', capture)
}

/** The token the console holds: this session's, else the one this browser kept; '' when it holds none. */
export function heldToken(win: Window = window): string {
  for (const storage of [win.sessionStorage, win.localStorage]) {
    const token = stored(() => storage.getItem(KEY), null)
    if (token !== null && SPELLING.test(token)) return token
  }
  return ''
}

/**
 * The API of the page's own origin; a request that changes something carries the token, and without
 * one it is not sent: it rejects with `MissingTokenError`. The header is set in the fetch it is
 * handed, not in a middleware, which would delay every request by a turn.
 */
export function createApi(send: typeof fetch, token: () => string = heldToken) {
  const signed: typeof fetch = (input, init) => {
    const method = init?.method ?? (input instanceof Request ? input.method : 'GET')
    if (READS.has(method.toUpperCase())) return send(input, init)
    const value = token()
    if (value === '') return Promise.reject(new MissingTokenError())
    const request = new Request(input, init)
    request.headers.set(TOKEN_HEADER, value)
    return send(request)
  }
  // A Request needs an absolute URL; the page's own origin is the only one used.
  return createClient<paths>({ baseUrl: globalThis.location?.origin ?? 'http://localhost', fetch: signed })
}
