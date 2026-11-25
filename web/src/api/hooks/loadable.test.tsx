import { act, renderHook, waitFor } from '@testing-library/react'
import type { ReactNode } from 'react'
import { describe, expect, it, vi } from 'vitest'
import { createFixtureClient } from '../../fixtures/client'
import type { ConsoleClient } from '../client'
import { NotAvailableError, ProblemError } from '../client'
import type { components } from '../generated/schema'
import { ClientProvider } from '../provider'
import { makeEntry, NOT_CONNECTED } from '../testkit'
import { useContainers } from './useContainers'
import { useDensity } from './useDensity'
import { useEntry } from './useEntry'
import { usePending } from './usePending'
import { useTree } from './useTree'

function wrap(client: ConsoleClient) {
  return ({ children }: { children: ReactNode }) => <ClientProvider client={client}>{children}</ClientProvider>
}

function withLedger(over: Partial<ConsoleClient['ledger']>): ConsoleClient {
  const base = createFixtureClient()
  return { ...base, ledger: { ...base.ledger, ...over } }
}

describe('usePending', () => {
  it('gives unavailable for NotAvailableError and asks once', async () => {
    const load = vi.fn(() => Promise.reject(new NotAvailableError('policies', NOT_CONNECTED)))
    const { result, rerender } = renderHook(() => usePending(['policies'], load), {
      wrapper: wrap(createFixtureClient()),
    })
    expect(result.current).toEqual({ status: 'loading' })
    await waitFor(() => expect(result.current).toEqual({ status: 'unavailable', area: 'policies', why: NOT_CONNECTED }))
    rerender()
    await new Promise((r) => setTimeout(r, 50))
    expect(load).toHaveBeenCalledTimes(1)
  })

  it('gives ready with the data', async () => {
    const { result } = renderHook(() => usePending(['x'], () => Promise.resolve(42)), {
      wrapper: wrap(createFixtureClient()),
    })
    await waitFor(() => expect(result.current).toEqual({ status: 'ready', data: 42 }))
  })

  it('gives error with a working retry for any other failure', async () => {
    let calls = 0
    const load = vi.fn(() => (++calls < 3 ? Promise.reject(new Error('boom')) : Promise.resolve('fine')))
    const { result } = renderHook(() => usePending(['flaky'], load), { wrapper: wrap(createFixtureClient()) })
    await waitFor(() => expect(result.current.status).toBe('error'), { timeout: 2000 })
    if (result.current.status !== 'error') throw new Error('unreachable')
    expect(result.current.message).toBe('Ometsuke did not answer. Try again.')
    act(() => (result.current as { retry(): void }).retry())
    await waitFor(() => expect(result.current).toEqual({ status: 'ready', data: 'fine' }), { timeout: 2000 })
  })

  it('hands the client to the loader', async () => {
    const client = createFixtureClient()
    const { result } = renderHook(() => usePending(['now'], (c) => Promise.resolve(c.now().toISOString())), {
      wrapper: wrap(client),
    })
    await waitFor(() => expect(result.current).toEqual({ status: 'ready', data: '2026-11-25T14:02:30.000Z' }))
  })
})

describe('useEntry', () => {
  it('goes loading then ready', async () => {
    const detail = { entry: makeEntry('a') } as components['schemas']['EntryDetail']
    const entry = vi.fn(() => Promise.resolve(detail))
    const { result } = renderHook(() => useEntry('a'), { wrapper: wrap(withLedger({ entry })) })
    expect(result.current).toEqual({ status: 'loading' })
    await waitFor(() => expect(result.current).toEqual({ status: 'ready', data: detail }))
    expect(entry).toHaveBeenCalledWith('a', expect.anything())
  })

  it('stays loading and asks nothing without an id', async () => {
    const entry = vi.fn()
    const { result } = renderHook(() => useEntry(undefined), { wrapper: wrap(withLedger({ entry })) })
    await new Promise((r) => setTimeout(r, 30))
    expect(result.current).toEqual({ status: 'loading' })
    expect(entry).not.toHaveBeenCalled()
  })

  it('a 404 gives the message of a missing entry and is not retried', async () => {
    const entry = vi.fn(() => Promise.reject(new ProblemError({ title: 'Not found', status: 404 })))
    const { result } = renderHook(() => useEntry('gone'), { wrapper: wrap(withLedger({ entry })) })
    await waitFor(() => expect(result.current.status).toBe('error'))
    expect(result.current).toMatchObject({ message: 'This entry is no longer in the ledger.' })
    expect(entry).toHaveBeenCalledTimes(1)
  })

  it('any other problem shows its title', async () => {
    const entry = vi.fn(() => Promise.reject(new ProblemError({ title: 'Internal error', status: 500 })))
    const { result } = renderHook(() => useEntry('a'), { wrapper: wrap(withLedger({ entry })) })
    await waitFor(() => expect(result.current).toMatchObject({ status: 'error', message: 'Internal error' }))
  })
})

