import { describe, expect, it, vi } from 'vitest'
import { DEMO_API_NOTICE, DEMO_READ_ONLY, demoFetch, guardApiLinks } from './demoFetch'

const ORIGIN = 'https://ometsuke.dev'

function setup() {
  const original = vi.fn<typeof fetch>(() => Promise.resolve(new Response('static')))
  return { original, fetch: demoFetch(original, ORIGIN) }
}

describe('demoFetch', () => {
  it('answers API reads in the page, with a problem the panels can show, and sends nothing', async () => {
    const { original, fetch } = setup()
    for (const url of ['/api/v1/nodes/forensics', `${ORIGIN}/api/v1/ai-agents`, new URL('/auth/session', ORIGIN)]) {
      const res = await fetch(url)
      expect(res.status).toBe(404)
      expect(res.headers.get('Content-Type')).toBe('application/problem+json')
      expect(await res.json()).toEqual({ type: 'about:blank', title: DEMO_API_NOTICE, status: 404 })
    }
    expect(original).not.toHaveBeenCalled()
  })

  it('refuses API changes as read-only without sending the body', async () => {
    const { original, fetch } = setup()
    const res = await fetch('/api/v1/nodes/tokens', { method: 'POST', body: '{"label":"x"}' })
    expect(res.status).toBe(403)
    expect(await res.json()).toEqual({ type: 'about:blank', title: DEMO_READ_ONLY, status: 403 })
    const viaRequest = await fetch(new Request(`${ORIGIN}/api/v1/nodes/n1`, { method: 'DELETE' }))
    expect(viaRequest.status).toBe(403)
    expect(original).not.toHaveBeenCalled()
  })

  it('passes everything else through: the demo’s own files and other origins', async () => {
    const { original, fetch } = setup()
    await fetch('/demo/assets/index.js')
    await fetch('https://example.com/api/v1/status')
    expect(original).toHaveBeenCalledTimes(2)
  })
})

describe('guardApiLinks', () => {
  it('keeps download links to the API from leaving the demo', () => {
    const download = document.createElement('a')
    download.href = '/api/v1/audit/worm-archive'
    const label = document.createElement('span')
    label.textContent = 'Download'
    download.append(label)
    const screen = document.createElement('a')
    screen.href = '/demo/events'
    document.body.append(download, screen)
    guardApiLinks(document)
    const blocked = new MouseEvent('click', { bubbles: true, cancelable: true })
    label.dispatchEvent(blocked)
    expect(blocked.defaultPrevented).toBe(true)
    const allowed = new MouseEvent('click', { bubbles: true, cancelable: true })
    screen.dispatchEvent(allowed)
    expect(allowed.defaultPrevented).toBe(false)
    download.remove()
    screen.remove()
  })
})
