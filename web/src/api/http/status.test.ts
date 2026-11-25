import { describe, expect, it, vi } from 'vitest'
import { makeEntry } from '../testkit'
import { createHttpClient } from './client'

/** A client whose ledger list answers with `entries`. */
function clientAnswering(entries: ReturnType<typeof makeEntry>[]) {
  const fetch = vi.fn(() =>
    Promise.resolve(
      new Response(JSON.stringify({ entries, next: null }), { headers: { 'content-type': 'application/json' } }),
    ),
  )
  return { client: createHttpClient({ fetch: fetch as unknown as typeof globalThis.fetch }), fetch }
}

describe('the status over HTTP', () => {
  it('takes the host from the newest entry and asks for one entry only', async () => {
    const { client, fetch } = clientAnswering([makeEntry('a', { node: 'lab-vm-01' })])
    expect(await client.status.instruments()).toEqual({ host: 'lab-vm-01' })
    const url = new URL((fetch.mock.calls[0] as unknown as [Request])[0].url)
    expect(url.pathname + url.search).toBe('/api/v1/entries?limit=1')
  })

  it('has no host for an empty ledger', async () => {
    const { client } = clientAnswering([])
    expect(await client.status.instruments()).toEqual({})
  })

  it('has no host when the entry names no node', async () => {
    const { client } = clientAnswering([makeEntry('a', { node: '' })])
    expect(await client.status.instruments()).toEqual({})
  })
})
