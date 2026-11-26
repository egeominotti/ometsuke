import { describe, expect, it, vi } from 'vitest'
import { createHttpClient } from './client'

describe('the policy API', () => {
  it('sends the exact name and reason with the mutation token', async () => {
    sessionStorage.setItem('ometsuke-token', 'Q2VYHBRK7TZ3M5XWJ4DNPAFLC6')
    const fetch = vi.fn<(request: Request) => Promise<Response>>().mockResolvedValue(new Response(null, { status: 204 }))
    const api = createHttpClient({ fetch: fetch as typeof globalThis.fetch }).policies
    await api.switchToEnforce('a.b', 'reviewed')
    await api.returnToWatching('a.b', 'watch again')
    for (const [index, mode, reason] of [[0,'enforce','reviewed'],[1,'watch','watch again']] as const) {
      const request = fetch.mock.calls[index]?.[0]
      expect(request).toBeDefined()
      expect(new URL(request!.url).pathname).toBe('/api/v1/policies/a.b/' + mode)
      expect(request!.headers.get('Ometsuke-Token')).toBe('Q2VYHBRK7TZ3M5XWJ4DNPAFLC6')
      expect(await request!.json()).toEqual({ reason, confirm: 'a.b' })
    }
  })

  it('maps a validation with problems and the name of the operator', async () => {
    sessionStorage.setItem('ometsuke-token', 'Q2VYHBRK7TZ3M5XWJ4DNPAFLC6')
    const fetch = vi.fn<(request: Request) => Promise<Response>>().mockResolvedValue(Response.json({ name: 'checked', problems: [{ path: '/spec', message: 'bad' }], sealed_as: 'ada', schema_version: 'test-version' }))
    const api = createHttpClient({ fetch: fetch as typeof globalThis.fetch }).policies
    expect(await api.validate('example')).toEqual({ name: 'checked', problems: [{ path: '/spec', message: 'bad' }], sealedAs: 'ada', schemaVersion: 'test-version' })
    const request = fetch.mock.calls[0]?.[0]
    expect(await request!.json()).toEqual({ text: 'example' })
  })
})
