/* A request that changes something, sent by a real browser from the console's own page. The token is
   in no page: only the link Ometsuke printed carries it, in the fragment. A request with it passes the
   guard under the page's own Referrer-Policy (no-referrer), which leaves the Origin of a same-origin
   fetch in place. No operation changes anything yet, so a request that passes gets the router's 405. */
import type { Page } from '@playwright/test'
import { expect, test } from './binary.ts'
import { replayed, settled } from './screens.ts'

/** The token the console holds, as it keeps it, or '' for none. */
const held = (page: Page) =>
  page.evaluate(() => sessionStorage.getItem('ometsuke-token') ?? localStorage.getItem('ometsuke-token') ?? '')

/** Sends POSTs of `{}` from the page, with the token it holds or without one, and as a form. */
const posts = async (page: Page) =>
  page.evaluate(async (token) => {
    const post = async (headers: Record<string, string>) => {
      const response = await fetch('/api/v1/entries', { method: 'POST', headers, body: '{}' })
      const text = await response.text()
      return { status: response.status, code: text.startsWith('{') ? (JSON.parse(text) as { code?: string }).code : undefined }
    }
    return {
      held: token === '' ? undefined : await post({ 'Content-Type': 'application/json', 'Ometsuke-Token': token }),
      none: await post({ 'Content-Type': 'application/json' }),
      form: await post({ 'Content-Type': 'application/x-www-form-urlencoded', 'Ometsuke-Token': token }),
    }
  }, await held(page))

test('the printed link hands the console its token, and the address and the page keep none', async ({ page, console, guard }) => {
  // Chromium logs each refused request; these are the ones the test sends on purpose.
  guard.allow(/the server responded with a status of (403|405|415)/)
  await replayed(page, 11)
  const link = console.link()
  const token = new URL(link).hash.replace('#k=', '')
  await page.goto(link)
  await settled(page)
  expect(page.url()).toBe(`${console.base}/`)
  expect(await held(page)).toBe(token)
  expect(await page.content()).not.toContain(token)
  expect(await (await page.request.get('/')).text()).not.toContain(token)
  expect(await posts(page)).toEqual({
    held: { status: 405, code: undefined },
    none: { status: 403, code: 'forbidden_token' },
    form: { status: 415, code: 'not_json' },
  })
})

test('a page opened without the link holds no token and can change nothing', async ({ page, guard }) => {
  guard.allow(/the server responded with a status of (403|415)/)
  await replayed(page, 11)
  await page.goto('/policies')
  await settled(page)
  expect(await held(page)).toBe('')
  const answers = await posts(page)
  expect(answers.held).toBeUndefined()
  expect(answers.none).toEqual({ status: 403, code: 'forbidden_token' })
})

test('the token of an earlier run is refused, and the new link replaces it', async ({ page, console, guard }) => {
  // While the server is down, the browser reports the refused stream; the refusals are on purpose.
  guard.allow(/net::ERR_CONNECTION_REFUSED|the server responded with a status of (403|405|415)/)
  await replayed(page, 11)
  await page.goto(console.link())
  await settled(page)
  const first = await held(page)
  await console.stop()
  await console.start()
  await page.reload()
  await settled(page)
  expect(await held(page)).toBe(first)
  expect((await posts(page)).held).toEqual({ status: 403, code: 'forbidden_token' })

  const fresh = console.link()
  expect(fresh).not.toContain(first)
  await page.goto(fresh)
  await settled(page)
  expect(await held(page)).not.toBe(first)
  expect((await posts(page)).held).toEqual({ status: 405, code: undefined })
})
