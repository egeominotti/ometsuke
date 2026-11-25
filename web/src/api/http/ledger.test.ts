import { inspect } from 'node:util'
import { describe, expect, it, vi } from 'vitest'
import { NotAvailableError, ProblemError } from '../client'
import { NOT_CONNECTED } from '../testkit'
import { createUnavailable } from '../unavailable'
import { createHttpClient } from './client'

function json(body: unknown, init: ResponseInit & { type?: string } = {}): Response {
  return new Response(JSON.stringify(body), {
    status: init.status ?? 200,
    headers: { 'content-type': init.type ?? 'application/json' },
  })
}

function clientWith(answer: () => Response | Promise<Response>) {
  const fetch = vi.fn((input: Request | string | URL) => {
    void input
    return Promise.resolve(answer())
  })
  return { client: createHttpClient({ fetch: fetch as unknown as typeof globalThis.fetch }), fetch }
}

function requested(fetch: ReturnType<typeof vi.fn>): URL {
  const input = fetch.mock.calls[0]?.[0] as Request
  return new URL(input.url)
}

describe('the ledger over HTTP', () => {
  it('asks for entries with the query the contract names', async () => {
    const { client, fetch } = clientWith(() => json({ entries: [], next: null }))
    await client.ledger.entries({ kind: ['exec', 'exit'], minSeverity: 'medium', limit: 50 })
    const url = requested(fetch)
    expect(url.pathname + url.search).toBe('/api/v1/entries?kind=exec&kind=exit&min_severity=medium&limit=50')
  })

  it('sends container, policy and the cursor, and nothing that is unset', async () => {
    const { client, fetch } = clientWith(() => json({ entries: [], next: null }))
    await client.ledger.entries({ container: 'c1', policy: 'p&q', before: 'cur sor' })
    expect(requested(fetch).search).toBe('?container=c1&policy=p%26q&before=cur%20sor')
    const bare = clientWith(() => json({ entries: [], next: null }))
    await bare.client.ledger.entries({})
    expect(requested(bare.fetch).search).toBe('')
  })

  it('returns the page as the API sent it', async () => {
    const page = { entries: [], next: 'abc' }
    const { client } = clientWith(() => json(page))
    await expect(client.ledger.entries({})).resolves.toEqual(page)
  })

  it('a 400 problem document rejects with ProblemError carrying its title', async () => {
    const problem = { title: 'Invalid limit', status: 400, detail: 'limit must be at most 500' }
    const { client } = clientWith(() => json(problem, { status: 400, type: 'application/problem+json' }))
    const failure = await client.ledger.entries({ limit: 900 }).catch((e: unknown) => e)
    expect(failure).toBeInstanceOf(ProblemError)
    expect((failure as ProblemError).message).toBe('Invalid limit')
    expect((failure as ProblemError).problem).toEqual(problem)
  })

  it('a failed request rejects with an Error', async () => {
    const fetch = vi.fn(() => Promise.reject(new TypeError('network down')))
    const client = createHttpClient({ fetch: fetch as unknown as typeof globalThis.fetch })
    const failure = await client.ledger.entries({}).catch((e: unknown) => e)
    expect(failure).toBeInstanceOf(Error)
    expect(failure).not.toBeInstanceOf(ProblemError)
  })

  it('an answer that is not a problem document rejects with an Error naming the status', async () => {
    const { client } = clientWith(() => new Response('Bad gateway', { status: 502 }))
    const failure = await client.ledger.entries({}).catch((e: unknown) => e)
    expect(failure).toBeInstanceOf(Error)
    expect(failure).not.toBeInstanceOf(ProblemError)
    expect((failure as Error).message).toContain('502')
  })

  it('reads one entry, a tree and the density from their paths', async () => {
    const { client, fetch } = clientWith(() => json({}))
    await client.ledger.entry('a/b')
    expect(requested(fetch).pathname).toBe('/api/v1/entries/a%2Fb')
    const tree = clientWith(() => json({ roots: [], truncated: false }))
    await tree.client.ledger.tree('c 1')
    expect(requested(tree.fetch).pathname).toBe('/api/v1/containers/c%201/tree')
    const density = clientWith(() => json({ from: '', until: '', bucket_seconds: 30, total: 0, buckets: [] }))
    await density.client.ledger.density()
    expect(requested(density.fetch).pathname + requested(density.fetch).search).toBe('/api/v1/density')
  })

  it('a missing entry rejects with the 404 problem', async () => {
    const { client } = clientWith(() =>
      json({ title: 'Not found', status: 404 }, { status: 404, type: 'application/problem+json' }),
    )
    const failure = await client.ledger.entry('gone').catch((e: unknown) => e)
    expect(failure).toBeInstanceOf(ProblemError)
    expect((failure as ProblemError).problem.status).toBe(404)
  })

  it('containers() unwraps containers', async () => {
    const containers = [{ id: 'c1', name: 'billing-worker', image: 'x' }]
    const { client } = clientWith(() => json({ containers }))
    await expect(client.ledger.containers()).resolves.toEqual(containers)
  })

  it('passes the abort signal on', async () => {
    const seen: Request[] = []
    const fetch = vi.fn((input: Request) => {
      seen.push(input)
      return new Promise<Response>((_resolve, reject) => {
        input.signal.addEventListener('abort', () => reject(new DOMException('aborted', 'AbortError')))
      })
    })
    const client = createHttpClient({ fetch: fetch as unknown as typeof globalThis.fetch })
    const controller = new AbortController()
    const pending = client.ledger.entries({}, controller.signal).catch((e: unknown) => e)
    expect(seen[0]?.signal.aborted).toBe(false)
    controller.abort()
    expect(seen[0]?.signal.aborted).toBe(true)
    expect(await pending).toMatchObject({ name: 'AbortError' })
  })

  it('opens the stream on the URL it is given', () => {
    const opened: string[] = []
    const client = createHttpClient({
      openStream: (url) => {
        opened.push(url)
        return { addEventListener() {}, close() {}, readyState: 0 } as unknown as EventSource
      },
    })
    client.ledger.stream({ onEntry() {}, onStatus() {}, onReset() {}, onOpen() {} }).close()
    expect(opened).toEqual(['/api/v1/stream'])
  })

  it('answers the clock it was given', () => {
    const now = () => new Date('2026-11-25T14:02:30Z')
    expect(createHttpClient({ now }).now().toISOString()).toBe('2026-11-25T14:02:30.000Z')
  })
})

