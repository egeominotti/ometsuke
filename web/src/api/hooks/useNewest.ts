import { useQuery, useQueryClient } from '@tanstack/react-query'
import { useEffect } from 'react'
import type { components } from '../generated/schema'
import { useClient } from '../provider'
import { type Loadable, toLoadable } from './loadable'
import { refetchOnStreamOpen } from './refetchOnStreamOpen'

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
      refetchInterval: (query) => (query.state.data?.entries.length ? false : EVERY),
      // A second reader (the top bar after the overview) takes the answer in hand, not a new one.
      staleTime: EVERY,
      enabled,
    }),
  )
}

/** Keep the first-run screen's newest entry current across the gap between its initial read and subscription. */
export function useArrival(): void {
  const client = useClient()
  const queries = useQueryClient()
  useEffect(() => {
    const newest = { queryKey: NEWEST, exact: true }
    const stream = client.ledger.stream({
      onEntry(entry) {
        // A snapshot started before this arrival may still return an empty ledger.
        void queries.cancelQueries(newest)
        queries.setQueryData(NEWEST, { entries: [entry], next: null })
      },
      onStatus() {},
      onReset() {},
      onOpen() {
        void refetchOnStreamOpen(queries, NEWEST)
      },
    })
    return () => stream.close()
  }, [client, queries])
}
