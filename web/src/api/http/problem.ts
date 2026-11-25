import { type Area, NotAvailableError, ProblemError } from '../client'
import type { components } from '../generated/schema'

type Problem = components['schemas']['Problem']

function isProblem(value: unknown): value is Problem {
  if (typeof value !== 'object' || value === null) return false
  const v = value as { title?: unknown; status?: unknown }
  return typeof v.title === 'string' && typeof v.status === 'number'
}

/**
 * Unwraps an openapi-fetch answer: the data; a `not_configured` problem of an area as that area's
 * `NotAvailableError`, in the server's words; any other problem as `ProblemError`; anything else as
 * `Error`. A read outside an area passes `undefined`, and its `not_configured` stays a problem.
 */
export function unwrap<T>(area: Area | undefined, answer: { data?: T; error?: unknown; response: Response }): T {
  if (answer.error === undefined && answer.data !== undefined) return answer.data
  if (isProblem(answer.error)) {
    const problem = answer.error
    if (problem.code === 'not_configured' && area !== undefined) {
      throw new NotAvailableError(area, { heading: problem.title, text: problem.detail ?? '' })
    }
    throw new ProblemError(problem)
  }
  throw new Error(`The API answered ${answer.response.status}`)
}
