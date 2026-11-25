import type { components } from '../generated/schema'
import type { LiveStatus, StreamHandlers } from '../client'
import { isEntry } from './entryShape'

type Entry = components['schemas']['Entry']

const URL = '/api/v1/stream'
const FIRST_DELAY = 1000
const LONGEST_DELAY = 15_000
const WINDOW = 60_000
const REPORT_EVERY = 1000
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
export function openLedgerStream(
  open: (url: string) => EventSource,
  h: StreamHandlers,
  url: string = URL,
): { close(): void } {
  let source: EventSource | undefined
  let stopped = false
  let delay = FIRST_DELAY
  let reopen: ReturnType<typeof setTimeout> | undefined
  let state: LiveStatus['state'] = 'connecting'
  let received: number[] = []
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

  const perMinute = (): number => {
    const from = Date.now() - WINDOW
    received = received.filter((at) => at > from)
    return received.length
  }

  // The state is reported at once; the count at most once a second.
  const report = (force: boolean): void => {
    const now = Date.now()
    const next: LiveStatus = { state, perMinute: perMinute() }
    const changed = next.state !== reported?.state || next.perMinute !== reported.perMinute
    if (!changed || (!force && now - reportedAt < REPORT_EVERY)) return
    reported = next
    reportedAt = now
    h.onStatus(next)
  }

  const connect = (): void => {
    reopen = undefined
    const current = open(url)
    source = current
    current.addEventListener('open', () => {
      if (stopped || source !== current) return
      delay = FIRST_DELAY
      state = 'live'
      report(true)
      h.onOpen()
    })
    current.addEventListener('entry', (event) => {
      if (stopped || source !== current) return
      const entry = parseEntry(event.data)
      if (!entry) {
        skip()
        return
      }
      received.push(Date.now())
      report(false)
      h.onEntry(entry)
    })
    current.addEventListener('reset', () => {
      if (stopped || source !== current) return
      current.close()
      source = undefined
      state = 'reconnecting'
      delay = FIRST_DELAY
      report(true)
      h.onReset()
      reopen = setTimeout(connect, FIRST_DELAY)
    })
    current.addEventListener('error', () => {
      if (stopped || source !== current) return
      state = 'reconnecting'
      report(true)
      // While the browser is still retrying on its own there is nothing to reopen.
      if (current.readyState !== CLOSED) return
      current.close()
      source = undefined
      reopen = setTimeout(connect, delay)
      delay = Math.min(delay * 2, LONGEST_DELAY)
    })
  }

  const ticker = setInterval(() => report(false), REPORT_EVERY)
  report(true)
  connect()

  return {
    close() {
      stopped = true
      clearInterval(ticker)
      if (reopen !== undefined) clearTimeout(reopen)
      source?.close()
      source = undefined
    },
  }
}
