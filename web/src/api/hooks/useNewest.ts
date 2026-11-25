import { useQuery, useQueryClient } from '@tanstack/react-query'
import { useEffect, useRef } from 'react'
import type { components } from '../generated/schema'
import { useClient } from '../provider'
import { type Loadable, toLoadable } from './loadable'

type Entry = components['schemas']['Entry']

/** One query for the newest entry: the top bar's host and the overview's first-run check share it. */
const NEWEST = ['newest'] as const
const EVERY = 30_000

/**
 * The newest entry of the ledger, or `null` while the ledger is empty; read again every 30 seconds.
 * While not `enabled` nothing is asked and the answer stays `loading`.
 */
export function useNewest(enabled = true): Loadable<Entry | null> {
  const client = useClient()
  return toLoadable(
    useQuery({
      queryKey: NEWEST,
      queryFn: ({ signal }) => client.ledger.entries({ limit: 1 }, signal),
      select: (page) => page.entries[0] ?? null,
      refetchInterval: EVERY,
      // A second reader (the top bar after the overview) takes the answer in hand, not a new one.
      staleTime: EVERY,
      enabled,
    }),
  )
}

/**
 * Calls `onEntry` for each entry the stream delivers, after it has become the newest one: a screen
 * that waits for the first entry moves on to one that already knows it.
 */
export function useArrival(onEntry: (entry: Entry) => void): void {
  const client = useClient()
  const queries = useQueryClient()
  const latest = useRef(onEntry)
  useEffect(() => {
    latest.current = onEntry
  }, [onEntry])
  useEffect(() => {
    const stream = client.ledger.stream({
      onEntry(entry) {
        queries.setQueryData(NEWEST, { entries: [entry], next: null })
        latest.current(entry)
      },
      onStatus() {},
      onReset() {},
      onOpen() {},
    })
    return () => stream.close()
  }, [client, queries])
}
