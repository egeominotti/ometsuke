import { useQuery } from '@tanstack/react-query'
import { type ConsoleClient, NotAvailableError, ProblemError } from '../client'
import { useClient } from '../provider'
import { type Loadable, toLoadable } from './loadable'

function isPermanentError(error: unknown): boolean {
  if (error instanceof NotAvailableError) return true
  return error instanceof ProblemError && error.problem.status >= 400 && error.problem.status < 500
}

/** Loads a console area; an area without a backend reads as `unavailable`. While not `enabled` nothing is asked and the answer stays `loading`. */
export function usePending<T>(
  key: readonly unknown[],
  load: (c: ConsoleClient) => Promise<T>,
  enabled = true,
  refetchInterval: number | false = false,
  stopWhen?: (data: T) => boolean,
): Loadable<T> {
  const client = useClient()
  const interval =
    refetchInterval === false
      ? false
      : (query: { state: { error: unknown; data: T | undefined } }) => {
          if (isPermanentError(query.state.error)) return false
          if (stopWhen && query.state.data !== undefined && stopWhen(query.state.data)) return false
          return refetchInterval
        }
  return toLoadable(useQuery<T, Error>({ queryKey: ['pending', ...key], queryFn: () => load(client), enabled, refetchInterval: interval }))
}

/** Graph evaluations and explanations finish after the ledger entry was delivered. */
export function useDeskRead<T>(key: readonly unknown[], load: (c: ConsoleClient) => Promise<T>, stopWhen?: (data: T) => boolean): Loadable<T> {
  return usePending(['desk', ...key], load, true, 5_000, stopWhen)
}
