import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { LiveStatus } from '../client'
import { FakeEventSource, makeEntry } from '../testkit'
import { openLedgerStream } from './stream'

function start() {
  const onEntry = vi.fn()
  const onOpen = vi.fn()
  const onReset = vi.fn()
  const statuses: LiveStatus[] = []
  const stream = openLedgerStream(FakeEventSource.open, {
    onEntry,
    onOpen,
    onReset,
    onStatus: (s) => statuses.push(s),
  })
  const source = () => FakeEventSource.instances.at(-1)!
  return { stream, onEntry, onOpen, onReset, statuses, source }
}

beforeEach(() => {
  vi.useFakeTimers()
  FakeEventSource.reset()
})
afterEach(() => {
  vi.useRealTimers()
})

describe('the live stream', () => {
  it('opens the stream of the API and reports live once connected', () => {
    const { source, onOpen, statuses } = start()
    expect(source().url).toBe('/api/v1/stream')
    expect(statuses.at(-1)).toEqual({ state: 'connecting', perMinute: 0 })
    source().opens()
    expect(onOpen).toHaveBeenCalledTimes(1)
    expect(statuses.at(-1)).toEqual({ state: 'live', perMinute: 0 })
  })

  it('an entry event reaches onEntry', () => {
    const { source, onEntry } = start()
    source().opens()
    source().entry(makeEntry('a'))
    expect(onEntry).toHaveBeenCalledWith(makeEntry('a'))
  })

  it('a broken data line is skipped', () => {
    const { source, onEntry } = start()
    source().opens()
    source().emit('entry', '{not json')
    source().emit('entry', 'null')
    source().emit('entry', '{"nope":1}')
    source().entry(makeEntry('b'))
    expect(onEntry).toHaveBeenCalledTimes(1)
    expect(onEntry).toHaveBeenCalledWith(makeEntry('b'))
  })

  it('skips an entry of the wrong shape, counts it and says so on the console at most once a second', () => {
    const warn = vi.spyOn(console, 'warn').mockImplementation(() => undefined)
    const { source, onEntry } = start()
    source().opens()
    const good = makeEntry('c')
    const malformed = [
      '{"id":"x"}',
      JSON.stringify({ ...good, process: null }),
      JSON.stringify({ ...good, args: 'not a list' }),
      JSON.stringify({ ...good, gaps: [1] }),
      JSON.stringify({ ...good, process: { ...good.process, pid: '1' } }),
      JSON.stringify({ ...good, exit_status: '0' }),
      '[]',
    ]
    for (const line of malformed) source().emit('entry', line)
    source().entry(good)
    expect(onEntry).toHaveBeenCalledExactlyOnceWith(good)
    expect(warn).toHaveBeenCalledOnce()
    expect(warn.mock.calls[0]?.[0]).toBe('Ometsuke skipped 1 malformed stream entry so far')
    vi.advanceTimersByTime(1000)
    source().emit('entry', '{}')
    expect(warn).toHaveBeenCalledTimes(2)
    expect(warn.mock.calls[1]?.[0]).toBe(`Ometsuke skipped ${String(malformed.length + 1)} malformed stream entries so far`)
    warn.mockRestore()
  })

  it('reset reloads and reconnects', () => {
    const { source, onReset } = start()
    const first = source()
    first.opens()
    first.emit('reset', '{}')
    expect(onReset).toHaveBeenCalledTimes(1)
    expect(first.closed).toBe(true)
    expect(FakeEventSource.instances).toHaveLength(1)
    vi.advanceTimersByTime(999)
    expect(FakeEventSource.instances).toHaveLength(1)
    vi.advanceTimersByTime(1)
    expect(FakeEventSource.instances).toHaveLength(2)
    expect(source().closed).toBe(false)
  })

  it('an error reports reconnecting and a closed source is reopened with a growing delay', () => {
    const { source, statuses } = start()
    source().opens()
    source().fails(true)
    expect(statuses.at(-1)?.state).toBe('reconnecting')
    vi.advanceTimersByTime(1000)
    expect(FakeEventSource.instances).toHaveLength(2)
    source().fails(true)
    vi.advanceTimersByTime(1999)
    expect(FakeEventSource.instances).toHaveLength(2)
    vi.advanceTimersByTime(1)
    expect(FakeEventSource.instances).toHaveLength(3)
    for (const wait of [4000, 8000, 15000, 15000]) {
      source().fails(true)
      vi.advanceTimersByTime(wait)
    }
    expect(FakeEventSource.instances).toHaveLength(7)
    source().opens()
    source().fails(true)
    vi.advanceTimersByTime(1000)
    expect(FakeEventSource.instances).toHaveLength(8)
  })

  it('an error on a source the browser retries itself does not open another', () => {
    const { source, statuses } = start()
    source().opens()
    source().fails(false)
    vi.advanceTimersByTime(60_000)
    expect(statuses.at(-1)?.state).toBe('reconnecting')
    expect(FakeEventSource.instances).toHaveLength(1)
  })

  it('perMinute counts the trailing minute', () => {
    const { source, statuses } = start()
    source().opens()
    for (const id of ['a', 'b', 'c']) source().entry(makeEntry(id))
    vi.advanceTimersByTime(1000)
    expect(statuses.at(-1)?.perMinute).toBe(3)
    vi.advanceTimersByTime(61_000)
    expect(statuses.at(-1)?.perMinute).toBe(0)
  })

  it('reports perMinute at most once a second', () => {
    const { source, statuses } = start()
    source().opens()
    const before = statuses.length
    for (let i = 0; i < 20; i++) source().entry(makeEntry(`e${i}`))
    expect(statuses.length - before).toBeLessThanOrEqual(1)
    vi.advanceTimersByTime(1000)
    expect(statuses.at(-1)?.perMinute).toBe(20)
  })

  it('counts a burst in time that grows with the burst, not with its square', () => {
    const { source, statuses, onEntry } = start()
    source().opens()
    const line = JSON.stringify(makeEntry('burst'))
    const started = performance.now()
    for (let i = 0; i < 40_000; i++) source().emit('entry', line)
    const took = performance.now() - started
    expect(onEntry).toHaveBeenCalledTimes(40_000)
    vi.advanceTimersByTime(1000)
    expect(statuses.at(-1)?.perMinute).toBe(40_000)
    // Counting every arrival against the whole minute took seconds here; one-second buckets take milliseconds.
    expect(took).toBeLessThan(1500)
  })

  it('forgets each second of the minute as it passes', () => {
    const { source, statuses } = start()
    source().opens()
    source().entry(makeEntry('a'))
    vi.advanceTimersByTime(30_000)
    source().entry(makeEntry('b'))
    vi.advanceTimersByTime(1000)
    expect(statuses.at(-1)?.perMinute).toBe(2)
    vi.advanceTimersByTime(30_000)
    expect(statuses.at(-1)?.perMinute).toBe(1)
    vi.advanceTimersByTime(30_000)
    expect(statuses.at(-1)?.perMinute).toBe(0)
  })

  it('close stops everything', () => {
    const { stream, source, onEntry } = start()
    const first = source()
    first.opens()
    stream.close()
    expect(first.closed).toBe(true)
    first.entry(makeEntry('late'))
    first.fails(true)
    vi.advanceTimersByTime(60_000)
    expect(FakeEventSource.instances).toHaveLength(1)
    expect(onEntry).not.toHaveBeenCalled()
  })

  it('does not reopen when close is called inside onReset or onStatus', () => {
    let stopReset = () => undefined as void
    const handle = openLedgerStream(FakeEventSource.open, {
      onEntry: vi.fn(),
      onOpen: vi.fn(),
      onReset: () => stopReset(),
      onStatus: vi.fn(),
    })
    stopReset = () => handle.close()
    const first = FakeEventSource.instances.at(-1)!
    first.opens()
    first.emit('reset', '{}')
    vi.advanceTimersByTime(60_000)
    expect(FakeEventSource.instances).toHaveLength(1)

    FakeEventSource.reset()
    let stopStatus = () => undefined as void
    const handle2 = openLedgerStream(FakeEventSource.open, {
      onEntry: vi.fn(),
      onOpen: vi.fn(),
      onReset: vi.fn(),
      onStatus: (s) => {
        if (s.state === 'reconnecting') stopStatus()
      },
    })
    stopStatus = () => handle2.close()
    const second = FakeEventSource.instances.at(-1)!
    second.opens()
    second.fails(true)
    vi.advanceTimersByTime(60_000)
    expect(FakeEventSource.instances).toHaveLength(1)
  })
})
