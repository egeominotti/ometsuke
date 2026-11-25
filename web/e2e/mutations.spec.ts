/* A request that changes something, sent by a real browser from the console's own page: it passes
   the guard only with the token the page carries, under the page's own Referrer-Policy (no-referrer),
   which leaves the Origin of a same-origin fetch in place. No operation changes anything yet, so a
   request that passes gets the router's 405. */
import { expect, test } from './binary.ts'
import { open, replayed } from './screens.ts'

test('the page carries a token, and a POST passes the guard only with it', async ({ page, guard }) => {
  // Chromium logs each refused request; these are the ones the test sends on purpose.
  guard.allow(/the server responded with a status of (403|405|415)/)
  await replayed(page, 11)
  await open(page, '/')
  const token = await page.locator('meta[name="ometsuke-token"]').getAttribute('content')
  expect(token).toMatch(/^[A-Za-z0-9_-]{16,}$/)

  const answers = await page.evaluate(async (token) => {
    const post = async (headers: Record<string, string>) => {
      const response = await fetch('/api/v1/entries', { method: 'POST', headers, body: '{}' })
      const text = await response.text()
      return { status: response.status, code: text.startsWith('{') ? (JSON.parse(text) as { code?: string }).code : undefined }
    }
    return {
      own: await post({ 'Content-Type': 'application/json', 'Ometsuke-Token': token ?? '' }),
      noToken: await post({ 'Content-Type': 'application/json' }),
      form: await post({ 'Content-Type': 'application/x-www-form-urlencoded', 'Ometsuke-Token': token ?? '' }),
    }
  }, token)
  expect(answers).toEqual({
    own: { status: 405, code: undefined },
    noToken: { status: 403, code: 'forbidden_token' },
    form: { status: 415, code: 'not_json' },
  })
})

test('a new run gives the page a new token', async ({ page, console, guard }) => {
  // While the server is down, the browser reports the refused stream; nothing else may fail.
  guard.allow(/net::ERR_CONNECTION_REFUSED/)
  await replayed(page, 11)
  await open(page, '/')
  const first = await page.locator('meta[name="ometsuke-token"]').getAttribute('content')
  await console.stop()
  await console.start()
  await page.reload()
  await expect(page.locator('meta[name="ometsuke-token"]')).not.toHaveAttribute('content', first ?? '')
})
