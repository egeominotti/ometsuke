import { beforeEach, describe, expect, it, vi } from 'vitest'
import { MissingTokenError } from '../client'
import { watchSession } from '../session'
import { captureToken, createApi, heldToken, TOKEN_HEADER, watchToken } from './api'

type Loose = { POST(path: string, init: { body: unknown }): Promise<unknown>; GET(path: string): Promise<unknown> }

const TOKEN = 'Q2VYHBRK7TZ3M5XWJ4DNPAFLC6'

function sent() {
  const fetch = vi.fn((input: Request) => {
    void input
    return Promise.resolve(new Response(null, { status: 204 }))
  })
  return { fetch, request: () => fetch.mock.calls.at(-1)?.[0] as Request }
}

/** Opens the address `to` on the page, as a link would. */
function arrive(to: string) {
  window.history.replaceState(null, '', to)
}

beforeEach(() => {
  sessionStorage.clear()
  localStorage.clear()
  arrive('/')
})

/** The API's session check: 204 for the token of this run, 403 `forbidden_token` for any other. */
function session(run = TOKEN) {
  const fetch = vi.fn((input: Request) => {
    const ok = input.headers.get(TOKEN_HEADER) === run
    return Promise.resolve(
      ok
        ? new Response(null, { status: 204 })
        : new Response(JSON.stringify({ status: 403, code: 'forbidden_token', title: 'Console token refused' }), { status: 403 }),
    )
  })
  return { fetch, send: fetch as unknown as typeof globalThis.fetch }
}

describe('the token of the link', () => {
  it('is checked with the API, then kept in both storages; the address loses it at once', async () => {
    const { fetch, send } = session()
    arrive(`/events?kind=exec#k=${TOKEN}`)
    const outcome = captureToken(window, send)
    expect(window.location.pathname + window.location.search + window.location.hash).toBe('/events?kind=exec')
    expect(await outcome).toBe('kept')
    const check = fetch.mock.calls[0]?.[0] as Request
    expect(check.method).toBe('POST')
    expect(new URL(check.url).pathname).toBe('/api/v1/session')
    expect(check.headers.get('content-type')).toBe('application/json')
    expect(await check.text()).toBe('{}')
    expect(sessionStorage.getItem('ometsuke-token')).toBe(TOKEN)
    expect(localStorage.getItem('ometsuke-token')).toBe(TOKEN)
    expect(heldToken()).toBe(TOKEN)
  })

  it('leaves the rest of a fragment where it was, and a fragment without it alone', async () => {
    const { fetch, send } = session()
    arrive(`/policies#k=${TOKEN}&section=hooks`)
    expect(await captureToken(window, send)).toBe('kept')
    expect(window.location.hash).toBe('#section=hooks')
    arrive('/policies#hooks')
    expect(await captureToken(window, send)).toBe('none')
    expect(window.location.hash).toBe('#hooks')
    expect(fetch).toHaveBeenCalledOnce()
    expect(heldToken()).toBe(TOKEN)
  })

  it('replaces the token held with a new one the API accepts', async () => {
    localStorage.setItem('ometsuke-token', 'OLDOLDOLDOLDOLDOLDOLDOLDOL')
    sessionStorage.setItem('ometsuke-token', 'OLDOLDOLDOLDOLDOLDOLDOLDOL')
    arrive(`/#k=${TOKEN}`)
    expect(await captureToken(window, session().send)).toBe('kept')
    expect(sessionStorage.getItem('ometsuke-token')).toBe(TOKEN)
    expect(localStorage.getItem('ometsuke-token')).toBe(TOKEN)
  })

  it('refuses a token the API refuses, and keeps the one it holds', async () => {
    sessionStorage.setItem('ometsuke-token', TOKEN)
    localStorage.setItem('ometsuke-token', TOKEN)
    arrive('/#k=AAAAAAAAAAAAAAAAAAAAAAAAAA')
    expect(await captureToken(window, session().send)).toBe('refused')
    expect(window.location.hash).toBe('')
    expect(sessionStorage.getItem('ometsuke-token')).toBe(TOKEN)
    expect(localStorage.getItem('ometsuke-token')).toBe(TOKEN)
  })

  it('refuses a fragment that is not a token without asking, and a check that fails', async () => {
    const { fetch, send } = session()
    arrive('/#k=%22%3E%3Cscript%3E')
    expect(await captureToken(window, send)).toBe('refused')
    expect(fetch).not.toHaveBeenCalled()
    expect(window.location.hash).toBe('')
    arrive(`/#k=${TOKEN}`)
    expect(await captureToken(window, () => Promise.reject(new TypeError('Failed to fetch')))).toBe('refused')
    expect(heldToken()).toBe('')
  })

  it('takes a link opened on a page already open, which only changes the fragment, and says when it refuses one', async () => {
    const refused = vi.fn()
    const { send } = session()
    const stop = watchToken(window, refused, send)
    expect(heldToken()).toBe('')
    arrive(`/#k=${TOKEN}`)
    window.dispatchEvent(new HashChangeEvent('hashchange'))
    await vi.waitFor(() => expect(heldToken()).toBe(TOKEN))
    expect(window.location.hash).toBe('')
    arrive('/#k=BBBBBBBBBBBBBBBBBBBBBBBBBB')
    window.dispatchEvent(new HashChangeEvent('hashchange'))
    await vi.waitFor(() => expect(refused).toHaveBeenCalledOnce())
    expect(heldToken()).toBe(TOKEN)
    stop()
    arrive('/#k=LATERLATERLATERLATERLATER')
    window.dispatchEvent(new HashChangeEvent('hashchange'))
    await new Promise((resolve) => setTimeout(resolve, 10))
    expect(window.location.hash).toBe('#k=LATERLATERLATERLATERLATER')
    expect(heldToken()).toBe(TOKEN)
  })

  it('reads the session first, then the browser, and holds none on a page opened without the link', () => {
    expect(heldToken()).toBe('')
    localStorage.setItem('ometsuke-token', 'LOCALLOCALLOCALLOCALLOCAL1')
    expect(heldToken()).toBe('LOCALLOCALLOCALLOCALLOCAL1')
    sessionStorage.setItem('ometsuke-token', TOKEN)
    expect(heldToken()).toBe(TOKEN)
  })

  it('holds none when the browser refuses its storage', () => {
    const get = vi.spyOn(Storage.prototype, 'getItem').mockImplementation(() => {
      throw new DOMException('denied', 'SecurityError')
    })
    expect(heldToken()).toBe('')
    get.mockRestore()
  })

  it('replaces a stale session token when another tab stores a new token', () => {
    sessionStorage.setItem('ometsuke-token', 'OLDOLDOLDOLDOLDOLDOLDOLDOL')
    localStorage.setItem('ometsuke-token', TOKEN)
    const refresh = vi.fn()
    const stop = watchSession(refresh)
    window.dispatchEvent(new StorageEvent('storage', { key: 'ometsuke-token', newValue: TOKEN }))
    expect(heldToken()).toBe(TOKEN)
    expect(refresh).toHaveBeenCalledOnce()
    localStorage.removeItem('ometsuke-token')
    window.dispatchEvent(new StorageEvent('storage', { key: 'ometsuke-token', newValue: null }))
    expect(heldToken()).toBe('')
    stop()
  })
})

