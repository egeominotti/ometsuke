import { QueryClient, QueryClientProvider, useQuery } from '@tanstack/react-query'
import { act, renderHook } from '@testing-library/react'
import type { ReactNode } from 'react'
import { afterEach, beforeEach, expect, test, vi } from 'vitest'
import type { components } from '../generated/schema'
import { useStaleOn } from './useStaleOn'

type Entry = components['schemas']['Entry']

beforeEach(() => vi.useFakeTimers())
afterEach(() => vi.useRealTimers())

// A slow read must finish even while live entries keep marking it stale, or a busy container's
// tree is never refreshed: marking stale waits for the read in flight instead of cancelling it.
test('a read in flight is not cancelled by entries that mark it stale', async () => {
  const queries = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  let started = 0
  let revision = 0
  let aborted = 0
  const read = ({ signal }: { signal: AbortSignal }) => {
    started += 1
    const snapshot = revision
    signal.addEventListener('abort', () => { aborted++ }, { once: true })
    return new Promise<number>((done) => setTimeout(() => done(snapshot), 1500))
  }
  const wrapper = ({ children }: { children: ReactNode }) => (
    <QueryClientProvider client={queries}>{children}</QueryClientProvider>
  )
  const { result } = renderHook(
    () => ({ tree: useQuery({ queryKey: ['tree', 'c'], queryFn: read }), stale: useStaleOn(() => [['tree', 'c']]) }),
    { wrapper },
  )
  for (let i = 0; i < 30; i++) {
    revision++
    act(() => result.current.stale({ id: `e${i}` } as Entry))
    await act(async () => {
      await vi.advanceTimersByTimeAsync(400)
    })
  }
  expect(started).toBeGreaterThan(1)
  // Later reads land too, not only the first (TanStack cancels refetches only once data exists).
  expect(result.current.tree.data).toBeGreaterThan(1)
  await act(async () => { await vi.advanceTimersByTimeAsync(4_000) })
  expect(result.current.tree.data).toBe(revision)
  expect(aborted).toBe(0)
})

test('one trailing read includes all events received during an older snapshot', async () => {
  const queries = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  const key = ['tree', 'c']
  queries.setQueryData(key, 0)
  let release: () => void = () => undefined
  const gate = new Promise<void>((resolve) => { release = resolve })
  let revision = 0
  const reads: number[] = []
  const read = async () => {
    const snapshot = revision
    reads.push(snapshot)
    if (reads.length === 1) await gate
    return snapshot
  }
  const wrapper = ({ children }: { children: ReactNode }) => (
    <QueryClientProvider client={queries}>{children}</QueryClientProvider>
  )
  const { result } = renderHook(
    () => ({ tree: useQuery({ queryKey: key, queryFn: read }), stale: useStaleOn(() => [key]) }),
    { wrapper },
  )
  for (let i = 0; i < 3; i++) {
    revision++
    act(() => result.current.stale({ id: String(revision) } as Entry))
    await act(async () => { await vi.advanceTimersByTimeAsync(1_000) })
  }
  expect(reads).toEqual([0])
  await act(async () => {
    release()
    await vi.advanceTimersByTimeAsync(2_000)
  })
  expect(reads).toEqual([0, 3])
  expect(result.current.tree.data).toBe(3)
})
