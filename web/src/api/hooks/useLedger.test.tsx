import { act, renderHook } from '@testing-library/react'
import type { ReactNode } from 'react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { components } from '../generated/schema'
import { createHttpClient } from '../http/client'
import { ClientProvider } from '../provider'
import { FakeEventSource, makeEntry } from '../testkit'
import { useLedger } from './useLedger'

type Entry = components['schemas']['Entry']
type Answer = { entries: Entry[]; next: string | null }

const ids = (rows: Entry[]) => rows.map((r) => r.id)

/** A ledger whose list answers come from `answer`; every list request is recorded. */
function setup(answer: (url: URL) => Answer | Response = () => ({ entries: [makeEntry('a')], next: null })) {
  const requests: URL[] = []
  const fetch = vi.fn((input: Request) => {
    const url = new URL(input.url)
    requests.push(url)
    const out = answer(url)
    return Promise.resolve(out instanceof Response ? out : new Response(JSON.stringify(out), { headers: { 'content-type': 'application/json' } }))
  })
  const client = createHttpClient({
    fetch: fetch as unknown as typeof globalThis.fetch,
    openStream: FakeEventSource.open,
  })
  const wrapper = ({ children }: { children: ReactNode }) => <ClientProvider client={client}>{children}</ClientProvider>
  return { requests, wrapper, source: () => FakeEventSource.instances[0]! }
}

async function settle(ms = 20) {
  await act(async () => {
    for (let spent = 0; spent < ms; spent += 5) await vi.advanceTimersByTimeAsync(5)
  })
}

beforeEach(() => {
  vi.useFakeTimers()
  FakeEventSource.reset()
})
afterEach(() => {
  vi.useRealTimers()
})

