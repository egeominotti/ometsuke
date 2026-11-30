/* The console from the keyboard alone: the skip link, the sidebar, the focus ring, the ledger's
   arrows, the stream's hold, the lineage and the Operator menu's theme. */
import type { Page } from '@playwright/test'
import { expect, test } from './binary.ts'
import { CHECKOUT_TIMES, ledgerRow, ledgerRows, open, replayed, selectedEntry, treeRow } from './screens.ts'

const SIDEBAR = [
  'Overview',
  'Events',
  'Alert',
  'Process tree',
  'Kernel live',
  'Memory forensics',
  'Incident timeline',
  'Decisions',
  'Decision graphs',
  'Policies',
  'Kernel hardening',
  'Firewall',
  'Firewall live',
  'Audit log',
  'DFIR sweep',
  'Governance',
  'Health',
  'Nodes',
  'Settings',
  'Model usage',
]

/** The accessible text of the focused element. */
const focused = (page: Page): Promise<string> =>
  page.evaluate(() => {
    const el = document.activeElement as HTMLElement | null
    return el?.getAttribute('aria-label') ?? el?.innerText.trim() ?? ''
  })

/** The focused element's ring and the colour `--focus` resolves to in the current theme. */
const ring = (page: Page) =>
  page.evaluate(() => {
    const el = document.activeElement as HTMLElement
    const s = getComputedStyle(el)
    const probe = document.createElement('span')
    probe.style.color = 'var(--focus)'
    document.body.append(probe)
    const focus = getComputedStyle(probe).color
    probe.remove()
    return { outline: `${s.outlineWidth} ${s.outlineStyle} ${s.outlineColor}`, offset: s.outlineOffset, focus }
  })

// Every test but the live one opens the console once the replay is over.
test.beforeEach(async ({ page, replay }) => {
  if (replay.speed === undefined) await replayed(page, 11)
})

test('the first Tab stop skips to the page', async ({ page }) => {
  await open(page, '/events')
  await page.keyboard.press('Tab')
  await expect(page.getByRole('link', { name: 'Skip to the page' })).toBeFocused()
  await page.keyboard.press('Enter')
  await expect(page.getByRole('main')).toBeFocused()
})

test('following a link of the page by keyboard moves the focus to the new page and says its title', async ({ page }) => {
  await open(page, '/')
  const link = page.getByRole('main').getByRole('link', { name: 'Open the ledger' }).first()
  await link.focus()
  await page.keyboard.press('Enter')
  await expect(page).toHaveURL(/\/events/)
  await expect(page.getByRole('main')).toBeFocused()
  await expect(page.locator('#route-announcer')).toHaveText('Events')
  // Tab goes on from the page, not from the top of the document.
  await page.keyboard.press('Tab')
  expect(await page.evaluate(() => document.getElementById('page')?.contains(document.activeElement))).toBe(true)
})

test('the first load moves nothing and says nothing', async ({ page }) => {
  await open(page, '/events')
  await expect(page.locator('#route-announcer')).toHaveText('')
  expect(await page.evaluate(() => document.activeElement === document.body)).toBe(true)
})

test('the skip link shows while it has the focus', async ({ page }) => {
  await open(page, '/events')
  await page.keyboard.press('Tab')
  await expect(page.getByRole('link', { name: 'Skip to the page' })).toBeFocused()
  const skip = page.getByRole('link', { name: 'Skip to the page' })
  await expect(skip).toBeInViewport({ ratio: 1 })
  expect(await skip.evaluate((el) => getComputedStyle(el).clipPath)).toBe('none')
  const box = await skip.boundingBox()
  expect(box?.width).toBeGreaterThan(100)
  expect(box?.height).toBeGreaterThan(20)
  // Out of the focus it is hidden again.
  await page.keyboard.press('Tab')
  await expect(skip).not.toBeInViewport()
})

test('every sidebar link is reached by Tab alone', async ({ page }) => {
  await open(page, '/events')
  const reached = new Set<string>()
  for (let i = 0; i < 60 && reached.size < SIDEBAR.length; i++) {
    await page.keyboard.press('Tab')
    const inSidebar = await page.evaluate(() => document.activeElement?.closest('nav[aria-label="Main"]') !== null)
    if (inSidebar) reached.add(await focused(page))
  }
  expect([...reached]).toEqual(SIDEBAR)
  // Enter follows the link.
  await page.getByRole('navigation', { name: 'Main' }).getByRole('link', { name: 'Health' }).focus()
  await page.keyboard.press('Enter')
  await expect(page).toHaveURL('/health')
})

for (const theme of ['dark', 'light'] as const) {
  test(`the focus ring is 2px solid focus at 2px in the ${theme} theme`, async ({ page }) => {
    await page.emulateMedia({ colorScheme: theme })
    await open(page, '/events')
    await expect(page.locator('html')).toHaveAttribute('data-theme', theme)
    const stops = [
      page.getByRole('link', { name: 'Skip to the page' }),
      page.getByRole('navigation', { name: 'Main' }).getByRole('link', { name: 'Events' }),
      page.getByRole('button', { name: 'Operator' }),
      page.getByRole('button', { name: 'Pause live updates' }),
      page.getByRole('combobox', { name: 'Kind' }),
      ledgerRows(page).first(),
      page.getByRole('link', { name: 'See its lineage' }),
    ]
    // Focus from the keyboard: Tab until each stop holds the focus.
    for (const stop of stops) {
      for (let i = 0; i < 60 && !(await stop.evaluate((el) => el === document.activeElement)); i++) await page.keyboard.press('Tab')
      await expect(stop).toBeFocused()
      const { outline, offset, focus } = await ring(page)
      expect(outline, await focused(page)).toBe(`2px solid ${focus}`)
      expect(offset).toBe('2px')
    }
  })
}

