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

describe('useLedger reading again from the top', () => {
  it('every open reads again from the top, the first one too', async () => {
    const { requests, wrapper, source } = setup()
    const { result } = renderHook(() => useLedger({}), { wrapper })
    await settle()
    act(() => source().opens())
    await settle()
    expect(requests).toHaveLength(2)
    expect(result.current.live.state).toBe('live')
    act(() => source().fails(true))
    expect(result.current.live.state).toBe('reconnecting')
    await settle(1000)
    expect(FakeEventSource.instances).toHaveLength(2)
    act(() => FakeEventSource.instances[1]!.opens())
    await settle()
    expect(requests).toHaveLength(3)
    expect(result.current.live.state).toBe('live')
  })

  it('an open while the first page is in flight asks again and shows the second answer', async () => {
    let calls = 0
    const { requests, wrapper, source } = setup(
      () => ({ entries: ++calls === 1 ? [makeEntry('a')] : [makeEntry('late'), makeEntry('a')], next: null }),
      200,
    )
    const { result } = renderHook(() => useLedger({}), { wrapper })
    await settle(10)
    expect(requests).toHaveLength(1)
    act(() => source().opens())
    await settle(10)
    expect(requests).toHaveLength(2)
    await settle(600)
    expect(requests).toHaveLength(2)
    expect(ids(result.current.rows)).toEqual(['late', 'a'])
  })

  it('a reset while the first page is in flight asks again', async () => {
    const { requests, wrapper, source } = setup(undefined, 200)
    renderHook(() => useLedger({}), { wrapper })
    await settle(10)
    act(() => source().emit('reset', '{}'))
    await settle(10)
    expect(requests).toHaveLength(2)
  })

  it('a reload puts the entries that arrived since above the older live ones', async () => {
    let page: Answer = { entries: [makeEntry('a')], next: null }
    const { wrapper, source } = setup(() => page)
    const { result } = renderHook(() => useLedger({}), { wrapper })
    await settle()
    act(() => source().entry(makeEntry('f1')))
    act(() => result.current.hold())
    act(() => source().entry(makeEntry('h1')))
    page = { entries: [makeEntry('h1'), makeEntry('f1'), makeEntry('a')], next: null }
    act(() => result.current.resume())
    await settle()
    expect(ids(result.current.rows)).toEqual(['h1', 'f1', 'a'])
  })

  it('after a reset the page that missed entries is shown in its own order', async () => {
    let page: Answer = { entries: [makeEntry('a')], next: null }
    const { wrapper, source } = setup(() => page)
    const { result } = renderHook(() => useLedger({}), { wrapper })
    await settle()
    act(() => source().entry(makeEntry('f1')))
    page = { entries: [makeEntry('missed'), makeEntry('f1'), makeEntry('a')], next: null }
    act(() => source().emit('reset', '{}'))
    await settle(1100)
    act(() => FakeEventSource.instances[1]!.opens())
    await settle()
    expect(ids(result.current.rows)).toEqual(['missed', 'f1', 'a'])
  })

  it('an entry that arrives while the page is being read stays on top', async () => {
    let page: Answer = { entries: [makeEntry('a')], next: null }
    const { wrapper, source } = setup(() => page, 100)
    const { result } = renderHook(() => useLedger({}), { wrapper })
    await settle(150)
    act(() => source().entry(makeEntry('f1')))
    page = { entries: [makeEntry('f1'), makeEntry('a')], next: null }
    act(() => result.current.hold())
    act(() => result.current.resume())
    await settle(20)
    act(() => source().entry(makeEntry('during')))
    await settle(200)
    expect(ids(result.current.rows)).toEqual(['during', 'f1', 'a'])
  })

  it('live entries of a set of filters seen before are not shown again', async () => {
    const { wrapper, source } = setup()
    const { result, rerender } = renderHook(({ kind }) => useLedger(kind ? { kind: ['exec'] } : {}), {
      wrapper,
      initialProps: { kind: false },
    })
    await settle()
    act(() => source().entry(makeEntry('old')))
    expect(ids(result.current.rows)).toEqual(['old', 'a'])
    rerender({ kind: true })
    await settle()
    rerender({ kind: false })
    await settle()
    expect(ids(result.current.rows)).toEqual(['a'])
  })

  it('a reset or an open while held reads nothing until resume', async () => {
    const { requests, wrapper, source } = setup()
    const { result } = renderHook(() => useLedger({}), { wrapper })
    await settle()
    act(() => result.current.hold())
    act(() => source().emit('reset', '{}'))
    await settle(1100)
    act(() => FakeEventSource.instances[1]!.opens())
    await settle()
    expect(requests).toHaveLength(1)
    act(() => result.current.resume())
    await settle()
    expect(requests).toHaveLength(2)
  })

  it('a filtered entry that armed the timer just before hold is counted', async () => {
    const { requests, wrapper, source } = setup()
    const { result } = renderHook(() => useLedger({ kind: ['exec'] }), { wrapper })
    await settle()
    act(() => source().entry(makeEntry('n1')))
    act(() => result.current.hold())
    await settle(1500)
    expect(result.current.waiting).toBe(1)
    expect(requests).toHaveLength(1)
  })

  it('a reset reads again from the top', async () => {
    const { requests, wrapper, source } = setup()
    renderHook(() => useLedger({}), { wrapper })
    await settle()
    act(() => source().emit('reset', '{}'))
    await settle()
    expect(requests).toHaveLength(2)
  })

  it('keeps the live rows when the buffer overflows, until the reload has answered, and reads once', async () => {
    let calls = 0
    const page = Array.from({ length: 100 }, (_, i) => makeEntry(`live-${String(1100 - i)}`))
    const { wrapper, source, requests } = setup(() => (++calls === 1 ? { entries: [makeEntry('a')], next: null } : { entries: page, next: 'more' }), 200)
    const { result } = renderHook(() => useLedger({}), { wrapper })
    await settle(400)
    expect(ids(result.current.rows)).toEqual(['a'])
    // The buffer holds 1,000; the next entries pass its limit while the reload is on its way.
    act(() => {
      for (let i = 0; i < 1100; i++) source().entry(makeEntry(`live-${String(i)}`))
    })
    await settle(10)
    expect(requests).toHaveLength(2)
    expect(result.current.rows).toHaveLength(1101)
    expect(result.current.rows[0]?.id).toBe('live-1099')
    await settle(400)
    // The answer holds the entries that were live when it was asked for; one read, not one per entry.
    expect(requests).toHaveLength(2)
    expect(result.current.rows[0]?.id).toBe('live-1100')
    expect(result.current.rows).toHaveLength(100)
  })
})
