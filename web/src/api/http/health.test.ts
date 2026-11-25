import { describe, expect, it, vi } from 'vitest'
import { NotAvailableError } from '../client'
import { createHttpHealth } from './health'

function json(body: unknown, status = 200, type = 'application/json'): Response {
  return new Response(JSON.stringify(body), { status, headers: { 'content-type': type } })
}

function healthWith(answer: () => Response) {
  const fetch = vi.fn((input: Request | string | URL) => {
    void input
    return Promise.resolve(answer())
  })
  return { health: createHttpHealth({ fetch: fetch as unknown as typeof globalThis.fetch }), fetch }
}

const report = {
  summary: [{ kind: 'text', text: 'Tetragon is connected and keeping up. No event was lost since it connected.' }],
  stages: [
    {
      stage: 'Kernel ring buffer',
      what: 'Programs in the kernel write here. When it is full the event is dropped.',
      load: '6,180 received',
      lost: { count: 3, at: '2026-11-25T13:41:00Z' },
      tone: 'warning',
    },
    { stage: 'Ometsuke ledger', what: 'Written to the local database.', load: '6,180 in 15 minutes', lost: { count: 0, at: null }, tone: 'success' },
  ],
  kernel: { line: 'Linux 6.8.0, arm64, BTF present', probes: [{ name: 'Kill a process', note: 'signal helper', state: 'available', tone: 'success' }] },
  agent: {
    version: 'Tetragon 1.8.0',
    socket: 'unix:///var/run/tetragon/tetragon.sock',
    connected_since: '2026-11-25T06:12:40Z',
    rows: [{ label: 'Event filter', value: 'none', mono: true }],
    notice: { title: 'Anyone who can open this socket can change kernel policy', text: 'Tetragon does not ask who is calling.' },
  },
}

describe('health over HTTP', () => {
  it('maps the report field by field', async () => {
    const { health, fetch } = healthWith(() => json(report))
    expect(await health.report()).toEqual({
      summary: ['Tetragon is connected and keeping up. No event was lost since it connected.'],
      stages: [
        {
          stage: 'Kernel ring buffer',
          what: 'Programs in the kernel write here. When it is full the event is dropped.',
          load: '6,180 received',
          lost: { count: 3, at: '2026-11-25T13:41:00Z' },
          tone: 'warning',
        },
        { stage: 'Ometsuke ledger', what: 'Written to the local database.', load: '6,180 in 15 minutes', lost: { count: 0, at: null }, tone: 'success' },
      ],
      kernel: { line: 'Linux 6.8.0, arm64, BTF present', probes: [{ name: 'Kill a process', note: 'signal helper', state: 'available', tone: 'success' }] },
      agent: {
        version: 'Tetragon 1.8.0',
        socket: 'unix:///var/run/tetragon/tetragon.sock',
        connectedSince: '2026-11-25T06:12:40Z',
        rows: [{ label: 'Event filter', value: 'none', mono: true }],
        notice: { title: 'Anyone who can open this socket can change kernel policy', text: 'Tetragon does not ask who is calling.' },
      },
    })
    expect(new URL((fetch.mock.calls[0]?.[0] as Request).url).pathname).toBe('/api/v1/health')
  })

  it('leaves connectedSince out when the server does, before the first connection', async () => {
    const { connected_since, ...agent } = report.agent
    void connected_since
    const { health } = healthWith(() => json({ ...report, agent }))
    const view = await health.report()
    expect('connectedSince' in view.agent).toBe(false)
  })

  it('maps the overview clause', async () => {
    const { health, fetch } = healthWith(() => json({ clause: [{ kind: 'tone', text: 'None were lost.', tone: 'success' }] }))
    expect(await health.overview()).toEqual({ clause: [{ tone: 'success', text: 'None were lost.' }] })
    expect(new URL((fetch.mock.calls[0]?.[0] as Request).url).pathname).toBe('/api/v1/health/overview')
  })

  it('rejects a not configured answer as the area not available, in the server words', async () => {
    const problem = { status: 503, code: 'not_configured', title: 'This instance replays a recording', detail: 'A recording has no kernel behind it.' }
    const { health } = healthWith(() => json(problem, 503, 'application/problem+json'))
    const error = (await health.report().catch((e: unknown) => e)) as NotAvailableError
    expect(error).toBeInstanceOf(NotAvailableError)
    expect(error.area).toBe('health')
    expect(error.why).toEqual({ heading: 'This instance replays a recording', text: 'A recording has no kernel behind it.' })
  })
})