describe('the areas without a backend', () => {
  it('createUnavailable rejects any call with NotAvailableError naming the area and why', async () => {
    const api = createUnavailable<{ list(): Promise<string[]> }>('policies', NOT_CONNECTED)
    const failure = await api.list().catch((e: unknown) => e)
    expect(failure).toBeInstanceOf(NotAvailableError)
    expect((failure as NotAvailableError).area).toBe('policies')
    expect((failure as NotAvailableError).why).toEqual(NOT_CONNECTED)
  })

  it('printing, serialising or awaiting an area neither throws nor rejects', async () => {
    const api = createUnavailable<{ list(): Promise<string[]> }>('policies', NOT_CONNECTED)
    expect(JSON.stringify(api)).toBe('{}')
    // eslint-disable-next-line @typescript-eslint/no-base-to-string -- printing the area is the point
    expect(String(api)).toBe('[object Object]')
    expect(() => inspect(api)).not.toThrow()
    expect(() => expect(api).toBe(api)).not.toThrow()
    await expect(Promise.resolve(api)).resolves.toBe(api)
  })

  it('every area of the HTTP client that is not built yet says so', async () => {
    const client = createHttpClient()
    for (const area of ['desk', 'graphs', 'policies', 'settings'] as const) {
      const api = client[area] as unknown as { anything(): Promise<unknown> }
      const failure = await api.anything().catch((e: unknown) => e)
      expect(failure).toBeInstanceOf(NotAvailableError)
      expect((failure as NotAvailableError).why).toEqual({
        heading: 'Not built yet',
        text: 'This section arrives with a later task of the plan.',
      })
    }
    // The status area has its one method since the shell (Task 9); the rest of it is not a backend yet.
    expect(Object.keys(client.status)).toEqual(['instruments'])
    // The audit log is built (Task 7).
    expect(Object.keys(client.audit)).toEqual(['entries', 'exportTo'])
  })
})
