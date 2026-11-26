/* The console as the binary serves it: addresses, errors, the Host check, the security headers,
   the policy enforced in the browser, and nothing loaded from elsewhere. */
import { request as httpRequest } from 'node:http'
import { expect, test } from './binary.ts'
import { CHECKOUT_CONTAINER, fitsSideways, KWORKERD_EXEC, ledgerRow, open, replayed, selectedProcess, treeRow } from './screens.ts'

const TREE = `/tree/${CHECKOUT_CONTAINER}?process=${encodeURIComponent(KWORKERD_EXEC)}`

/** Every route of the interface (reference section 1), the not-found page and a deep link. */
const ROUTES = ['/', '/events', TREE, '/decisions', '/decisions/9999', '/graphs', '/policies', '/policies/x', '/policies/x/enforce']
  .concat(['/health', '/audit', '/settings', '/no-such-page'])

test.beforeEach(async ({ page }) => {
  await replayed(page, 11)
})

test('a deep link survives a reload', async ({ page }) => {
  await open(page, TREE)
  await expect(treeRow(page, 52714)).toHaveAttribute('aria-selected', 'true')
  await page.reload()
  await expect(page).toHaveURL(TREE)
  await expect(treeRow(page, 52714)).toHaveAttribute('aria-selected', 'true')
  await expect(selectedProcess(page).getByText('pid 52714, lived 3 ms')).toBeVisible()

  await open(page, '/events?kind=kprobe')
  await expect(ledgerRow(page, '14:02:11.482Z')).toHaveAttribute('aria-selected', 'true')
  const address = page.url()
  await page.reload()
  await expect(page).toHaveURL(address)
  await expect(ledgerRow(page, '14:02:11.482Z')).toHaveAttribute('aria-selected', 'true')
})

test('an unknown API path is a plain-text 404', async ({ request }) => {
  const response = await request.get('/api/v1/nope')
  expect(response.status()).toBe(404)
  expect(response.headers()['content-type']).toBe('text/plain; charset=utf-8')
  expect(await response.text()).toBe('404 page not found\n')
})

test('an unknown page is the console’s not-found page', async ({ page }) => {
  await open(page, '/no-such-page')
  await expect(page.getByRole('heading', { level: 1 })).toHaveText('Not found')
  await expect(page.getByText('There is no page at this address.')).toBeVisible()
  await expect(page.getByRole('main').getByRole('link', { name: 'Open the ledger' })).toHaveAttribute('href', '/events')
})

test('a foreign host is refused', async ({ console }) => {
  const port = Number(new URL(console.base).port)
  for (const path of ['/', '/events', '/api/v1/entries']) {
    const status = await new Promise<number | undefined>((resolve, reject) => {
      const req = httpRequest({ host: '127.0.0.1', port, path, headers: { Host: 'evil.example' } }, (res) => {
        res.resume()
        resolve(res.statusCode)
      })
      req.on('error', reject)
      req.end()
    })
    expect(status, `GET ${path} with Host: evil.example`).toBe(403)
  }
})

test('the document carries the security headers', async ({ page }) => {
  const response = await page.goto('/events')
  const headers = response?.headers() ?? {}
  const policy = Object.fromEntries(
    (headers['content-security-policy'] ?? '').split(';').map((d) => {
      const [name = '', ...values] = d.trim().split(/\s+/)
      return [name, values.join(' ')]
    }),
  )
  expect(policy).toMatchObject({
    'default-src': "'self'",
    'script-src': "'self'",
    'style-src': "'self'",
    'font-src': "'self'",
    'connect-src': "'self'",
    'object-src': "'none'",
    'base-uri': "'none'",
    'frame-ancestors': "'none'",
  })
  expect(policy['img-src']).toMatch(/^'self'( data:)?$/)
  expect(headers['content-security-policy']).not.toMatch(/unsafe-|\*|http:|https:/)
  expect(headers).toMatchObject({
    'x-content-type-options': 'nosniff',
    'referrer-policy': 'no-referrer',
    'cross-origin-opener-policy': 'same-origin',
    'cross-origin-resource-policy': 'same-origin',
  })
  expect(headers['permissions-policy']).toMatch(/camera=\(\)/)
  expect(headers['permissions-policy']).toMatch(/microphone=\(\)/)
})

test('the browser enforces the policy', async ({ page, guard }) => {
  guard.allow(/Content Security Policy/)
  await open(page, '/events')
  // Markup that made it into the page could not run or style it.
  await page.evaluate(() => {
    const script = document.createElement('script')
    script.textContent = 'window.__injected = 1'
    document.head.append(script)
    const style = document.createElement('style')
    style.textContent = 'body { display: none }'
    document.head.append(style)
  })
  await expect.poll(() => guard.take().map((v) => v.split(' ')[0])).toEqual(['script-src-elem', 'style-src-elem'])
  expect(await page.evaluate(() => (window as unknown as { __injected?: number }).__injected)).toBeUndefined()
  await expect(page.getByRole('main')).toBeVisible()
})

test('every route loads from the binary alone, without an error', async ({ page, guard }) => {
  guard.allow(/status of 404 .*\/api\/v1\/decisions\/9999\)$/)
  const asked = new Set<string>()
  page.on('request', (r) => asked.add(new URL(r.url()).pathname))
  for (const path of ROUTES) await open(page, path)
  // Through the sidebar, as an operator moves, too.
  for (const name of ['Overview', 'Events', 'Process tree', 'Decisions', 'Decision graphs', 'Policies', 'Audit log', 'Health', 'Settings']) {
    await page.getByRole('navigation', { name: 'Main' }).getByRole('link', { name, exact: true }).click()
    await expect(page.getByRole('main').getByRole('heading', { level: 1 })).toBeVisible()
  }
  // The fonts, the stylesheet, the script, the icon and the API were all asked of this origin;
  // the guard fails the test on any request elsewhere, any console error and any CSP violation.
  const kinds = [...asked].map((p) => p.replace(/-[\w-]{8}\.(\w+)$/, '.$1'))
  for (const want of ['/theme-boot.js', '/api/v1/entries', '/api/v1/stream', '/api/v1/density', '/api/v1/containers']) {
    expect(kinds).toContain(want)
  }
  expect(kinds.some((p) => p.endsWith('.woff2'))).toBe(true)
  expect(kinds.some((p) => p.endsWith('.css'))).toBe(true)
})

test('the served build holds no fixture', async ({ page, request }) => {
  await open(page, '/')
  const scripts = await page.evaluate(() => [...document.scripts].map((s) => s.src).filter((src) => src !== ''))
  expect(scripts.length).toBeGreaterThan(0)
  for (const src of scripts) {
    const body = await (await request.get(src)).text()
    for (const words of ['Case 0142', '1.8.0 connected', 'shadow-write-guard', 'exec-in-container', 'entry-01']) {
      expect(body, `${src} holds "${words}"`).not.toContain(words)
    }
  }
})

for (const path of ['/', '/events', TREE, '/policies']) {
  test(`no sideways scroll at 1024 on ${path.split('?')[0] ?? path}`, async ({ page }) => {
    await page.setViewportSize({ width: 1024, height: 768 })
    await open(page, path)
    const { scroll, client } = await fitsSideways(page)
    expect(scroll).toBeLessThanOrEqual(client)
  })
}
