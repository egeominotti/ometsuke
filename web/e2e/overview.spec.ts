/* The overview on the checkout story, and the first run on an empty ledger. */
import { expect, test } from './binary.ts'
import { open, replayed } from './screens.ts'

test('the overview counts the recording', async ({ page }) => {
  await replayed(page, 11)
  await open(page, '/')
  await expect(page.getByRole('heading', { level: 1 })).toHaveText('Overview')
  const watch = page.getByRole('region', { name: 'The watch' })
  await expect(watch.locator('p').filter({ hasText: /^In the (last 15 minutes|15 minutes before 14:02 UTC) the kernel reported 11 events\. / })).toBeVisible()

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

  // Cases are evaluated on replay. Policies require a live agent.
  await expect(page.getByRole('region', { name: 'Cases awaiting review' }).getByRole('link', { name: 'Read the case' }).first()).toBeVisible()
  await expect(page.getByRole('region', { name: 'Policies', exact: true })).toContainText('This instance replays a recording.')
  const bar = page.getByRole('banner')
  await expect(bar.getByText('Host', { exact: true })).toBeVisible()
  await expect(bar).toContainText('Hostlab-vm-01')
  await expect(bar.getByRole('link', { name: 'Tetragon replaying a recording', exact: true })).toBeVisible()
  await expect(bar.getByRole('link').filter({ hasText: 'not available' })).toHaveCount(2)
  await expect(bar.getByRole('link', { name: 'Judgment budget not configured', exact: true })).toBeVisible()
  for (const name of ['Events lost', 'Enforcing']) {
    await expect(bar.getByRole('link', { name: `${name} not available`, exact: true })).toBeVisible()
  }
})

test('the watch window follows the address and groups the same recording into wider buckets', async ({ page }) => {
  await replayed(page, 11)
  await open(page, '/')
  await page.getByRole('button', { name: 'Last 15 minutes' }).click()
  await page.getByRole('menuitemradio', { name: 'Last 30 minutes' }).click()
  await expect(page).toHaveURL(/window_seconds=1800/)
  const watch = page.getByRole('region', { name: 'The watch' })
  await expect(watch.getByText(/In the (last 30 minutes|30 minutes before 14:03 UTC) the kernel reported 11 events/)).toBeVisible()
  await expect(watch.getByText('Each column is 1 minute, each square one event.')).toBeVisible()
  await page.reload()
  await expect(page.getByRole('button', { name: 'Last 30 minutes' })).toBeVisible()
  await expect(watch.getByText('Each column is 1 minute, each square one event.')).toBeVisible()
  await page.goBack()
  await expect(page.getByRole('button', { name: 'Last 15 minutes' })).toBeVisible()
  await expect(watch.getByText('Each column is 30 seconds, each square one event.')).toBeVisible()
})

test('the overview links into the ledger', async ({ page }) => {
  await replayed(page, 11)
  await open(page, '/')
  await page.getByRole('region', { name: 'Latest from policies' }).getByRole('link', { name: 'Open the ledger' }).click()
  await expect(page).toHaveURL(/\/events/)
  await expect(page.getByRole('heading', { level: 1 })).toHaveText('Events')
  await expect(page.getByLabel('Tetragon collection filter (read-only)')).toHaveAttribute('placeholder', 'This instance replays a recording')
})

test.describe('an empty ledger', () => {
  test.use({ replay: { lines: [] } })

  test('an empty ledger opens the first run, which without the link can change nothing', async ({ page }) => {
    const sent: string[] = []
    page.on('request', (request) => {
      if (request.method() === 'POST') sent.push(request.url())
    })
    await page.goto('/')
    await expect(page).toHaveURL('/first-run')
    await expect(page.getByRole('heading', { level: 1 })).toHaveText('Connect to Tetragon')
    await page.getByRole('button', { name: 'Connect' }).click()
    await expect(page.getByRole('alert')).toHaveText('Open the operator link for this run. Ometsuke prints it to standard error by default. In file mode, read operator.url in the data directory.')
    expect(sent).toEqual([])
  })

  test('with the link, a replay says it cannot connect', async ({ page, console, guard }) => {
    guard.allow(/the server responded with a status of 409/)
    await page.goto(console.link())
    await expect(page).toHaveURL('/first-run')
    await page.getByRole('button', { name: 'Connect' }).click()
    await expect(page.getByRole('alert')).toHaveText('This instance replays a recording.')
  })

  test('a page opened by its address stays on an empty ledger', async ({ page }) => {
    await open(page, '/events')
    await expect(page).toHaveURL('/events')
    await expect(page.getByRole('heading', { level: 1 })).toHaveText('Events')
    await expect(page.getByRole('region', { name: 'Ledger' })).toContainText('No entries yet. They appear here as the kernel reports them.')
  })
})

test('one minute, five minutes and real time select their own event windows', async ({ page }) => {
  await replayed(page, 11)
  await open(page, '/')
  const watch = page.getByRole('region', { name: 'The watch' })
  let previous = 'Last 15 minutes'
  for (const [choice, column] of [['Last 1 minute', '2 seconds'], ['Last 5 minutes', '10 seconds'], ['Real time', '2 seconds']] as const) {
    await page.getByRole('button', { name: previous }).click()
    await page.getByRole('menuitemradio', { name: choice, exact: true }).click()
    await expect(watch).toContainText('Each column is ' + column)
    previous = choice
  }
  await expect(watch).toContainText('In the last 1 minute the kernel reported no events')
  await page.reload()
  await expect(page.getByRole('button', { name: 'Real time' })).toBeVisible()
})