describe('useLedger', () => {
  it('subscribes first, then lists the first 100 and shows them', async () => {
    const { requests, wrapper } = setup()
    const { result } = renderHook(() => useLedger({}), { wrapper })
    expect(FakeEventSource.instances).toHaveLength(1)
    expect(result.current.status).toBe('loading')
    await settle()
    expect(result.current.status).toBe('ready')
    expect(ids(result.current.rows)).toEqual(['a'])
    expect(requests).toHaveLength(1)
    expect(requests[0]!.pathname + requests[0]!.search).toBe('/api/v1/entries?limit=100')
  })

  it('asks for the limit it is given and shows no more rows than that', async () => {
    const six = Array.from({ length: 6 }, (_, i) => makeEntry(`e${i}`))
    const { requests, wrapper, source } = setup(() => ({ entries: six, next: null }))
    const { result } = renderHook(() => useLedger({}, { limit: 6 }), { wrapper })
    await settle()
    expect(requests[0]!.searchParams.get('limit')).toBe('6')
    act(() => source().entry(makeEntry('live')))
    expect(ids(result.current.rows)).toEqual(['live', 'e0', 'e1', 'e2', 'e3', 'e4'])
  })

  it('an entry from both paths appears once', async () => {
    const { wrapper, source } = setup(() => ({ entries: [makeEntry('x'), makeEntry('b')], next: null }))
    const { result } = renderHook(() => useLedger({}), { wrapper })
    act(() => source().entry(makeEntry('x')))
    await settle()
    act(() => source().entry(makeEntry('y')))
    act(() => source().entry(makeEntry('y')))
    act(() => source().entry(makeEntry('x')))
    expect(ids(result.current.rows)).toEqual(['y', 'x', 'b'])
  })

  it('prepends live entries without filters and does not ask again', async () => {
    const { requests, wrapper, source } = setup()
    const { result } = renderHook(() => useLedger({}), { wrapper })
    await settle()
    act(() => source().entry(makeEntry('n1')))
    act(() => source().entry(makeEntry('n2')))
    expect(ids(result.current.rows)).toEqual(['n2', 'n1', 'a'])
    await settle(1500)
    expect(requests).toHaveLength(1)
  })

  it('follows next to load older pages', async () => {
    const { requests, wrapper } = setup((url) =>
      url.searchParams.get('before') === 'c1'
        ? { entries: [makeEntry('old')], next: null }
        : { entries: [makeEntry('a')], next: 'c1' },
    )
    const { result } = renderHook(() => useLedger({}), { wrapper })
    await settle()
    expect(result.current.hasOlder).toBe(true)
    act(() => result.current.loadOlder())
    await settle()
    expect(ids(result.current.rows)).toEqual(['a', 'old'])
    expect(result.current.hasOlder).toBe(false)
    expect(requests.at(-1)!.searchParams.get('before')).toBe('c1')
  })

  it('filters refetch at most once a second', async () => {
    let page: Answer = { entries: [makeEntry('a')], next: null }
    const { requests, wrapper, source } = setup(() => page)
    const { result } = renderHook(() => useLedger({ kind: ['exec'] }), { wrapper })
    await settle()
    expect(requests).toHaveLength(1)
    expect(requests[0]!.searchParams.getAll('kind')).toEqual(['exec'])
    page = { entries: [makeEntry('n5'), makeEntry('a')], next: null }
    for (let i = 1; i <= 5; i++) {
      act(() => source().entry(makeEntry(`n${i}`)))
      await settle(60)
    }
    expect(ids(result.current.rows)).toEqual(['a'])
    expect(requests).toHaveLength(1)
    await settle(1000)
    expect(requests).toHaveLength(2)
    expect(ids(result.current.rows)).toEqual(['n5', 'a'])
    await settle(3000)
    expect(requests).toHaveLength(2)
    act(() => source().entry(makeEntry('n6')))
    await settle(1100)
    expect(requests).toHaveLength(3)
  })

  it('hold counts without showing', async () => {
    let page: Answer = { entries: [makeEntry('a')], next: null }
    const { requests, wrapper, source } = setup(() => page)
    const { result } = renderHook(() => useLedger({}), { wrapper })
    await settle()
    act(() => result.current.hold())
    expect(result.current.held).toBe(true)
    act(() => source().entry(makeEntry('h1')))
    act(() => source().entry(makeEntry('h2')))
    expect(result.current.waiting).toBe(2)
    expect(ids(result.current.rows)).toEqual(['a'])
    await settle(1500)
    expect(requests).toHaveLength(1)
    page = { entries: [makeEntry('h2'), makeEntry('h1'), makeEntry('a')], next: null }
    act(() => result.current.resume())
    await settle()
    expect(result.current.held).toBe(false)
    expect(result.current.waiting).toBe(0)
    expect(requests).toHaveLength(2)
    expect(ids(result.current.rows)).toEqual(['h2', 'h1', 'a'])
  })

  it('hold counts live entries of a filtered ledger too', async () => {
    const { requests, wrapper, source } = setup()
    const { result } = renderHook(() => useLedger({ minSeverity: 'high' }), { wrapper })
    await settle()
    act(() => result.current.hold())
    act(() => source().entry(makeEntry('h1')))
    await settle(1500)
    expect(result.current.waiting).toBe(1)
    expect(requests).toHaveLength(1)
  })

  it('the fresh buffer resets at 1,000', async () => {
    let page: Answer = { entries: [makeEntry('a')], next: null }
    const { requests, wrapper, source } = setup(() => page)
    const { result } = renderHook(() => useLedger({}), { wrapper })
    await settle()
    act(() => {
      for (let i = 0; i < 1000; i++) source().entry(makeEntry(`f${i}`))
    })
    expect(result.current.rows).toHaveLength(1001)
    expect(requests).toHaveLength(1)
    page = { entries: [makeEntry('top'), makeEntry('a')], next: null }
    act(() => source().entry(makeEntry('f1000')))
    expect(result.current.rows.length).toBeLessThanOrEqual(2)
    await settle()
    expect(requests).toHaveLength(2)
    expect(requests[1]!.searchParams.has('before')).toBe(false)
    expect(ids(result.current.rows)).toEqual(['top', 'a'])
  })

  it('reopening reads again from the top', async () => {
    const { requests, wrapper, source } = setup()
    const { result } = renderHook(() => useLedger({}), { wrapper })
    await settle()
    act(() => source().opens())
    await settle()
    expect(requests).toHaveLength(1)
    expect(result.current.live.state).toBe('live')
    act(() => source().fails(true))
    expect(result.current.live.state).toBe('reconnecting')
    await settle(1000)
    expect(FakeEventSource.instances).toHaveLength(2)
    act(() => FakeEventSource.instances[1]!.opens())
    await settle()
    expect(requests).toHaveLength(2)
    expect(result.current.live.state).toBe('live')
  })

  it('a reset reads again from the top', async () => {
    const { requests, wrapper, source } = setup()
    renderHook(() => useLedger({}), { wrapper })
    await settle()
    act(() => source().emit('reset', '{}'))
    await settle()
    expect(requests).toHaveLength(2)
  })

  it('a failed list is an error with retry', async () => {
    let failing = true
    const { requests, wrapper } = setup(() =>
      failing
        ? new Response(JSON.stringify({ title: 'Invalid limit', status: 400 }), {
            status: 400,
            headers: { 'content-type': 'application/problem+json' },
          })
        : { entries: [makeEntry('a')], next: null },
    )
    const { result } = renderHook(() => useLedger({}), { wrapper })
    await settle(400)
    expect(result.current.status).toBe('error')
    expect(result.current.message).toBe('Invalid limit')
    expect(result.current.rows).toEqual([])
    expect(requests).toHaveLength(1)
    failing = false
    act(() => result.current.retry())
    await settle()
    expect(result.current.status).toBe('ready')
    expect(ids(result.current.rows)).toEqual(['a'])
  })

  it('a failed network request is retried once, then an error', async () => {
    const client = createHttpClient({
      fetch: (() => Promise.reject(new TypeError('network down'))) as unknown as typeof globalThis.fetch,
      openStream: FakeEventSource.open,
    })
    const { result } = renderHook(() => useLedger({}), {
      wrapper: ({ children }) => <ClientProvider client={client}>{children}</ClientProvider>,
    })
    await settle(1000)
    expect(result.current.status).toBe('error')
    expect(result.current.message).toBe('network down')
  })

  it('closes the stream when the screen goes away', async () => {
    const { wrapper } = setup()
    const { unmount } = renderHook(() => useLedger({}), { wrapper })
    await settle()
    unmount()
    expect(FakeEventSource.instances.every((s) => s.closed)).toBe(true)
  })
})
