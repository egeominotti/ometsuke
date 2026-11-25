import type { QueryClient } from '@tanstack/react-query'
import { describe, expect, it, vi } from 'vitest'
import { createReads } from './ledgerReads'

/** A promise the test settles. */
function deferred() {
  let resolve = () => undefined as void
  const promise = new Promise<void>((settle) => {
    resolve = settle
  })
  return { promise, resolve }
}

/** The reads of one query whose cache state the test sets: idle with an older page, unless changed. */
function reads() {
  const cache = { fetchStatus: 'idle' as 'idle' | 'fetching', fetchMeta: null as unknown, next: 'older' as string | null }
  const refetch = deferred()
  const reread = vi.fn(() => refetch.promise)
  const queries = {
    getQueryState: () => ({ fetchStatus: cache.fetchStatus, fetchMeta: cache.fetchMeta, data: { pages: [] } }),
    getQueryData: () => ({ pages: [{ entries: [], next: cache.next }] }),
    cancelQueries: () => Promise.resolve(),
    refetchQueries: reread,
  } as unknown as QueryClient
  const deps = {
    queries,
    queryKey: () => ['ledger', 'k'],
    held: () => false,
    fetchMore: vi.fn(() => Promise.resolve()),
    refetch: vi.fn(() => Promise.resolve()),
    setPending: vi.fn(),
  }
  return { cache, refetch, reread, deps, reads: createReads(deps) }
}

describe('the reads of one ledger query', () => {
  it('reads no older page while the top is read again, and reads it as soon as that ends', async () => {
    const { refetch, deps, reads: r } = reads()
    r.reload()
    r.loadOlder()
    r.pump()
    expect(deps.fetchMore).not.toHaveBeenCalled()
    expect(deps.setPending).toHaveBeenLastCalledWith(true)
    refetch.resolve()
    await vi.waitFor(() => expect(deps.fetchMore).toHaveBeenCalledOnce())
  })

  it('forgets a queued older page and a queued read of the top when the filters change', async () => {
    const { cache, deps, reread, reads: r } = reads()
    cache.fetchStatus = 'fetching'
    r.loadOlder()
    r.reload()
    expect(deps.setPending).toHaveBeenLastCalledWith(true)
    r.reset()
    expect(deps.setPending).toHaveBeenLastCalledWith(false)
    cache.fetchStatus = 'idle'
    r.pump()
    await Promise.resolve()
    expect(deps.fetchMore).not.toHaveBeenCalled()
    expect(reread).not.toHaveBeenCalled()
  })
})
