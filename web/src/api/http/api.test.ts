import { describe, expect, it, vi } from 'vitest'
import { createApi, pageToken, TOKEN_HEADER } from './api'

type Loose = { POST(path: string, init: { body: unknown }): Promise<unknown>; GET(path: string): Promise<unknown> }

function sent() {
  const fetch = vi.fn((input: Request) => {
    void input
    return Promise.resolve(new Response(null, { status: 204 }))
  })
  return { fetch, request: () => fetch.mock.calls.at(-1)?.[0] as Request }
}

describe('the API of the page', () => {
  it('reads the token from the page and finds none on a page without it', () => {
    const page = document.implementation.createHTMLDocument('console')
    expect(pageToken(page)).toBe('')
    const meta = page.createElement('meta')
    meta.name = 'ometsuke-token'
    meta.content = 'Q2VYHBRK7TZ3M5XWJ4DNPAFLC6'
    page.head.append(meta)
    expect(pageToken(page)).toBe('Q2VYHBRK7TZ3M5XWJ4DNPAFLC6')
  })

  it('sends the token, as JSON, on a request that changes something, and never on a read', async () => {
    const { fetch, request } = sent()
    const http = createApi(fetch as unknown as typeof globalThis.fetch, () => 'Q2VYHBRK7TZ3M5XWJ4DNPAFLC6') as unknown as Loose
    await http.POST('/api/v1/decisions/0142/seal', { body: { verdict: 'approved', reason: 'seen' } })
    expect(request().method).toBe('POST')
    expect(request().headers.get(TOKEN_HEADER)).toBe('Q2VYHBRK7TZ3M5XWJ4DNPAFLC6')
    expect(request().headers.get('content-type')).toBe('application/json')
    await http.GET('/api/v1/entries')
    expect(request().method).toBe('GET')
    expect(request().headers.has(TOKEN_HEADER)).toBe(false)
  })

  it('sends no token header when the page has none', async () => {
    const { fetch, request } = sent()
    const http = createApi(fetch as unknown as typeof globalThis.fetch, () => '') as unknown as Loose
    await http.POST('/api/v1/agent/connect', { body: { socket: 'unix:///run/t.sock' } })
    expect(request().headers.has(TOKEN_HEADER)).toBe(false)
  })
})
