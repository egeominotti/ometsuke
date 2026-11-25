import { act, renderHook } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { FakeEventSource, makeEntry } from '../testkit'
import { type Answer, ids, settle, setup } from './ledgerHarness'
import { useLedger } from './useLedger'

beforeEach(() => {
  vi.useFakeTimers()
  FakeEventSource.reset()
})
afterEach(() => {
  vi.useRealTimers()
})

/** A top page that points to a chain of older pages: o1 after c1, o2 after c2, up to 50. */
function chain(top: () => Answer) {
  return (url: URL): Answer => {
    const before = url.searchParams.get('before')
    if (!before) return top()
    const n = Number(before.slice(1))
    return { entries: [makeEntry(`o${n}`)], next: n < 50 ? `c${n + 1}` : null }
  }
}

const searches = (requests: URL[]) => requests.map((u) => u.search)

describe('useLedger, older pages', () => {
  it('an older page asked for during a re-read of the top is queued, shown as loading and read', async () => {
    const { requests, wrapper, source } = setup(chain(() => ({ entries: [makeEntry('a')], next: 'c1' })), 100)
    const { result } = renderHook(() => useLedger({}), { wrapper })
    await settle(150)
    act(() => source().emit('reset', '{}'))
    await settle(5)
    expect(result.current.loadingOlder).toBe(false)
    act(() => result.current.loadOlder())
    expect(result.current.loadingOlder).toBe(true)
    await settle(500)
    expect(searches(requests)).toEqual(['?limit=100', '?limit=100', '?before=c1&limit=100'])
    expect(ids(result.current.rows)).toEqual(['a', 'o1'])
    expect(result.current.loadingOlder).toBe(false)
  })

  it('an older page asked for with nothing under way is read at once', async () => {
    const { requests, wrapper } = setup(chain(() => ({ entries: [makeEntry('a')], next: 'c1' })))
    const { result } = renderHook(() => useLedger({}), { wrapper })
    await settle()
    act(() => result.current.loadOlder())
    expect(searches(requests)).toEqual(['?limit=100', '?before=c1&limit=100'])
    await settle()
    expect(result.current.loadingOlder).toBe(false)
  })

  it('asking twice reads one older page', async () => {
    const { requests, wrapper, source } = setup(chain(() => ({ entries: [makeEntry('a')], next: 'c1' })), 100)
    const { result } = renderHook(() => useLedger({}), { wrapper })
    await settle(150)
    act(() => source().emit('reset', '{}'))
    await settle(5)
    act(() => {
      result.current.loadOlder()
      result.current.loadOlder()
    })
    await settle(500)
    expect(requests.filter((u) => u.searchParams.has('before'))).toHaveLength(1)
    act(() => result.current.loadOlder())
    await settle(10)
    act(() => result.current.loadOlder())
    expect(requests.filter((u) => u.searchParams.has('before'))).toHaveLength(2)
  })

  it('a re-read of the top does not cancel an older page that is being read', async () => {
    let top = [makeEntry('a')]
    const { requests, wrapper, source } = setup(chain(() => ({ entries: top, next: 'c1' })), 100)
    const { result } = renderHook(() => useLedger({}), { wrapper })
    await settle(150)
    act(() => source().entry(makeEntry('f1')))
    act(() => result.current.loadOlder())
    await settle(20)
    top = [makeEntry('f1'), makeEntry('a')]
    act(() => source().emit('reset', '{}'))
    await settle(1000)
    expect(searches(requests)).toEqual([
      '?limit=100',
      '?before=c1&limit=100',
      '?limit=100',
      '?before=c1&limit=100',
    ])
    expect(ids(result.current.rows)).toEqual(['f1', 'a', 'o1'])
  })

  it('a retry that ends an older page asks for it again', async () => {
    const { wrapper } = setup(chain(() => ({ entries: [makeEntry('a')], next: 'c1' })), 100)
    const { result } = renderHook(() => useLedger({}), { wrapper })
    await settle(150)
    act(() => result.current.loadOlder())
    await settle(20)
    act(() => result.current.retry())
    await settle(1000)
    expect(ids(result.current.rows)).toEqual(['a', 'o1'])
  })

  it('on a filtered stream that is never quiet, one request for an older page is still answered', async () => {
    const { requests, wrapper, source } = setup(chain(() => ({ entries: [makeEntry('a')], next: 'c1' })), 400)
    const { result } = renderHook(() => useLedger({ kind: ['exec'] }), { wrapper })
    await settle(500)
    for (let i = 0; i < 8; i++) {
      act(() => result.current.loadOlder())
      await settle(500)
    }
    const loaded = result.current.rows.length
    expect(loaded).toBe(9)
    let n = 0
    let late = 0
    for (let t = 0; t < 20_000; t += 50) {
      if (t % 100 === 0) act(() => source().entry(makeEntry(`s${n++}`, { kind: 'exec' })))
      // A read of the top is under way: one starts a second after the first entry.
      if (t === 1500) act(() => result.current.loadOlder())
      if (t === 12_000) late = result.current.rows.length
      await settle(50)
    }
    expect(requests.length).toBeGreaterThan(0)
    expect(requests.filter((u) => u.searchParams.get('before') === 'c9').length).toBeGreaterThan(0)
    expect(late).toBe(loaded + 1)
    expect(result.current.rows.length).toBe(loaded + 1)
    expect(result.current.loadingOlder).toBe(false)
  })

  it('nothing is queued when there is no older page', async () => {
    const { requests, wrapper } = setup()
    const { result } = renderHook(() => useLedger({}), { wrapper })
    await settle()
    act(() => result.current.loadOlder())
    expect(result.current.loadingOlder).toBe(false)
    expect(requests).toHaveLength(1)
  })
})
