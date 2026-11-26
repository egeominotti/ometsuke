/* The areas whose backend is not built yet draw the not-configured screen (contract section 2) in
   the words the client gives them, on the real binary, and show nothing of the fixtures the identity
   check draws them with. */
import { expect, test } from './binary.ts'
import { open, replayed } from './screens.ts'

/** Words only the fixtures hold (pre-flight P55). */
const FIXTURE_WORDS = ['Case 0142', '1.8.0 connected', 'shadow-write-guard', 'exec-in-container']

const NOT_BUILT = { heading: 'Not built yet', text: 'This section arrives with a later task of the plan.' }

// Every pending route, sub-routes included, with names no fixture holds: a case page echoes the
// case number of its address in its title.
const PENDING: { path: string; title: string; area: string }[] = [
  { path: '/decisions', title: 'Decisions', area: 'decisions' },
  { path: '/decisions/9999', title: 'Case 9999', area: 'decisions' },
  { path: '/graphs', title: 'Decision graphs', area: 'graphs' },
  { path: '/settings', title: 'Settings', area: 'settings' },
]

for (const { path, title, area } of PENDING) {
  test(`${path} is not built yet`, async ({ page }) => {
    await replayed(page, 11)
    await open(page, path)
    const main = page.getByRole('main')
    await expect(main.getByRole('heading', { level: 1 })).toHaveText(title)
    await expect(main.getByText('Not configured', { exact: true })).toBeVisible()
    await expect(main.getByRole('heading', { level: 2 })).toHaveText(NOT_BUILT.heading)
    await expect(main.getByText(NOT_BUILT.text, { exact: true })).toBeVisible()
    await expect(main.locator(`[data-area="${area}"]`)).toBeVisible()
    await expect(main.getByRole('link', { name: 'Open the ledger' })).toHaveAttribute('href', '/events')
    await expect(page).toHaveTitle(`${title} · Ometsuke`)
    const text = await page.locator('body').innerText()
    for (const words of FIXTURE_WORDS) expect(text, `${path} shows "${words}"`).not.toContain(words)
  })
}

test('the fixtures’ own addresses show nothing of them but the address', async ({ page }) => {
  await replayed(page, 11)
  for (const path of ['/decisions/0142', '/policies/shadow-write-guard', '/policies/shadow-write-guard/enforce']) {
    await open(page, path)
    await expect(page.getByRole('main').getByText('Not configured', { exact: true })).toBeVisible()
    // The title repeats the address; nothing else may hold a fixture's words.
    const text = await page.evaluate(() => {
      const body = document.body.cloneNode(true) as HTMLElement
      body.querySelector('h1')?.remove()
      return body.innerText
    })
    for (const words of FIXTURE_WORDS) expect(text, `${path} shows "${words}"`).not.toContain(words)
  }
})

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
  const text = await page.locator('body').innerText()
  for (const words of FIXTURE_WORDS) expect(text, `/health shows "${words}"`).not.toContain(words)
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
