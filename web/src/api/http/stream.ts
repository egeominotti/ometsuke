import type { components } from '../generated/schema'
import type { LiveStatus, StreamHandlers } from '../client'
import { getActiveNode, isHubWideRoute, subscribeActiveNode } from '../nodeScope'
import { isEntry } from './entryShape'

type Entry = components['schemas']['Entry']

const URL = '/api/v1/stream'
const FIRST_DELAY = 1000
const LONGEST_DELAY = 15_000
const REPORT_EVERY = 1000
/** The rate is counted in one-second buckets over the trailing minute. */
const SECONDS = 60
// EventSource.CLOSED; the constant is not defined where the tests run.
const CLOSED = 2

/** The entry a data line carries, or undefined when it does not parse or lacks the contract's shape. */
function parseEntry(data: unknown): Entry | undefined {
  if (typeof data !== 'string') return undefined
  try {
    const value: unknown = JSON.parse(data)
    return isEntry(value) ? value : undefined
  } catch {
    return undefined
  }
}

/**
 * Follows `GET /api/v1/stream`. A `reset` closes the source, tells the handler and reopens it
 * after a second; a source the browser gave up on is reopened with a growing delay.
 */
export function openLedgerStream(open: (url: string) => EventSource, h: StreamHandlers, url: string = URL): { close(): void } {
  let source: EventSource | undefined
  let stopped = false
  let delay = FIRST_DELAY
  let reopen: ReturnType<typeof setTimeout> | undefined
  let state: LiveStatus['state'] = 'connecting'
  // A bucket per second of the minute, each with the second it counts; a bucket of an older second is reused.
  const counts = new Array<number>(SECONDS).fill(0)
  const seconds = new Array<number>(SECONDS).fill(Number.NEGATIVE_INFINITY)
  let reported: LiveStatus | undefined
  let reportedAt = Number.NEGATIVE_INFINITY
  let skipped = 0
  let warnedAt = Number.NEGATIVE_INFINITY

  // A malformed entry is skipped and counted; the count is said on the console at most once a second.
  const skip = (): void => {
    skipped++
    const now = Date.now()
    if (now - warnedAt < REPORT_EVERY) return
    warnedAt = now
    console.warn(`Ometsuke skipped ${String(skipped)} malformed stream ${skipped === 1 ? 'entry' : 'entries'} so far`)
  }

  const count = (now: number): void => {
    const second = Math.floor(now / 1000)
    const i = second % SECONDS
    if (seconds[i] !== second) {
      seconds[i] = second
      counts[i] = 0
    }
    counts[i] = (counts[i] ?? 0) + 1
  }

  // The entries of the last 60 seconds, this one included: 60 additions, whatever the rate.
  const perMinute = (now: number): number => {
    const from = Math.floor(now / 1000) - SECONDS
    let total = 0
    for (let i = 0; i < SECONDS; i++) if ((seconds[i] ?? from) > from) total += counts[i] ?? 0
    return total
  }

  // The state is reported at once; the count at most once a second, and only then counted.
  const report = (force: boolean): void => {
    const now = Date.now()
    if (!force && now - reportedAt < REPORT_EVERY) return
    const next: LiveStatus = { state, perMinute: perMinute(now) }
    if (next.state === reported?.state && next.perMinute === reported.perMinute) return
    reported = next
    reportedAt = now
    h.onStatus(next)
  }

  const connect = (): void => {
    reopen = undefined
    if (stopped) return
    const pathname = globalThis.location?.pathname ?? ''
    const activeNode = url === URL && !isHubWideRoute(pathname) ? getActiveNode() : null
    const targetUrl = activeNode ? `${url}?node=${encodeURIComponent(activeNode)}` : url
    const current = open(targetUrl)
    source = current
    current.addEventListener('open', () => {
      if (stopped || source !== current) return
      delay = FIRST_DELAY
      state = 'live'
      report(true)
      if (stopped || source !== current) return
      h.onOpen()
    })
    current.addEventListener('entry', (event) => {
      if (stopped || source !== current) return
      const entry = parseEntry(event.data)
      if (!entry) {
        skip()
        return
      }
      count(Date.now())
      report(false)
      if (stopped || source !== current) return
      h.onEntry(entry)
    })
    current.addEventListener('reset', () => {
      if (stopped || source !== current) return
      current.close()
      source = undefined
      state = 'reconnecting'
      delay = FIRST_DELAY
      report(true)
      if (stopped) return
      h.onReset()
      if (stopped) return
      reopen = setTimeout(connect, FIRST_DELAY)
    })
    current.addEventListener('error', () => {
      if (stopped || source !== current) return
      state = 'reconnecting'
      report(true)
      if (stopped || source !== current) return
      // While the browser is still retrying on its own there is nothing to reopen.
      if (current.readyState !== CLOSED) return
      current.close()
      source = undefined
      reopen = setTimeout(connect, delay)
      delay = Math.min(delay * 2, LONGEST_DELAY)
    })
  }

  const ticker = setInterval(() => report(false), REPORT_EVERY)
  const unsubscribeNode =
    url === URL
      ? subscribeActiveNode(() => {
          if (stopped) return
          if (reopen !== undefined) {
            clearTimeout(reopen)
            reopen = undefined
          }
          source?.close()
          source = undefined
          counts.fill(0)
          seconds.fill(Number.NEGATIVE_INFINITY)
          state = 'connecting'
          delay = FIRST_DELAY
          report(true)
          h.onReset()
          connect()
        })
      : undefined
  report(true)
  connect()

  return {
    close() {
      stopped = true
      unsubscribeNode?.()
      clearInterval(ticker)
      if (reopen !== undefined) clearTimeout(reopen)
      source?.close()
      source = undefined
    },
  }
}
