/* What every screen owes besides its looks, in both themes: no serious or critical accessibility
   violation at the canvas width and at 1024×768, and no sideways scroll of the page at 1024×768
   (wide ledgers scroll inside their panel). */
import AxeBuilder from '@axe-core/playwright'
import { expect, test, type Page } from '@playwright/test'
import { openScreen } from './capture.ts'
import { screens, type ScreenCase } from './screens.ts'
import { THEMES, boardFile, canvasSize, nameOf, type Theme } from './sources.ts'

const NARROW = { width: 1024, height: 768 }
const BLOCKING = new Set(['serious', 'critical'])

/** The serious and critical violations of the page as it stands, each with the elements it names. */
async function violations(page: Page): Promise<string[]> {
  const results = await new AxeBuilder({ page }).analyze()
  return results.violations
    .filter((v) => BLOCKING.has(v.impact ?? ''))
    .map((v) => `${v.impact ?? ''} ${v.id}: ${v.help} at ${v.nodes.map((n) => n.target.join(' ')).join(', ')}`)
}

async function at(page: Page, screen: ScreenCase, theme: Theme, size: { width: number; height: number }): Promise<void> {
  await page.setViewportSize(size)
  await page.emulateMedia({ colorScheme: theme })
  await openScreen(page, screen)
}

for (const screen of screens) {
  for (const theme of THEMES) {
    test(`${screen.mockup} is accessible in the ${theme} theme`, async ({ page }) => {
      await at(page, screen, theme, canvasSize(boardFile(nameOf(screen.mockup), theme)))
      expect(await violations(page)).toEqual([])
      await at(page, screen, theme, NARROW)
      expect(await violations(page)).toEqual([])
    })

    test(`${screen.mockup} does not scroll sideways at 1024 in the ${theme} theme`, async ({ page }) => {
      await at(page, screen, theme, NARROW)
      const { scroll, client } = await page.evaluate(() => ({
        scroll: document.documentElement.scrollWidth,
        client: document.documentElement.clientWidth,
      }))
      expect(scroll).toBeLessThanOrEqual(client)
    })
  }
}
