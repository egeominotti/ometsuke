import { type Area, NotAvailableError, ProblemError } from '../client'
import type { components } from '../generated/schema'

type Problem = components['schemas']['Problem']

function isProblem(value: unknown): value is Problem {
  if (typeof value !== 'object' || value === null) return false
  const v = value as { title?: unknown; status?: unknown }
  return typeof v.title === 'string' && typeof v.status === 'number'
}

/** Parses a failed fetch Response into a ProblemError, supporting RFC 9457 Problem and `{ error }` payloads. */
export async function parseResponseError(res: Response, fallback: string): Promise<ProblemError> {
  let text = ''
  try {
    text = await res.text()
  } catch {
    // ignore body read failures
  }
  if (text !== '') {
    try {
      const parsed: unknown = JSON.parse(text)
      if (isProblem(parsed)) return new ProblemError(parsed)
      if (typeof parsed === 'object' && parsed !== null) {
        const obj = parsed as { title?: unknown; detail?: unknown; error?: unknown; code?: unknown }
        const msg =
          (typeof obj.detail === 'string' && obj.detail) ||
          (typeof obj.error === 'string' && obj.error) ||
          (typeof obj.title === 'string' && obj.title) ||
          ''
        if (msg !== '') {
          return new ProblemError({
            status: res.status,
            title: typeof obj.title === 'string' && obj.title !== '' ? obj.title : msg,
            ...(typeof obj.detail === 'string' && obj.detail !== '' ? { detail: obj.detail } : {}),
            ...(typeof obj.code === 'string' ? { code: obj.code as Problem['code'] } : {}),
          })
        }
      }
    } catch {
      return new ProblemError({ status: res.status, title: text })
    }
  }
  return new ProblemError({ status: res.status, title: fallback })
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
  if (typeof answer.error === 'object' && answer.error !== null) {
    const errObj = answer.error as { error?: unknown }
    if (typeof errObj.error === 'string' && errObj.error !== '') {
      throw new ProblemError({ status: answer.response.status, title: errObj.error })
    }
  }
  throw new Error(`The API answered ${answer.response.status}`)
}
