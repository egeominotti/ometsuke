import { describe, expect, it, vi } from 'vitest'
import { NotAvailableError } from '../client'
import { createHttpAudit } from './audit'

function json(body: unknown, status = 200, type = 'application/json'): Response {
  return new Response(JSON.stringify(body), { status, headers: { 'content-type': type } })
}

function auditWith(answer: () => Response) {
  const fetch = vi.fn((input: Request | string | URL) => {
    void input
    return Promise.resolve(answer())
  })
  return { audit: createHttpAudit({ fetch: fetch as unknown as typeof globalThis.fetch }), fetch }
}

const row = {
  id: 7,
  at: '2026-11-25T14:02:11Z',
  verdict: 'rejected',
  what: 'Rejected: Kill pid 44817',
  target: 'pid 44817, /usr/bin/rsync',
  reason: 'Known backup job.',
  by: "Ada, editing Ometsuke's draft",
  reason_source: 'draft-edited',
}

describe('the audit log over HTTP', () => {
  it('maps the rows field by field, keeping by and leaving the reason source to the server', async () => {
    const { audit, fetch } = auditWith(() => json({ rows: [row] }))
    expect(await audit.entries()).toEqual({
      rows: [
        {
          at: '2026-11-25T14:02:11Z',
          verdict: 'rejected',
          what: 'Rejected: Kill pid 44817',
          target: 'pid 44817, /usr/bin/rsync',
          reason: 'Known backup job.',
          by: "Ada, editing Ometsuke's draft",
        },
      ],
    })
    expect(new URL((fetch.mock.calls[0]?.[0] as Request).url).pathname).toBe('/api/v1/audit')
  })

  it('answers an empty log as no rows', async () => {
    const { audit } = auditWith(() => json({ rows: [] }))
    expect(await audit.entries()).toEqual({ rows: [] })
  })

  it('offers the export by its path, without asking the server', () => {
    const { audit, fetch } = auditWith(() => json({}))
    expect(audit.exportTo()).toBe('/api/v1/audit/export')
    expect(fetch).not.toHaveBeenCalled()
  })

  it('rejects a not configured answer as the area not available, in the server words', async () => {
    const problem = { status: 503, code: 'not_configured', title: 'Not built yet', detail: 'This section arrives with a later task of the plan.' }
    const { audit } = auditWith(() => json(problem, 503, 'application/problem+json'))
    const error = (await audit.entries().catch((e: unknown) => e)) as NotAvailableError
    expect(error).toBeInstanceOf(NotAvailableError)
    expect(error.area).toBe('audit')
  })
})
