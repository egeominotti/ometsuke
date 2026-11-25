import { onlineManager } from '@tanstack/react-query'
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

describe('useLedger, every read of the first page', () => {
  it('a retry after a failed reload still puts the newest first', async () => {
    let page: Answer | Response = { entries: [makeEntry('a')], next: null }
    const { wrapper, source } = setup(() => page)
    const { result } = renderHook(() => useLedger({}), { wrapper })
    await settle()
    act(() => source().entry(makeEntry('f1')))
    act(() => result.current.hold())
    act(() => source().entry(makeEntry('h1')))
    page = new Response('down', { status: 502 })
    act(() => result.current.resume())
    await settle(1000)
    expect(result.current.message).toBeDefined()
    page = { entries: [makeEntry('h1'), makeEntry('f1'), makeEntry('a')], next: null }
    act(() => result.current.retry())
    await settle()
    expect(ids(result.current.rows)).toEqual(['h1', 'f1', 'a'])
    expect(result.current.message).toBeUndefined()
  })

  it('a retry after a failed reset reload still puts the newest first', async () => {
    let page: Answer | Response = { entries: [makeEntry('a')], next: null }
    const { wrapper, source } = setup(() => page)
    const { result } = renderHook(() => useLedger({}), { wrapper })
    await settle()
    act(() => source().entry(makeEntry('f1')))
    page = new Response('down', { status: 502 })
    act(() => source().emit('reset', '{}'))
    await settle(1000)
    page = { entries: [makeEntry('missed'), makeEntry('f1'), makeEntry('a')], next: null }
    act(() => result.current.retry())
    await settle()
    expect(ids(result.current.rows)).toEqual(['missed', 'f1', 'a'])
  })

  it('loading older entries during a reload neither ends the reload nor is lost', async () => {
    let top = [makeEntry('a')]
    const { requests, wrapper, source } = setup(
      (url) =>
        url.searchParams.has('before') ? { entries: [makeEntry('old')], next: null } : { entries: top, next: 'c1' },
      100,
    )
    const { result } = renderHook(() => useLedger({}), { wrapper })
    await settle(150)
    act(() => source().entry(makeEntry('f1')))
    top = [makeEntry('f1'), makeEntry('a')]
    act(() => result.current.hold())
    act(() => result.current.resume())
    await settle(5)
    act(() => result.current.loadOlder())
    await settle(400)
    expect(requests.map((u) => u.search)).toEqual(['?limit=100', '?limit=100', '?before=c1&limit=100'])
    expect(ids(result.current.rows)).toEqual(['f1', 'a', 'old'])
  })

  it('older entries loaded after a failed reload do not prune the live ones', async () => {
    let page: Answer | Response = { entries: [makeEntry('a')], next: 'c1' }
    const { wrapper, source } = setup((url) =>
      url.searchParams.has('before') ? { entries: [makeEntry('old')], next: null } : page,
    )
    const { result } = renderHook(() => useLedger({}), { wrapper })
    await settle()
    act(() => source().entry(makeEntry('f1')))
    page = new Response('down', { status: 502 })
    act(() => source().emit('reset', '{}'))
    await settle(1000)
    act(() => result.current.loadOlder())
    await settle()
    expect(ids(result.current.rows)).toEqual(['f1', 'a', 'old'])
  })

  it('a retry in the middle of a reload shows no jump', async () => {
    const { wrapper, source } = setup(() => ({ entries: [makeEntry('f1'), makeEntry('a')], next: null }), 100)
    const { result } = renderHook(() => useLedger({}), { wrapper })
    await settle(150)
    act(() => source().entry(makeEntry('f1')))
    act(() => source().emit('reset', '{}'))
    await settle(20)
    act(() => result.current.retry())
    await settle(90)
    expect(ids(result.current.rows)).toEqual(['f1', 'a'])
    await settle(200)
    expect(ids(result.current.rows)).toEqual(['f1', 'a'])
  })

  it('coming back online reads nothing by itself; the stream does that', async () => {
    const { requests, wrapper } = setup()
    const { result } = renderHook(() => useLedger({}), { wrapper })
    await settle()
    act(() => result.current.hold())
    act(() => onlineManager.setOnline(false))
    act(() => onlineManager.setOnline(true))
    await settle(100)
    expect(requests).toHaveLength(1)
  })
})
