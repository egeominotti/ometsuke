import { describe, expect, it, vi } from 'vitest'
import { createHttpClient } from './client'

function json(body: unknown, status = 200): Response {
  return new Response(JSON.stringify(body), { status, headers: { 'content-type': 'application/json' } })
}

describe('the status over HTTP', () => {
  it('reads the readings the server has and leaves the rest absent', async () => {
    const fetch = vi.fn(() => Promise.resolve(json({ tetragon: { text: '1.8.0 connected', tone: 'success' }, lost: { text: '3', tone: 'warning' } })))
    const client = createHttpClient({ fetch: fetch as unknown as typeof globalThis.fetch })
    expect(await client.status.instruments()).toEqual({ tetragon: { text: '1.8.0 connected', tone: 'success' }, lost: { text: '3', tone: 'warning' } })
    expect(new URL((fetch.mock.calls[0] as unknown as [Request])[0].url).pathname).toBe('/api/v1/status')
  })

  it('maps every reading field by field', async () => {
    const all = {
      host: 'lab-vm-01',
      tetragon: { text: 'replaying a recording', tone: 'info' },
      lost: { text: '0', tone: 'success' },
      enforcing: '1 of 5 policies',
      budget: "12% of today's cap",
      waiting: 2,
    }
    const client = createHttpClient({ fetch: (() => Promise.resolve(json(all))) as unknown as typeof globalThis.fetch })
    expect(await client.status.instruments()).toEqual(all)
  })

  it('rejects an answer that is not one', async () => {
    const client = createHttpClient({ fetch: (() => Promise.resolve(new Response('no', { status: 500 }))) as unknown as typeof globalThis.fetch })
    await expect(client.status.instruments()).rejects.toThrow()
  })
})
