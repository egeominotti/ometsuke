/* Health and the top bar on a live agent: the binary reads the fake Tetragon (the lab's GetInfo
   and recording) and its metrics (the lab's scrape), as it would read the real one, and every
   screen of it passes axe in both themes. */
import AxeBuilder from '@axe-core/playwright'
import { expect, test } from './binary.ts'
import { open } from './screens.ts'

test.use({ replay: { live: true } })

const STAGES = ['Kernel ring buffer', 'Agent queue', 'Missing process data', 'Stream to Ometsuke', 'Ometsuke ledger']

test('the connected Health page and the top bar read the agent', async ({ page }) => {
  await expect.poll(async () => ((await (await page.request.get('/api/v1/agent')).json()) as { state: string }).state).toBe('connected')
  await open(page, '/health')
  const main = page.getByRole('main')
  await expect(main.getByRole('heading', { level: 1 })).toHaveText('Health')
  await expect(main.getByText(/^Tetragon is connected and keeping up\. No event was lost since it connected\./)).toBeVisible()
  const rows = main.getByRole('table', { name: 'Loss by stage' }).getByRole('row').filter({ has: page.getByRole('cell') })
  await expect(rows).toHaveCount(5)
  for (const [i, name] of STAGES.entries()) await expect(rows.nth(i).getByRole('cell').first()).toHaveText(name)
  await expect(rows.first()).toContainText('202 received')
  const kernel = main.getByRole('region', { name: 'Kernel' })
  await expect(kernel.getByText('Kill a process', { exact: true })).toBeVisible()
  await expect(kernel.getByText('Refuse a system call', { exact: true })).toBeVisible()
  const agent = main.getByRole('region', { name: 'Agent' })
  await expect(agent).toContainText('Tetragon 1.8.0')
  await expect(agent).toContainText('Connected since')
  await expect(agent).toContainText('288 of 65,536, no evictions')

  const bar = page.getByRole('banner')
  await expect(bar.getByRole('link', { name: 'Tetragon 1.8.0 connected', exact: true })).toBeVisible()
  await expect(bar.getByRole('link', { name: 'Events lost 0', exact: true })).toBeVisible()
})

test('the connected Health page is accessible in both themes', async ({ page }, info) => {
  await expect.poll(async () => ((await (await page.request.get('/api/v1/agent')).json()) as { state: string }).state).toBe('connected')
  const blocking: string[] = []
  for (const theme of ['dark', 'light'] as const) {
    for (const size of [
      { width: 1440, height: 1000 },
      { width: 1024, height: 768 },
    ]) {
      await page.setViewportSize(size)
      await page.emulateMedia({ colorScheme: theme })
      await open(page, '/health')
      await expect(page.locator('html')).toHaveAttribute('data-theme', theme)
      await expect(page.getByRole('table', { name: 'Loss by stage' })).toBeVisible()
      const { violations } = await new AxeBuilder({ page }).analyze()
      info.annotations.push({ type: 'axe', description: `/health live ${theme} ${String(size.width)}: ${violations.map((v) => v.id).join(', ') || 'none'}` })
      for (const v of violations) blocking.push(`${theme} ${String(size.width)} ${v.impact ?? ''} ${v.id}: ${v.help}`)
    }
  }
  expect(blocking).toEqual([])
})

test.describe('the guard', () => {
  test.use({ replay: {} })

  // A 503 that is not `not_configured` is a failure the guard reports, unlike the state the
  // not-configured page draws.
  test('fails a test on a 503 that is not "not configured"', async ({ page }) => {
    test.fail()
    await page.route('**/api/v1/health', (route) =>
      route.fulfill({ status: 503, contentType: 'application/problem+json', body: JSON.stringify({ status: 503, title: 'Down', code: 'unavailable' }) }),
    )
    await open(page, '/health')
    await expect(page.getByRole('main').getByRole('heading', { level: 1 })).toHaveText('Health')
  })
})
