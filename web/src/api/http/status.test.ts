import { describe, expect, it, vi } from 'vitest'
import { createHttpClient } from './client'

describe('the status over HTTP', () => {
  it('has no instruments of its own and asks the API nothing', async () => {
    const fetch = vi.fn()
    const client = createHttpClient({ fetch: fetch as unknown as typeof globalThis.fetch })
    expect(await client.status.instruments()).toEqual({})
    expect(fetch).not.toHaveBeenCalled()
  })
})
