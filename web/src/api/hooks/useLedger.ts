import { type InfiniteData, useInfiniteQuery, useQueryClient } from '@tanstack/react-query'
import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import type { EntryQuery, LiveStatus } from '../client'
import type { components } from '../generated/schema'
import { useClient } from '../provider'
import { createReads } from './ledgerReads'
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
  /** Reads the next older page; asked during another read, it waits its turn and is not lost. */
  loadOlder(): void
  /** True from the call of `loadOlder` until its page has arrived. */
  loadingOlder: boolean
  live: LiveStatus
  held: boolean
  /** Live entries counted, not shown, while held. */
  waiting: number
  hold(): void
  resume(): void
}

const PAGE = 100
const FRESH_LIMIT = 1000
const MAX_INFLIGHT_BUFFER = 5000
const REFETCH_EVERY = 1000

const hasFilters = (f: LedgerFilters): boolean =>
  Boolean(f.kind?.length || f.minSeverity || f.container || f.policy || f.node)

interface FreshNode {
  readonly head: Entry
  readonly tail: FreshNode | null
}

/** Each `id` once, the first occurrence kept; `newer` is an immutable newest-first list. */
function mergeUnique(newer: FreshNode | null, pages: Entry[]): Entry[] {
  const seen = new Set<string>()
  const rows: Entry[] = []
  for (let cur = newer; cur !== null; cur = cur.tail) {
    const entry = cur.head
    if (!seen.has(entry.id)) {
      seen.add(entry.id)
      rows.push(entry)
    }
  }
  for (const entry of pages) {
    if (!seen.has(entry.id)) {
      seen.add(entry.id)
      rows.push(entry)
    }
  }
  return rows
}

interface Fresh {
  key: string
  head: FreshNode | null
  length: number
}

interface FreshBuffer extends Fresh {
  ids: Set<string>
}

function emptyBuffer(key: string): FreshBuffer {
  return { key, head: null, length: 0, ids: new Set() }
}

/** Keeps the newest `keep` nodes (or every node passing `pred`) in newest-first order. */
function rebuildBuffer(key: string, head: FreshNode | null, keep: number, drop?: Set<string>): FreshBuffer {
  const kept: Entry[] = []
  for (let cur = head; cur !== null && kept.length < keep; cur = cur.tail) {
    if (!drop?.has(cur.head.id)) kept.push(cur.head)
  }
  let next: FreshNode | null = null
  const ids = new Set<string>()
  for (let i = kept.length - 1; i >= 0; i--) {
    const entry = kept[i]!
    ids.add(entry.id)
    next = { head: entry, tail: next }
  }
  return { key, head: next, length: kept.length, ids }
}

/**
 * The ledger: the stream first, then the list, each entry once.
 * Without filters a live entry is prepended; with filters the list is read again at most once a
 * second, because only the API knows what matches. `options.limit` is the size of the first page;
 * below a page it is also the most rows shown (the Overview asks for 6).
 * One instance per set of filters is supported; two screens reading the same set at once are not.
 * `options.onEntry` sees every live entry first, held or not, for a screen that keeps other answers
 * fresh from the same stream; it changes nothing of the ledger's own rows.
 */
