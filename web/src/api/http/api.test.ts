import { beforeEach, describe, expect, it, vi } from 'vitest'
import { MissingTokenError } from '../client'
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

describe('the token of the link', () => {
  it('is taken from the fragment, kept in both storages, and removed from the address', () => {
    arrive(`/events?kind=exec#k=${TOKEN}`)
    captureToken()
    expect(sessionStorage.getItem('ometsuke-token')).toBe(TOKEN)
    expect(localStorage.getItem('ometsuke-token')).toBe(TOKEN)
    expect(window.location.pathname + window.location.search + window.location.hash).toBe('/events?kind=exec')
    expect(heldToken()).toBe(TOKEN)
  })

  it('leaves the rest of a fragment where it was, and a fragment without it alone', () => {
    arrive(`/policies#k=${TOKEN}&section=hooks`)
    captureToken()
    expect(window.location.hash).toBe('#section=hooks')
    arrive('/policies#hooks')
    captureToken()
    expect(window.location.hash).toBe('#hooks')
    expect(heldToken()).toBe(TOKEN)
  })

  it('takes a new link over the one kept, and refuses a fragment that is not a token', () => {
    localStorage.setItem('ometsuke-token', 'OLDOLDOLDOLDOLDOLDOLDOLDOL')
    arrive(`/#k=${TOKEN}`)
    captureToken()
    expect(heldToken()).toBe(TOKEN)
    arrive('/#k=%22%3E%3Cscript%3E')
    captureToken()
    expect(heldToken()).toBe(TOKEN)
    expect(window.location.hash).toBe('')
  })

  it('takes a link opened on a page already open, which only changes the fragment', () => {
    const stop = watchToken()
    expect(heldToken()).toBe('')
    arrive(`/#k=${TOKEN}`)
    window.dispatchEvent(new HashChangeEvent('hashchange'))
    expect(heldToken()).toBe(TOKEN)
    expect(window.location.hash).toBe('')
    stop()
    arrive('/#k=LATERLATERLATERLATERLATER')
    window.dispatchEvent(new HashChangeEvent('hashchange'))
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
})
