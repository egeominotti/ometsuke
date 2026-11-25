import { type InfiniteData, useInfiniteQuery, useQueryClient } from '@tanstack/react-query'
import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import type { EntryQuery, LiveStatus } from '../client'
import type { components } from '../generated/schema'
import { useClient } from '../provider'
import { messageOf } from './loadable'

type Entry = components['schemas']['Entry']
type Page = components['schemas']['EntryPage']

export type LedgerFilters = Omit<EntryQuery, 'before' | 'limit'>

export interface Ledger {
  rows: Entry[]
  /** `error` only while there is nothing to show; after that a failed read keeps the rows. */
  status: 'loading' | 'ready' | 'error'
  /** Set when the last read failed, whatever the status; the screen shows it beside the rows. */
  message?: string
  retry(): void
  hasOlder: boolean
  loadOlder(): void
  live: LiveStatus
  held: boolean
  /** Live entries counted, not shown, while held. */
  waiting: number
  hold(): void
  resume(): void
}

const PAGE = 100
const FRESH_LIMIT = 1000
const REFETCH_EVERY = 1000

const hasFilters = (f: LedgerFilters): boolean =>
  Boolean(f.kind?.length || f.minSeverity || f.container || f.policy)

/** Each `id` once, the first occurrence kept; the order is the one the sources gave. */
function once(lists: Entry[][]): Entry[] {
  const seen = new Set<string>()
  const rows: Entry[] = []
  for (const list of lists)
    for (const entry of list)
      if (!seen.has(entry.id)) {
        seen.add(entry.id)
        rows.push(entry)
      }
  return rows
}

interface Fresh {
  key: string
  list: Entry[]
}

/**
 * The ledger: the stream first, then the list, each entry once.
 * Without filters a live entry is prepended; with filters the list is read again at most once a
 * second, because only the API knows what matches. `options.limit` is the size of the first page;
 * below a page it is also the most rows shown (the Overview asks for 6).
 */
export function useLedger(filters: LedgerFilters, options: { limit?: number } = {}): Ledger {
  const client = useClient()
  const queries = useQueryClient()
  const limit = options.limit ?? PAGE
  const filtered = hasFilters(filters)
  const key = JSON.stringify([filters.kind, filters.minSeverity, filters.container, filters.policy, limit])
  const queryKey = useMemo(() => ['ledger', key], [key])

  const [fresh, setFresh] = useState<Fresh>({ key, list: [] })
  const [held, setHeld] = useState(false)
  const [waiting, setWaiting] = useState(0)
  const [live, setLive] = useState<LiveStatus>({ state: 'connecting', perMinute: 0 })
  // Another set of filters starts from an empty buffer, also when it is a set seen before.
  if (fresh.key !== key) setFresh({ key, list: [] })

  // What the stream's handlers read when an entry arrives; they outlive any one render.
  const latest = useRef({ filtered, held: false, queryKey, key })
  const buffer = useRef<Fresh>({ key, list: [] })
  const generation = useRef(0)
  useEffect(() => {
    latest.current.filtered = filtered
    latest.current.queryKey = queryKey
    latest.current.key = key
    if (buffer.current.key !== key) buffer.current = { key, list: [] }
  }, [filtered, queryKey, key])

  // Reads the pages again from the top. The live entries held when it began are dropped once the
  // answer lands, because it holds them in order; those that arrived meanwhile stay on top.
  // While held nothing is read: `resume` does it.
  const reload = useCallback(() => {
    if (latest.current.held) return
    const mine = ++generation.current
    const target = latest.current.queryKey
    const before = new Set(buffer.current.list.map((e) => e.id))
    void (async () => {
      // A read still in flight for a query with no data would absorb a refetch; end it first.
      await queries.cancelQueries({ queryKey: target, exact: true })
      await queries.refetchQueries({ queryKey: target, exact: true })
      if (mine !== generation.current || queries.getQueryState(target)?.status !== 'success') return
      const kept = buffer.current.list.filter((e) => !before.has(e.id))
      buffer.current = { key: buffer.current.key, list: kept }
      setFresh(buffer.current)
    })()
  }, [queries])

  // Subscribe first: this effect comes before the query's own, which asks for the list.
  useEffect(() => {
    let soon: ReturnType<typeof setTimeout> | undefined
    let coalesced = 0
    const stream = client.ledger.stream({
      onStatus: setLive,
      onOpen: reload,
      onReset: reload,
      onEntry(entry) {
        const now = latest.current
        if (now.held) {
          setWaiting((n) => n + 1)
        } else if (now.filtered) {
          coalesced += 1
          soon ??= setTimeout(() => {
            soon = undefined
            const counted = coalesced
            coalesced = 0
            if (latest.current.held) setWaiting((n) => n + counted)
            else reload()
          }, REFETCH_EVERY)
        } else {
          if (buffer.current.key !== now.key) buffer.current = { key: now.key, list: [] }
          if (buffer.current.list.some((e) => e.id === entry.id)) return
          if (buffer.current.list.length >= FRESH_LIMIT) {
            // The buffer passed its limit: empty it and read the pages again from the top.
            buffer.current = { key: now.key, list: [] }
            reload()
          } else {
            buffer.current = { key: now.key, list: [entry, ...buffer.current.list] }
          }
          setFresh(buffer.current)
        }
      },
    })
    return () => {
      stream.close()
      clearTimeout(soon)
    }
  }, [client, reload])

  const query = useInfiniteQuery<Page, Error, InfiniteData<Page, string | undefined>, readonly unknown[], string | undefined>({
    queryKey,
    queryFn: ({ pageParam, signal }) => client.ledger.entries({ ...filters, before: pageParam, limit }, signal),
    initialPageParam: undefined,
    getNextPageParam: (last) => last.next ?? undefined,
  })

  const rows = useMemo(() => {
    const pages = query.data?.pages.flatMap((p) => p.entries) ?? []
    const newer = !filtered && fresh.key === key ? fresh.list : []
    const all = once([newer, pages])
    return options.limit !== undefined && options.limit < PAGE ? all.slice(0, options.limit) : all
  }, [query.data, filtered, fresh, key, options.limit])

  const { refetch, fetchNextPage, hasNextPage, isFetchingNextPage } = query
  const retry = useCallback(() => void refetch(), [refetch])
  const loadOlder = useCallback(() => {
    if (hasNextPage && !isFetchingNextPage) void fetchNextPage()
  }, [fetchNextPage, hasNextPage, isFetchingNextPage])
  const hold = useCallback(() => {
    latest.current.held = true
    setWaiting(0)
    setHeld(true)
  }, [])
  const resume = useCallback(() => {
    latest.current.held = false
    setWaiting(0)
    setHeld(false)
    reload()
  }, [reload])

  const status = query.data ? 'ready' : query.isError ? 'error' : 'loading'
  return {
    rows,
    status,
    message: query.isError ? messageOf(query.error) : undefined,
    retry,
    hasOlder: hasNextPage,
    loadOlder,
    live,
    held,
    waiting,
    hold,
    resume,
  }
}