export function useLedger(filters: LedgerFilters, options: { limit?: number; onEntry?: (entry: Entry) => void } = {}): Ledger {
  const client = useClient()
  const queries = useQueryClient()
  const limit = options.limit ?? PAGE
  const filtered = hasFilters(filters)
  const key = JSON.stringify([filters.kind, filters.minSeverity, filters.container, filters.policy, filters.node, limit])
  const queryKey = useMemo(() => ['ledger', key], [key])

  const [fresh, setFresh] = useState<Fresh>({ key, head: null, length: 0 })
  const [held, setHeld] = useState(false)
  const [waiting, setWaiting] = useState(0)
  const [pendingOlder, setPendingOlder] = useState(false)
  const [live, setLive] = useState<LiveStatus>({ state: 'connecting', perMinute: 0 })
  // Another set of filters starts from an empty buffer, also when it is a set seen before.
  if (fresh.key !== key) setFresh({ key, head: null, length: 0 })

  // What the stream's handlers read when an entry arrives; they outlive any one render.
  const latest = useRef({ filtered, held: false, queryKey, key, limit })
  const observe = useRef(options.onEntry)
  useEffect(() => {
    observe.current = options.onEntry
  })
  const buffer = useRef<FreshBuffer>(emptyBuffer(key))
  // The live entries held when the read of the first page that is under way began.
  const readFrom = useRef<Set<string> | undefined>(undefined)
  // The buffer passed its limit and a read from the top is asked for; it ends with that read.
  const overflowing = useRef(false)
  // The reads of this query in order. They need the query's own functions, which come further
  // down, so they are made in an effect and reached through the ref.
  const own = useRef<{ fetchMore(): Promise<unknown>; refetch(): Promise<unknown> } | undefined>(undefined)
  const reads = useRef<ReturnType<typeof createReads> | undefined>(undefined)
  useEffect(() => {
    latest.current.filtered = filtered
    latest.current.queryKey = queryKey
    latest.current.key = key
    latest.current.limit = limit
    if (buffer.current.key !== key) {
      buffer.current = emptyBuffer(key)
      overflowing.current = false
      // An older page or a read of the top queued under the old filters would be read under the new ones.
      reads.current?.reset()
    }
  }, [filtered, queryKey, key, limit])

  useEffect(() => {
    reads.current = createReads({
      queries,
      queryKey: () => latest.current.queryKey,
      held: () => latest.current.held,
      fetchMore: () => own.current?.fetchMore() ?? Promise.resolve(),
      refetch: () => own.current?.refetch() ?? Promise.resolve(),
      setPending: setPendingOlder,
    })
  }, [queries])
  const reload = useCallback(() => reads.current?.reload(), [])

  // Whoever read the first page, a reload, a retry or the first mount, the answer holds in order
  // the live entries that were there when the read began: they leave the buffer, and those that
  // arrived since stay on top. A read of an older page, or one that failed, prunes nothing.
  useEffect(() => {
    return queries.getQueryCache().subscribe((event) => {
      if (event.type !== 'updated' || JSON.stringify(event.query.queryKey) !== JSON.stringify(latest.current.queryKey)) {
        return
      }
      if (event.action.type === 'error') readFrom.current = undefined
      if (event.action.type === 'error' || event.action.type === 'success') overflowing.current = false
      if (event.action.type === 'success' && readFrom.current) {
        const before = readFrom.current
        readFrom.current = undefined
        const pruned = rebuildBuffer(buffer.current.key, buffer.current.head, MAX_INFLIGHT_BUFFER, before)
        buffer.current = pruned
        setFresh({ key: pruned.key, head: pruned.head, length: pruned.length })
      }
      if (event.query.state.fetchStatus === 'idle') reads.current?.pump()
    })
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
        observe.current?.(entry)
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
          if (buffer.current.key !== now.key) buffer.current = emptyBuffer(now.key)
          let buf = buffer.current
          if (buf.ids.has(entry.id)) return
          buf.ids.add(entry.id)
          buf.head = { head: entry, tail: buf.head }
          buf.length += 1
          if (now.limit < PAGE) {
            if (buf.length > now.limit) {
              buf = rebuildBuffer(now.key, buf.head, now.limit)
              buffer.current = buf
            }
          } else {
            // Past its limit the pages are read again from the top, once; the buffer keeps its rows on
            // screen until that read answers, and its success prunes them (readFrom).
            if (buf.length > FRESH_LIMIT && !overflowing.current) {
              overflowing.current = true
              reload()
            }
            if (buf.length > MAX_INFLIGHT_BUFFER) {
              buf = rebuildBuffer(now.key, buf.head, MAX_INFLIGHT_BUFFER)
              buffer.current = buf
            }
          }
          setFresh({ key: now.key, head: buf.head, length: buf.length })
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
    queryFn: ({ pageParam, signal }) => {
      if (pageParam === undefined) readFrom.current = new Set(buffer.current.ids)
      return client.ledger.entries({ ...filters, before: pageParam, limit }, signal)
    },
    initialPageParam: undefined,
    // The stream's open and reset re-read the list, and `hold` must hold.
    refetchOnReconnect: false,
    getNextPageParam: (last) => last.next ?? undefined,
  })

  const rows = useMemo(() => {
    const pages = query.data?.pages.flatMap((p) => p.entries) ?? []
    const newer = !filtered && fresh.key === key ? fresh.head : null
    const all = mergeUnique(newer, pages)
    return options.limit !== undefined && options.limit < PAGE ? all.slice(0, options.limit) : all
  }, [query.data, filtered, fresh, key, options.limit])

  const { refetch, fetchNextPage, hasNextPage } = query
  useEffect(() => {
    own.current = { fetchMore: () => fetchNextPage({ cancelRefetch: false }), refetch: () => refetch() }
  }, [fetchNextPage, refetch])
  const retry = useCallback(() => reads.current?.retry(), [])
  const loadOlder = useCallback(() => reads.current?.loadOlder(), [])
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
    loadingOlder: pendingOlder || query.isFetchingNextPage,
    live,
    held,
    waiting,
    hold,
    resume,
  }
}
