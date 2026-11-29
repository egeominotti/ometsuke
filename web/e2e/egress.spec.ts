import AxeBuilder from '@axe-core/playwright'
import { expect, test } from './binary.ts'
import { fitsSideways, open } from './screens.ts'

test('workload egress on a recording remains read-only with an operator link', async ({ page, console }) => {
  await open(page, console.link())
  await page.setViewportSize({ width: 390, height: 844 })
  await open(page, '/events')
  const read = page.waitForResponse((r) => new URL(r.url()).pathname === '/api/v1/egress')
  await page.getByRole('navigation', { name: 'Main' }).getByRole('link', { name: 'Firewall', exact: true }).click()
  const response = await read
  expect(response.status(), await response.text()).toBe(200)
  await expect(page).toHaveURL('/protection/egress')
  await expect(page).toHaveTitle('Firewall · Ometsuke')
  await expect(page.getByRole('heading', { name: 'Firewall' })).toBeInViewport()
  await expect(page.getByRole('link', { name: 'Firewall', exact: true })).toHaveAttribute('aria-current', 'page')
  await expect(page.getByText('Recorded data from replay.')).toBeVisible()
  await expect(page.getByText(/simulated data/i)).toHaveCount(0)
  await expect(page.getByText('Read-only evidence. Host control is unavailable.')).toBeVisible()
  await expect(page.getByRole('button', { name: 'Review trial' })).toHaveCount(0)
  for (const theme of ['dark', 'light'] as const) {
    await page.emulateMedia({ colorScheme: theme })
    const width = await fitsSideways(page)
    expect(width.scroll).toBeLessThanOrEqual(width.client)
    expect((await new AxeBuilder({ page }).analyze()).violations).toEqual([])
  }
})
