import { describe, expect, it } from 'vitest'
import { NotAvailableError, ProblemError } from '../client'
import { unwrap } from './problem'

const answer = (status: number, error: unknown) => ({ error, response: new Response(null, { status }) })

const NOT_CONNECTED = {
  title: 'Not connected to Tetragon',
  status: 503,
  code: 'not_configured',
  detail: 'Start Ometsuke with -tetragon unix:///var/run/tetragon/tetragon.sock.',
} as const

describe('unwrap', () => {
  it('returns the data', () => {
    expect(unwrap('policies', { data: { rows: [] }, response: new Response(null, { status: 200 }) })).toEqual({ rows: [] })
  })

  it('reads not_configured in an area as that area not configured, in the words of the server', () => {
    const failure = catching(() => unwrap('policies', answer(503, NOT_CONNECTED)))
    expect(failure).toBeInstanceOf(NotAvailableError)
    expect((failure as NotAvailableError).area).toBe('policies')
    expect((failure as NotAvailableError).why).toEqual({ heading: NOT_CONNECTED.title, text: NOT_CONNECTED.detail })
  })

  it('takes a not_configured without a detail as a heading alone', () => {
    const failure = catching(() => unwrap('health', answer(503, { title: 'Not configured', status: 503, code: 'not_configured' })))
    expect((failure as NotAvailableError).why).toEqual({ heading: 'Not configured', text: '' })
  })

  it('reads not_configured outside an area as a problem', () => {
    const failure = catching(() => unwrap(undefined, answer(503, NOT_CONNECTED)))
    expect(failure).toBeInstanceOf(ProblemError)
    expect((failure as ProblemError).problem).toEqual(NOT_CONNECTED)
  })

  it('reads any other problem as a problem', () => {
    const notFound = { title: 'Not found', status: 404, code: 'not_found', detail: 'entry 9: not found' }
    const failure = catching(() => unwrap('policies', answer(404, notFound)))
    expect(failure).toBeInstanceOf(ProblemError)
    expect((failure as ProblemError).message).toBe('Not found')
    const refused = { title: 'Console token refused', status: 403, code: 'forbidden_token' }
    expect(catching(() => unwrap('decisions', answer(403, refused)))).toBeInstanceOf(ProblemError)
  })

  it('reads a body that is not a problem as an Error naming the status', () => {
    for (const body of ['<html>', { title: 1, status: 500 }, null, undefined]) {
      const failure = catching(() => unwrap('policies', answer(500, body)))
      expect(failure).not.toBeInstanceOf(ProblemError)
      expect(failure).not.toBeInstanceOf(NotAvailableError)
      expect((failure as Error).message).toBe('The API answered 500')
    }
  })
})

function catching(run: () => unknown): unknown {
  try {
    run()
  } catch (error) {
    return error
  }
  throw new Error('it did not throw')
}
