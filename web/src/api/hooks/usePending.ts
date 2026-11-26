import { useQuery } from '@tanstack/react-query'
import type { ConsoleClient } from '../client'
import { useClient } from '../provider'
import { type Loadable, toLoadable } from './loadable'

/** Loads a console area; an area without a backend reads as `unavailable`. While not `enabled` nothing is asked and the answer stays `loading`. */
export function usePending<T>(key: readonly unknown[], load: (c: ConsoleClient) => Promise<T>, enabled = true, refetchInterval: number | false = false): Loadable<T> {
  const client = useClient()
  return toLoadable(useQuery({ queryKey: ['pending', ...key], queryFn: () => load(client), enabled, refetchInterval }))
}

/** Graph evaluations and explanations finish after the ledger entry was delivered. */
export function useDeskRead<T>(key: readonly unknown[], load: (c: ConsoleClient) => Promise<T>): Loadable<T> {
  return usePending(['desk', ...key], load, true, 5_000)
}