describe('useTree, useContainers and useDensity', () => {
  it('useTree reads the tree of a container', async () => {
    const tree = { roots: [], truncated: false }
    const spy = vi.fn(() => Promise.resolve(tree))
    const { result } = renderHook(() => useTree('c1'), { wrapper: wrap(withLedger({ tree: spy })) })
    await waitFor(() => expect(result.current).toEqual({ status: 'ready', data: tree }))
    expect(spy).toHaveBeenCalledWith('c1', expect.anything())
  })

  it('useTree without a container stays loading', () => {
    const spy = vi.fn()
    const { result } = renderHook(() => useTree(undefined), { wrapper: wrap(withLedger({ tree: spy })) })
    expect(result.current).toEqual({ status: 'loading' })
    expect(spy).not.toHaveBeenCalled()
  })

  it('useContainers lists the containers', async () => {
    const containers = [{ id: 'c1', name: 'billing-worker', image: 'x' }]
    const { result } = renderHook(() => useContainers(), {
      wrapper: wrap(withLedger({ containers: () => Promise.resolve(containers) })),
    })
    await waitFor(() => expect(result.current).toEqual({ status: 'ready', data: containers }))
  })

  it('a failed later read keeps the data on screen and carries the failure', async () => {
    vi.useFakeTimers()
    try {
      const density = { from: '', until: '', bucket_seconds: 30, total: 0, buckets: [] }
      let calls = 0
      const spy = vi.fn(() => (++calls === 1 ? Promise.resolve(density) : Promise.reject(new TypeError('Load failed'))))
      const { result } = renderHook(() => useDensity(), { wrapper: wrap(withLedger({ density: spy })) })
      await act(() => vi.advanceTimersByTimeAsync(10))
      await act(() => vi.advanceTimersByTimeAsync(31_000))
      expect(result.current).toMatchObject({
        status: 'ready',
        data: density,
        failure: { message: 'Ometsuke did not answer. Try again.' },
      })
    } finally {
      vi.useRealTimers()
    }
  })

  it('any other failure than a problem document reads as one sentence', async () => {
    const entry = vi.fn(() => Promise.reject(new Error('The API answered 502')))
    const { result } = renderHook(() => useEntry('a'), { wrapper: wrap(withLedger({ entry })) })
    await waitFor(() => expect(result.current.status).toBe('error'), { timeout: 2000 })
    expect(result.current).toMatchObject({ message: 'Ometsuke did not answer. Try again.' })
  })

  it('useDensity is read again every 30 seconds', async () => {
    vi.useFakeTimers()
    try {
      const density = { from: '', until: '', bucket_seconds: 30, total: 0, buckets: [] }
      const spy = vi.fn(() => Promise.resolve(density))
      const { result } = renderHook(() => useDensity(), { wrapper: wrap(withLedger({ density: spy })) })
      await act(() => vi.advanceTimersByTimeAsync(10))
      expect(result.current).toEqual({ status: 'ready', data: density })
      expect(spy).toHaveBeenCalledTimes(1)
      await act(() => vi.advanceTimersByTimeAsync(29_000))
      expect(spy).toHaveBeenCalledTimes(1)
      await act(() => vi.advanceTimersByTimeAsync(1_100))
      expect(spy).toHaveBeenCalledTimes(2)
    } finally {
      vi.useRealTimers()
    }
  })
})
