import { type QueryKey, useQueryClient } from '@tanstack/react-query'
import { useCallback, useEffect, useRef } from 'react'
import type { components } from '../generated/schema'

type Entry = components['schemas']['Entry']

const EVERY = 1000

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
  const pending = useRef(new Map<string, QueryKey>())
  const timer = useRef<ReturnType<typeof setTimeout> | undefined>(undefined)
  useEffect(() => () => clearTimeout(timer.current), [])
  return useCallback(
    (entry: Entry) => {
      for (const key of pick.current(entry)) pending.current.set(JSON.stringify(key), key)
      if (pending.current.size === 0 || timer.current !== undefined) return
      timer.current = setTimeout(() => {
        timer.current = undefined
        const keys = [...pending.current.values()]
        pending.current.clear()
        for (const queryKey of keys) void queries.invalidateQueries({ queryKey, exact: true }, { cancelRefetch: false })
      }, EVERY)
    },
    [queries],
  )
}
