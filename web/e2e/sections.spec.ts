import { fitsSideways, open } from './screens.ts'
import { expect, test } from './stubs/models.ts'

test.use({ liveAgent: true, viewport: { width: 1024, height: 768 } })

test('the connected console shows each section and counts the waiting case', async ({ page }) => {
  const pages = [
    ['/', 'Overview'], ['/events', 'Events'], ['/tree', 'Process tree'], ['/decisions', 'Decisions'], ['/graphs', 'Decision graphs'],
    ['/policies', 'Policies'], ['/health', 'Health'], ['/audit', 'Audit log'], ['/settings', 'Settings'],
  ] as const
  await expect.poll(async () => {
    const reply = await page.request.get('/api/v1/status')
    const status = await reply.json() as { waiting?: number }
    return status.waiting
  }, { timeout: 15_000 }).toBe(1)
  for (const [url, title] of pages) {
    await open(page, url)
    const main = page.getByRole('main')
    await expect(main.getByRole('heading', { level: 1 })).toHaveText(title)
    await expect(main.getByRole('heading', { name: /Not built yet|This instance replays a recording/ })).toHaveCount(0)
    const content = await main.innerText()
    for (const word of ['Case 0142', 'shadow-write-guard']) expect(content).not.toContain(word)
    const size = await fitsSideways(page)
    expect(size.scroll, url).toBeLessThanOrEqual(size.client)
  }
  const bar = page.getByRole('banner')
  await expect(bar).toContainText('1.8.0 connected')
  for (const name of ['Tetragon', 'Events lost', 'Enforcing', 'Judgment budget']) {
    const instrument = bar.getByRole('link', { name: new RegExp('^' + name + ' ') })
    await expect(instrument).toBeVisible()
    await expect(instrument).not.toContainText('not available')
  }
  await expect(page.getByRole('navigation').getByRole('link', { name: /Decisions.*1/ })).toBeVisible()
})
