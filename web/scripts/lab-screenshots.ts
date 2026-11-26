/** Captures the three views of TestLabLive while its isolated container and fixture exist. */
import { mkdir } from 'node:fs/promises'
import { isAbsolute, join } from 'node:path'
import { chromium } from '@playwright/test'

const [origin, id, dir] = process.argv.slice(2)
if (!origin || !/^http:\/\/127\.0\.0\.1:\d+$/.test(origin) || !id || !/^\d+$/.test(id) || !dir || !isAbsolute(dir)) {
  throw new Error('Expected a loopback console origin, the case number and an absolute output directory')
}
const routes = [
  ['health', '/health', 'Health'],
  ['policy', '/policies/ometsuke-lab-enforce', 'ometsuke-lab-enforce'],
  ['case', '/decisions/' + id, 'Evidence'],
] as const
await mkdir(dir, { recursive: true, mode: 0o700 })
const browser = await chromium.launch()
try {
  for (const theme of ['dark', 'light'] as const) {
    const page = await browser.newPage({ viewport: { width: 1440, height: 1000 }, colorScheme: theme })
    await page.route('**/*', (route) =>
      new URL(route.request().url()).origin === origin ? route.continue() : route.abort(),
    )
    for (const [name, path, mustShow] of routes) {
      await page.goto(origin + path)
      const landmark = name === 'case' ? page.getByRole('table', { name: mustShow }) : page.getByRole('heading', { name: mustShow, exact: true })
      await landmark.waitFor({ timeout: 8_000 })
      await page.waitForFunction(() => document.querySelector('main') && !document.querySelector('[aria-busy="true"]'))
      await page.evaluate(() => document.fonts.ready)
      await page.screenshot({ path: join(dir, name + '-' + theme + '.png'), animations: 'disabled' })
    }
    await page.close()
  }
} finally {
  await browser.close()
}