describe('the API of the page', () => {
  it('sends the token, as JSON, on a request that changes something, and never on a read', async () => {
    const { fetch, request } = sent()
    const http = createApi(fetch as unknown as typeof globalThis.fetch, () => TOKEN) as unknown as Loose
    await http.POST('/api/v1/decisions/0142/seal', { body: { verdict: 'approved', reason: 'seen' } })
    expect(request().method).toBe('POST')
    expect(request().headers.get(TOKEN_HEADER)).toBe(TOKEN)
    expect(request().headers.get('content-type')).toBe('application/json')
    await http.GET('/api/v1/entries')
    expect(request().method).toBe('GET')
    expect(request().headers.has(TOKEN_HEADER)).toBe(false)
  })

  it('sends nothing that changes something without a token, and says so', async () => {
    const { fetch } = sent()
    const http = createApi(fetch as unknown as typeof globalThis.fetch, () => '') as unknown as Loose
    await expect(http.POST('/api/v1/agent/connect', { body: { socket: 'unix:///run/t.sock' } })).rejects.toBeInstanceOf(MissingTokenError)
    expect(fetch).not.toHaveBeenCalled()
    await http.GET('/api/v1/entries')
    expect(fetch).toHaveBeenCalledOnce()
  })

  it('sends mutations without Ometsuke-Token when an OIDC/token session is active', async () => {
    const { fetch, request } = sent()
    const http = createApi(
      fetch as unknown as typeof globalThis.fetch,
      () => '',
      () => true,
    ) as unknown as Loose
    await http.POST('/api/v1/actions/execute', { body: { kind: 'kill-process', pid: 42, reason: 'confirmed' } })
    expect(request().method).toBe('POST')
    expect(request().headers.has(TOKEN_HEADER)).toBe(false)
  })
})
