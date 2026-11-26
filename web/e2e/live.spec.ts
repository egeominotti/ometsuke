/* The live stream on a slow replay. At speed 20 the checkout story takes about 12.5 s: its first
   entry comes at once, then three more 3.5 to 4.5 s apart, then the attack's seven within 0.7 ms
   of recorded time. Rows come from the stream, not from a reload. */
import { expect, test } from './binary.ts'
import { CHECKOUT_CONTAINER, CHECKOUT_TIMES, ledgerRows, ledgerTimes, liveMarker, open, replayed, settled, treeRow, treeRows } from './screens.ts'

const LIVE = { timeout: 30_000 }

test.describe('on a replay at speed 20', () => {
  test.use({ replay: { speed: 20 } })

  test('entries arrive live, on top', async ({ page }) => {
    // The stream is held back for a moment, so its marker is seen connecting before it is live.
    let release: () => void = () => undefined
    const opened = new Promise<void>((resolve) => (release = resolve))
    await page.route('**/api/v1/stream', async (route) => {
      await opened
      await route.continue()
    })
    await page.goto('/events')
    await expect(liveMarker(page)).toHaveText('connecting')
    release()
    await expect(liveMarker(page)).toHaveText(/^live, \d+ a minute$/)

    // Every arrival goes on top: the newest row is always the first, and nothing is reordered.
    await expect(ledgerRows(page).nth(1)).toBeVisible(LIVE)
    expect((await ledgerTimes(page)).slice(0, 2)).toEqual(CHECKOUT_TIMES.slice(-2))
    await expect(ledgerRows(page)).toHaveCount(11, LIVE)
    expect(await ledgerTimes(page)).toEqual(CHECKOUT_TIMES)
    await expect(liveMarker(page)).toHaveText(/^live, \d+ a minute$/)
    // The stream counted what it carried; a reload shows the same rows.
    await expect(liveMarker(page)).not.toHaveText('live, 0 a minute')
    await page.reload()
    await settled(page)
    expect(await ledgerTimes(page)).toEqual(CHECKOUT_TIMES)
  })

  test('hold and resume', async ({ page }) => {
    await page.goto('/events')
    await page.getByRole('button', { name: 'Pause live updates' }).click()
    await expect(page.getByRole('button', { name: 'Resume live updates' })).toBeVisible()
    await replayed(page, 11)

    // Held, the rows stay as they were and the marker counts the rest.
    await expect(liveMarker(page)).toHaveText(/^held, [1-9]\d* waiting$/, LIVE)
    await expect
      .poll(async () => {
        const waiting = Number(/(\d+) waiting/.exec((await liveMarker(page).textContent()) ?? '')?.[1])
        return (await ledgerRows(page).count()) + waiting
      }, LIVE)
      .toBe(11)
    expect(await ledgerRows(page).count()).toBeLessThan(11)

    await page.getByRole('button', { name: 'Resume live updates' }).click()
    await expect(ledgerRows(page)).toHaveCount(11)
    expect(await ledgerTimes(page)).toEqual(CHECKOUT_TIMES)
    await expect(liveMarker(page)).toHaveText(/^live, \d+ a minute$/)
    await expect(page.getByRole('button', { name: 'Pause live updates' })).toBeVisible()
  })

  test('a filtered ledger takes live entries that match', async ({ page }) => {
    await page.goto('/events?severity=critical')
    await expect(page.getByRole('combobox', { name: 'Severity' })).toHaveValue('Critical only')
    await expect(ledgerRows(page)).toHaveCount(1, LIVE)
    await expect(ledgerRows(page).first()).toContainText('14:02:11.482Z')
    await replayed(page, 11)
    await expect(ledgerRows(page)).toHaveCount(1)
  })

  test('the open tree takes the processes that start while it is open', async ({ page }) => {
    // The story's first entry is in checkout-api; the attack's processes come about 12 s later.
    await expect.poll(async () => ((await (await page.request.get('/api/v1/containers')).json()) as { containers: unknown[] }).containers.length, LIVE).toBe(1)
    await open(page, `/tree/${CHECKOUT_CONTAINER}`)
    expect(await treeRows(page).count()).toBeLessThan(8)
    await expect(treeRow(page, 52714)).toHaveCount(0)
    await expect(treeRows(page)).toHaveCount(8, LIVE)
    await expect(treeRow(page, 52714).getByText('critical', { exact: true })).toBeVisible(LIVE)
  })

  test('the overview’s latest entries are live', async ({ page }) => {
    await page.goto('/events')
    await page.getByRole('link', { name: 'Overview' }).click()
    const latest = page.getByRole('table', { name: 'Latest entries' }).getByRole('row')
    await expect(latest).toHaveCount(6, LIVE)
    await expect(latest.first()).toContainText('14:02:11.483Z', LIVE)
    // The counts above are read again every 30 seconds (useDensity), not per entry; not checked here.
  })
})

test('the ledger survives a restart of the server', async ({ page, console, guard }) => {
  // While the server is down, the browser reports the refused stream and reads on its console;
  // nothing else may fail.
  guard.allow(/net::ERR_CONNECTION_REFUSED/)
  await replayed(page, 11)
  await open(page, '/events')
  await expect(liveMarker(page)).toHaveText(/^live, \d+ a minute$/)

  await console.stop()
  await expect(liveMarker(page)).toHaveText('reconnecting', LIVE)
  await expect(ledgerRows(page)).toHaveCount(11)

  // The same data directory and recording: the ledger keeps one copy of each entry.
  await console.start()
  await expect(liveMarker(page)).toHaveText(/^live, \d+ a minute$/, LIVE)
  await expect(ledgerRows(page)).toHaveCount(11)
  expect(await ledgerTimes(page)).toEqual(CHECKOUT_TIMES)
})
