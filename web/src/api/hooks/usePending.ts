import { useQuery } from '@tanstack/react-query'
import type { ConsoleClient } from '../client'
import { useClient } from '../provider'
import { type Loadable, toLoadable } from './loadable'

/** Loads what a pending area offers; an area without a backend reads as `unavailable`. While not `enabled` nothing is asked and the answer stays `loading`. */
export function usePending<T>(key: readonly unknown[], load: (c: ConsoleClient) => Promise<T>, enabled = true): Loadable<T> {
  const client = useClient()
  return toLoadable(useQuery({ queryKey: ['pending', ...key], queryFn: () => load(client), enabled }))
}
