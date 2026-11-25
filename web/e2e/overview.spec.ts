/* The overview on the checkout story, and the first run on an empty ledger. */
import { expect, test } from './binary.ts'
import { open, replayed } from './screens.ts'

test('the overview counts the recording', async ({ page }) => {
  await replayed(page, 11)
  await open(page, '/')
  await expect(page.getByRole('heading', { level: 1 })).toHaveText('Overview')
  const watch = page.getByRole('region', { name: 'The watch' })
  await expect(watch.getByText(/^In the (last 15 minutes|15 minutes before 14:02 UTC) the kernel reported 11 events\.$/)).toBeVisible()

  // The strip: 30 columns of 30 seconds, each square one event, the attack's critical one on top.
  const strip = watch.locator('[aria-hidden="true"]').filter({ has: page.locator('[data-level]') })
  await expect(strip.locator(':scope > div')).toHaveCount(30)
  await expect(strip.locator('[data-level]')).toHaveCount(11)
  await expect(strip.locator('[data-level="high"]')).toHaveCount(1)
  await expect(strip.locator('[data-level="medium"]')).toHaveCount(0)
  await expect(watch.getByText('Each column is 30 seconds, each square one event.', { exact: true })).toBeVisible()
  await expect(watch.getByText(/^By severity: 10 low, 0 medium, 1 high or critical\./)).toBeAttached()

  // The six newest entries, all in checkout-api (the host entry is the eleventh, pre-flight P51).
  const latest = page.getByRole('table', { name: 'Latest entries' }).getByRole('row')
  await expect(latest).toHaveCount(6)
  for (const row of await latest.all()) await expect(row.getByRole('cell', { name: 'checkout-api', exact: true })).toBeVisible()
  await expect(latest.first().getByRole('cell').first()).toHaveText('14:02:11.483Z')
  await expect(latest.nth(1).getByRole('cell', { name: 'tmp-binary-connect' })).toBeVisible()

  // The areas without a backend say so in a sentence (reference section 5).
  await expect(page.getByRole('region', { name: 'On your desk' })).toContainText('Not available yetCases appear here when decision graphs run.')
  await expect(page.getByRole('region', { name: 'Policies', exact: true })).toContainText(
    'Not available yetPolicies appear here when Ometsuke is connected to Tetragon.',
  )

  // The top bar: the host from the events, four instruments without a source.
  const bar = page.getByRole('banner')
  await expect(bar.getByText('Host', { exact: true })).toBeVisible()
  await expect(bar).toContainText('Hostlab-vm-01')
  await expect(bar.getByRole('link').filter({ hasText: 'not available' })).toHaveCount(4)
  for (const name of ['Tetragon', 'Events lost', 'Enforcing', 'Judgment budget']) {
    await expect(bar.getByRole('link', { name: `${name} not available`, exact: true })).toBeVisible()
  }
})

test('the overview links into the ledger', async ({ page }) => {
  await replayed(page, 11)
  await open(page, '/')
  await page.getByRole('region', { name: 'Latest from policies' }).getByRole('link', { name: 'Open the ledger' }).click()
  await expect(page).toHaveURL(/\/events/)
  await expect(page.getByRole('heading', { level: 1 })).toHaveText('Events')
})

test.describe('an empty ledger', () => {
  test.use({ replay: { lines: [] } })

  test('an empty ledger opens the first run', async ({ page }) => {
    await page.goto('/')
    await expect(page).toHaveURL('/first-run')
    await expect(page.getByRole('heading', { level: 1 })).toHaveText('No kernel to watch yet')
    await page.getByRole('button', { name: 'Connect' }).click()
    await expect(page.getByRole('alert')).toHaveText(
      'Connecting to an agent is not available in this release. Start Ometsuke with a recording to replay.',
    )
  })

  test('a page opened by its address stays on an empty ledger', async ({ page }) => {
    await open(page, '/events')
    await expect(page).toHaveURL('/events')
    await expect(page.getByRole('heading', { level: 1 })).toHaveText('Events')
    await expect(page.getByRole('region', { name: 'Ledger' })).toContainText('No entries yet. They appear here as the kernel reports them.')
  })
})
