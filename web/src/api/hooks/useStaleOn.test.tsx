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
  let finished = 0
  const read = () => {
    started += 1
    return new Promise<number>((done) =>
      setTimeout(() => {
        finished += 1
        done(finished)
      }, 1500),
    )
  }
  const wrapper = ({ children }: { children: ReactNode }) => (
    <QueryClientProvider client={queries}>{children}</QueryClientProvider>
  )
  const { result } = renderHook(
    () => ({ tree: useQuery({ queryKey: ['tree', 'c'], queryFn: read }), stale: useStaleOn(() => [['tree', 'c']]) }),
    { wrapper },
  )
  for (let i = 0; i < 30; i++) {
    act(() => result.current.stale({ id: `e${i}` } as Entry))
    await act(async () => {
      await vi.advanceTimersByTimeAsync(400)
    })
  }
  expect(started).toBeGreaterThan(1)
  // Later reads land too, not only the first (TanStack cancels refetches only once data exists).
  expect(result.current.tree.data).toBeGreaterThan(1)
})
