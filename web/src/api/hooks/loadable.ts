import type { UseQueryResult } from '@tanstack/react-query'
import { type Area, MissingTokenError, NotAvailableError, ProblemError, type Why } from '../client'
import { isSessionAuthenticated } from '../http/api'

/** What a screen draws: waiting, the data, an area that is not configured and why, or a failure it can retry. */
export type Loadable<T> =
  | { status: 'loading' }
  | { status: 'ready'; data: T; failure?: { message: string; retry(): void } }
  | { status: 'unavailable'; area: Area; why: Why }
  | { status: 'error'; message: string; retry(): void }

/** What every failure that is not a problem document reads as: browsers word it each their own way. */
export const NO_ANSWER = 'Ometsuke did not answer. Try again.'

/** What a change says when the console holds no token, or one an earlier run of Ometsuke drew. */
export const OPEN_THE_LINK =
  'Open the operator link for this run. Ometsuke prints it to standard error by default. In file mode, read operator.url in the data directory.'

/** The sentence for a failure: the link to open for a missing or stale loopback token, a problem document's own detail/title, else the one product sentence. */
export function messageOf(error: unknown): string {
  if (error instanceof MissingTokenError) return OPEN_THE_LINK
  if (error instanceof ProblemError) {
    if (error.problem.code === 'forbidden_token' && !isSessionAuthenticated()) return OPEN_THE_LINK
    if ((error.problem.code === 'seal_required' || error.problem.status === 400 || error.problem.status === 401 || error.problem.status === 403) && error.problem.detail) {
      return error.problem.detail
    }
    return error.problem.title || NO_ANSWER
  }
  return NO_ANSWER
}

export function toLoadable<T>(query: UseQueryResult<T>, describe: (error: unknown) => string = messageOf): Loadable<T> {
  const retry = () => void query.refetch()
  // Data on screen stays there when a later read fails; the failure travels beside it.
  if (query.data !== undefined) {
    return query.isError
      ? { status: 'ready', data: query.data, failure: { message: describe(query.error), retry } }
      : { status: 'ready', data: query.data }
  }
  if (query.isError) {
    if (query.error instanceof NotAvailableError) return { status: 'unavailable', area: query.error.area, why: query.error.why }
    return { status: 'error', message: describe(query.error), retry }
  }
  return { status: 'loading' }
}
