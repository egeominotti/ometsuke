import type { InfiniteData, QueryClient } from '@tanstack/react-query'
import type { components } from '../generated/schema'

type Page = components['schemas']['EntryPage']

export interface ReadsDeps {
  queries: QueryClient
  queryKey(): readonly unknown[]
  held(): boolean
  /** Reads the next older page. */
  fetchMore(): Promise<unknown>
  /** Reads every loaded page again, from the top. */
  refetch(): Promise<unknown>
  /** Tells the screen an older page is wanted or being read. */
  setPending(pending: boolean): void
}

/**
 * Orders the reads of one ledger query so that none starves or cancels another.
 * A read of the top that finds another read under way waits for it and runs after it; an older
 * page that is asked for while a read is under way is queued and read as soon as it ends, ahead of
 * the next re-read of the top, so a busy stream cannot keep it waiting for ever.
 */
export function createReads(d: ReadsDeps) {
  let wanted = false
  let again = false
  let rereading = false

  const state = () => d.queries.getQueryState(d.queryKey())
  const busy = () => {
    const s = state()
    return s !== undefined && s.fetchStatus !== 'idle'
  }
  const readingOlder = () => {
    const s = state()
    return s?.fetchStatus === 'fetching' && Boolean((s.fetchMeta as { fetchMore?: unknown } | null)?.fetchMore)
  }
  const hasOlder = () => d.queries.getQueryData<InfiniteData<Page>>(d.queryKey())?.pages.at(-1)?.next != null

  /** Starts whatever waits, once no read is under way: the older page first, then the top. */
  function pump(): void {
    if (rereading || busy() || state() === undefined) return
    if (wanted) {
      wanted = false
      if (hasOlder()) {
        void d.fetchMore().finally(() => d.setPending(false))
        return
      }
      d.setPending(false)
    }
    if (again) {
      again = false
      reload()
    }
  }

  function reload(): void {
    if (d.held()) return
    const key = d.queryKey()
    const s = state()
    if (s && s.fetchStatus !== 'idle' && s.data !== undefined) {
      // Something is being read and there is data on screen: let it end, then read again.
      again = true
      return
    }
    rereading = true
    // A first read still in flight would absorb a refetch; end it first.
    void d.queries
      .cancelQueries({ queryKey: key, exact: true })
      .then(() => d.queries.refetchQueries({ queryKey: key, exact: true }))
      .finally(() => {
        rereading = false
        pump()
      })
  }

  function loadOlder(): void {
    if (wanted || readingOlder() || !hasOlder()) return
    wanted = true
    d.setPending(true)
    pump()
  }

  function retry(): void {
    // A retry restarts the read under way; an older page it ends is asked for again.
    if (readingOlder()) {
      wanted = true
      d.setPending(true)
    }
    void d.refetch()
  }

  /** Forgets what waits: an older page or a read of the top asked for under other filters. */
  function reset(): void {
    if (wanted) d.setPending(false)
    wanted = false
    again = false
  }

  return { pump, reload, loadOlder, retry, reset }
}
