import type { UseQueryResult } from '@tanstack/react-query'
import { type Area, NotAvailableError, ProblemError } from '../client'

/** What a screen draws: waiting, the data, a pending area, or a failure it can retry. */
export type Loadable<T> =
  | { status: 'loading' }
  | { status: 'ready'; data: T }
  | { status: 'unavailable'; area: Area }
  | { status: 'error'; message: string; retry(): void }

/** The sentence for a failure: a problem's title, else the error's own message. */
export function messageOf(error: unknown): string {
  if (error instanceof ProblemError) return error.problem.title
  if (error instanceof Error && error.message) return error.message
  return 'The request failed'
}

export function toLoadable<T>(
  query: UseQueryResult<T>,
  describe: (error: unknown) => string = messageOf,
): Loadable<T> {
  if (query.isError) {
    if (query.error instanceof NotAvailableError) return { status: 'unavailable', area: query.error.area }
    return { status: 'error', message: describe(query.error), retry: () => void query.refetch() }
  }
  if (query.isSuccess) return { status: 'ready', data: query.data }
  return { status: 'loading' }
}
