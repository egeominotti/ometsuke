import { expect, test } from './binary.ts'
import { open, replayed } from './screens.ts'

test('/health on a recording says, in the server words, that there is nothing to measure', async ({ page }) => {
  await replayed(page, 11)
  await open(page, '/health')
  const main = page.getByRole('main')
  await expect(main.getByRole('heading', { level: 1 })).toHaveText('Health')
  await expect(main.getByText('Not configured', { exact: true })).toBeVisible()
  await expect(main.getByRole('heading', { level: 2 })).toHaveText('This instance replays a recording')
  await expect(
    main.getByText(
      'A recording has no kernel behind it, so there is nothing to list, load, switch or measure. Start Ometsuke with -tetragon instead of -replay.',
      { exact: true },
    ),
  ).toBeVisible()
  await expect(main.locator('[data-area="health"]')).toBeVisible()
})

test('an unavailable screen leads back to the ledger', async ({ page }) => {
  await replayed(page, 11)
  await open(page, '/health')
  await page.getByRole('main').getByRole('link', { name: 'Open the ledger' }).click()
  await expect(page).toHaveURL(/\/events/)
  await expect(page.getByRole('grid', { name: 'Event ledger' }).getByRole('row')).toHaveCount(12)
})


for (const path of ['/policies', '/policies/missing', '/policies/missing/enforce']) {
  test(path + ' explains that a recording has no live kernel', async ({ page }) => {
    await replayed(page, 11)
    await open(page, path)
    await expect(page.getByRole('heading', { name: 'This instance replays a recording' })).toBeVisible()
  })
}
