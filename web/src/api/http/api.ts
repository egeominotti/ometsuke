import createClient from 'openapi-fetch'
import type { paths } from '../generated/schema'

/** The header that carries the run's mutation token on a request that changes something. */
export const TOKEN_HEADER = 'Ometsuke-Token'

const READS = new Set(['GET', 'HEAD', 'OPTIONS'])

/**
 * The run's mutation token, which the server writes into the page it serves and changes on every
 * start; empty on a page without it (the fixtures, the dev server). A reload brings the new one.
 */
export function pageToken(page: Document | undefined = globalThis.document): string {
  return page?.querySelector<HTMLMetaElement>('meta[name="ometsuke-token"]')?.content ?? ''
}

/**
 * The API of the page's own origin; a request that changes something carries the token. The header
 * is set in the fetch it is handed, not in a middleware, which would delay every request by a turn.
 */
export function createApi(send: typeof fetch, token: () => string = pageToken) {
  const signed: typeof fetch = (input, init) => {
    const method = init?.method ?? (input instanceof Request ? input.method : 'GET')
    const value = READS.has(method.toUpperCase()) ? '' : token()
    if (value === '') return send(input, init)
    const request = new Request(input, init)
    request.headers.set(TOKEN_HEADER, value)
    return send(request)
  }
  // A Request needs an absolute URL; the page's own origin is the only one used.
  return createClient<paths>({ baseUrl: globalThis.location?.origin ?? 'http://localhost', fetch: signed })
}
