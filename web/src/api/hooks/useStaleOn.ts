import { hashKey, type QueryClient, type QueryKey, useQueryClient } from '@tanstack/react-query'
import { useCallback, useEffect, useRef } from 'react'
import type { components } from '../generated/schema'

type Entry = components['schemas']['Entry']

const EVERY = 1000
type Scheduled = Map<string, ReturnType<typeof setTimeout>>

function schedule(queries: QueryClient, pending: Scheduled, queryKey: QueryKey): void {
  const hash = hashKey(queryKey)
  if (pending.has(hash)) return
  const refresh = async () => {
    const filter = { queryKey, exact: true }
    const active = { ...filter, type: 'active' } as const
    // Let an older request finish. The next snapshot includes every entry seen while it ran.
    if (queries.isFetching(active)) await queries.refetchQueries(active, { cancelRefetch: false })
    if (pending.get(hash) !== timer) return
    pending.delete(hash)
    await queries.invalidateQueries(filter, { cancelRefetch: false })
  }
  const timer = setTimeout(() => void refresh(), EVERY)
  pending.set(hash, timer)
}

/**
 * A handler of live entries that marks answers stale, at most once a second, as the filtered
 * ledger reads again: `keysFor` names the answers an entry makes stale (none for most); the first
 * such entry starts a one-second wait, and those during it are taken with it.
 */
export function useStaleOn(keysFor: (entry: Entry) => readonly QueryKey[]): (entry: Entry) => void {
  const queries = useQueryClient()
  const pick = useRef(keysFor)
  useEffect(() => {
    pick.current = keysFor
  })
  const pending = useRef<Scheduled>(new Map())
  useEffect(() => {
    const reads = pending.current
    return () => {
      for (const timer of reads.values()) clearTimeout(timer)
      reads.clear()
    }
  }, [])
  return useCallback(
    (entry: Entry) => {
      for (const queryKey of pick.current(entry)) schedule(queries, pending.current, queryKey)
    },
    [queries],
  )
}
