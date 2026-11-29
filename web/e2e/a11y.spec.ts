/* axe on every screen of the real binary, in both themes, at the canvas width and at 1024×768:
   no violation of any impact (the bar is serious and critical; minor and moderate ones were fixed
   too, and stay fixed). Each test notes what axe found. */
import AxeBuilder from '@axe-core/playwright'
import type { Page, TestInfo } from '@playwright/test'
import { expect, test } from './binary.ts'
import { LAB } from './paths.ts'
import { CHECKOUT_CONTAINER, KWORKERD_EXEC, open, replayed } from './screens.ts'

const SIZES = [
  { width: 1440, height: 1000 },
  { width: 1024, height: 768 },
]

/** Runs axe on `path` in both themes and both sizes; returns every violation. */
async function audit(page: Page, info: TestInfo, path: string, prepare?: (page: Page) => Promise<void>): Promise<string[]> {
  const blocking: string[] = []
  for (const theme of ['dark', 'light'] as const) {
    for (const size of SIZES) {
      await page.setViewportSize(size)
      await page.emulateMedia({ colorScheme: theme })
      await open(page, path)
      await expect(page.locator('html')).toHaveAttribute('data-theme', theme)
      if (prepare !== undefined) await prepare(page)
      const { violations } = await new AxeBuilder({ page }).analyze()
      const where = `${theme} ${String(size.width)}`
      info.annotations.push({
        type: 'axe',
        description: `${path} ${where}: ${violations.map((v) => `${v.impact ?? ''} ${v.id}`).join(', ') || 'none'}`,
      })
      for (const v of violations) {
        blocking.push(`${where} ${v.impact ?? ''} ${v.id}: ${v.help} at ${v.nodes.map((n) => n.target.join(' ')).join(', ')}`)
      }
    }
  }
  return blocking
}

const TREE = `/tree/${CHECKOUT_CONTAINER}?process=${encodeURIComponent(KWORKERD_EXEC)}`
const ROUTES = ['/', '/events', '/alerts', `/tree/${CHECKOUT_CONTAINER}`, TREE, '/decisions', '/decisions/9999', '/graphs', '/graphs/catalog', '/graphs/compare', '/graphs/editor', '/policies', '/policies/hardening', '/policies/load?catalog=1', '/threats/timeline', '/kernel-live', '/memory', '/forensics', '/protection/egress/live']
  .concat(['/policies/no-such-policy', '/policies/no-such-policy/enforce', '/actions/execute?kind=kill-process&pid=52714', '/health', '/nodes', '/audit', '/settings', '/settings/providers', '/no-such-page'])

test.describe('on the checkout story', () => {
  for (const path of ROUTES) {
    test(`${path} is accessible`, async ({ page, guard }, info) => {
      if (path === '/decisions/9999') guard.allow(/status of 404 .*\/api\/v1\/decisions\/9999\)$/)
      await replayed(page, 11)
      expect(await audit(page, info, path)).toEqual([])
    })
  }

  test('the open Operator menu is accessible', async ({ page }, info) => {
    await replayed(page, 11)
    const openMenu = async (p: Page) => {
      await p.getByRole('button', { name: 'Operator' }).click()
      await expect(p.getByRole('menu')).toBeVisible()
    }
    expect(await audit(page, info, '/', openMenu)).toEqual([])
  })

  test('a held stream and a filtered ledger are accessible', async ({ page }, info) => {
    await replayed(page, 11)
    const hold = async (p: Page) => {
      await p.getByRole('button', { name: 'Pause live updates' }).click()
      await expect(p.getByRole('button', { name: 'Resume live updates' })).toBeVisible()
    }
    expect(await audit(page, info, '/events?severity=medium', hold)).toEqual([])
  })
})

test.describe('on the real recording', () => {
  test.use({ replay: { file: LAB } })

  for (const path of ['/', '/events', '/events?kind=kprobe', '/tree/79468db89ca1']) {
    test(`${path} is accessible`, async ({ page }, info) => {
      await replayed(page, 53)
      expect(await audit(page, info, path)).toEqual([])
    })
  }
})

test.describe('on an empty ledger', () => {
  test.use({ replay: { lines: [] } })

  for (const path of ['/first-run', '/events', '/tree']) {
    test(`${path} is accessible`, async ({ page }, info) => {
      expect(await audit(page, info, path)).toEqual([])
    })
  }
})
