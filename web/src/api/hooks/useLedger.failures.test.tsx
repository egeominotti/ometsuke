import { act, renderHook } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { createHttpClient } from '../http/client'
import { ClientProvider } from '../provider'
import { FakeEventSource, makeEntry } from '../testkit'
import { ids, settle, setup } from './ledgerHarness'
import { useLedger } from './useLedger'

beforeEach(() => {
  vi.useFakeTimers()
  FakeEventSource.reset()
})
afterEach(() => {
  vi.useRealTimers()
})

describe('useLedger failures and limits', () => {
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

  it('a failed network request is retried once, then an error in one product sentence', async () => {
    const attempts = vi.fn(() => Promise.reject(new TypeError('Failed to fetch')))
    const client = createHttpClient({
      fetch: attempts as unknown as typeof globalThis.fetch,
      openStream: FakeEventSource.open,
    })
    const { result } = renderHook(() => useLedger({}), {
      wrapper: ({ children }) => <ClientProvider client={client}>{children}</ClientProvider>,
    })
    await settle(1000)
    expect(attempts).toHaveBeenCalledTimes(2)
    expect(result.current.status).toBe('error')
    expect(result.current.message).toBe('Ometsuke did not answer. Try again.')
  })

  it('a failed reload keeps the rows on screen and says so', async () => {
    let fail = false
    const { wrapper, source } = setup(() =>
      fail ? new Response('down', { status: 502 }) : { entries: [makeEntry('a')], next: null },
    )
    const { result } = renderHook(() => useLedger({}), { wrapper })
    await settle()
    fail = true
    act(() => source().emit('reset', '{}'))
    await settle(1000)
    expect(result.current.status).toBe('ready')
    expect(ids(result.current.rows)).toEqual(['a'])
    expect(result.current.message).toBe('Ometsuke did not answer. Try again.')
    fail = false
    act(() => result.current.retry())
    await settle()
    expect(result.current.message).toBeUndefined()
  })

  it('a failed older page keeps the rows and says so', async () => {
    const { wrapper } = setup((url) =>
      url.searchParams.has('before')
        ? new Response('down', { status: 502 })
        : { entries: [makeEntry('a')], next: 'c1' },
    )
    const { result } = renderHook(() => useLedger({}), { wrapper })
    await settle()
    act(() => result.current.loadOlder())
    await settle(1000)
    expect(ids(result.current.rows)).toEqual(['a'])
    expect(result.current.status).toBe('ready')
    expect(result.current.message).toBe('Ometsuke did not answer. Try again.')
  })

  it('shows every row when the limit is a page or more', async () => {
    const { wrapper, source } = setup(() => ({ entries: [makeEntry('a'), makeEntry('b'), makeEntry('c')], next: null }))
    const { result } = renderHook(() => useLedger({}, { limit: 150 }), { wrapper })
    await settle()
    act(() => source().entry(makeEntry('n')))
    expect(ids(result.current.rows)).toEqual(['n', 'a', 'b', 'c'])
  })

})