test('the arrows move the ledger’s selection and its detail', async ({ page }) => {
  await open(page, '/events')
  const first = ledgerRows(page).first()
  await expect(first).toHaveAttribute('aria-selected', 'true')
  await first.focus()

  await page.keyboard.press('ArrowDown')
  await expect(ledgerRow(page, CHECKOUT_TIMES[1] ?? '')).toBeFocused()
  await expect(ledgerRow(page, CHECKOUT_TIMES[1] ?? '')).toHaveAttribute('aria-selected', 'true')
  await expect(selectedEntry(page).getByText('14:02:11.482Z, kprobe on tcp_connect')).toBeVisible()
  await expect(page.locator('[role="grid"] [aria-selected="true"]')).toHaveCount(1)

  await page.keyboard.press('End')
  await expect(ledgerRow(page, '13:58:02.330Z')).toBeFocused()
  await expect(selectedEntry(page).getByText('13:58:02.330Z, exec')).toBeVisible()
  // Outside a container: the container reads "host" and there is no lineage to see.
  await expect(selectedEntry(page).getByRole('link', { name: 'See its lineage' })).toHaveCount(0)

  await page.keyboard.press('ArrowUp')
  await expect(ledgerRow(page, '13:59:12.004Z')).toHaveAttribute('aria-selected', 'true')
  await page.keyboard.press('Home')
  await expect(ledgerRow(page, '14:02:11.483Z')).toBeFocused()
  await expect(ledgerRow(page, '14:02:11.483Z')).toHaveAttribute('aria-selected', 'true')
  await page.keyboard.press('ArrowUp')
  await expect(ledgerRow(page, '14:02:11.483Z')).toBeFocused()

  // The grid is one Tab stop: Tab leaves it for the detail.
  await page.keyboard.press('ArrowDown')
  await expect(ledgerRow(page, '14:02:11.482Z')).toBeFocused()
  await page.keyboard.press('Tab')
  await expect.poll(() => page.evaluate(() => document.activeElement?.closest('[role="grid"]') === null)).toBe(true)
})

test('Enter on "See its lineage" opens the tree, whose rows take the arrows', async ({ page }) => {
  await open(page, '/events')
  await ledgerRows(page).first().focus()
  await page.keyboard.press('ArrowDown')
  await expect(selectedEntry(page).getByText('14:02:11.482Z, kprobe on tcp_connect')).toBeVisible()
  await page.getByRole('link', { name: 'See its lineage' }).focus()
  await page.keyboard.press('Enter')
  await expect(page).toHaveURL(/\/tree\/9c41d07be2a1f3c5d8e0b7a6c4f2e1d\?process=/)
  await expect(treeRow(page, 52714)).toHaveAttribute('aria-selected', 'true')

  await treeRow(page, 52714).focus()
  await page.keyboard.press('ArrowUp')
  await expect(treeRow(page, 52712)).toHaveAttribute('aria-selected', 'true')
  await expect(treeRow(page, 52712)).toBeFocused()
  await page.keyboard.press('Home')
  await expect(treeRow(page, 1)).toHaveAttribute('aria-selected', 'true')
})

test.describe('on a live replay', () => {
  test.use({ replay: { speed: 20 } })

  test('the stream is held and resumed from the keyboard', async ({ page }) => {
    await page.goto('/events')
    const hold = page.getByRole('button', { name: 'Pause live updates' })
    await hold.focus()
    await page.keyboard.press('Enter')
    const resume = page.getByRole('button', { name: 'Resume live updates' })
    await expect(resume).toBeFocused()
    await expect(page.getByText(/^held, \d+ waiting$/)).toBeVisible()
    await page.keyboard.press('Space')
    await expect(hold).toBeFocused()
    await expect(page.getByText(/^live, \d+ a minute$/)).toBeVisible()
  })
})

test('the Operator menu sets the theme from the keyboard, and a reload keeps it', async ({ page }) => {
  await page.emulateMedia({ colorScheme: 'dark' })
  await open(page, '/')
  await expect(page.locator('html')).toHaveAttribute('data-theme', 'dark')
  const operator = page.getByRole('button', { name: 'Operator' })
  await operator.focus()
  await page.keyboard.press('Enter')
  const light = page.getByRole('menuitemradio', { name: 'Light' })
  // Opened from the keyboard, the menu focuses its first choice; the arrows walk the rest.
  await expect(page.getByRole('menuitemradio', { name: 'Follow the system' })).toBeFocused()
  await page.keyboard.press('ArrowDown')
  await expect(page.getByRole('menuitemradio', { name: 'Dark' })).toBeFocused()
  await page.keyboard.press('ArrowDown')
  await expect(light).toBeFocused()
  await page.keyboard.press('Enter')
  await expect(page.getByRole('menu')).toHaveCount(0)
  await expect(operator).toBeFocused()
  await expect(page.locator('html')).toHaveAttribute('data-theme', 'light')
  expect(await page.evaluate(() => localStorage.getItem('ometsuke.theme'))).toBe('light')

  await page.reload()
  await expect(page.locator('html')).toHaveAttribute('data-theme', 'light')
  // The menu shows the choice; Escape closes it and gives the focus back.
  await operator.focus()
  await page.keyboard.press('Enter')
  await expect(light).toHaveAttribute('aria-checked', 'true')
  await page.keyboard.press('Escape')
  await expect(page.getByRole('menu')).toHaveCount(0)
  await expect(operator).toBeFocused()
})
