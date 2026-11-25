/* Events on the designed story (checkout-attack.jsonl): the rows, the detail of an entry, the
   address that holds the selection, and the filters the API applies. */
import { expect, test } from './binary.ts'
import { CHECKOUT_TIMES, definitions, ledgerRow, ledgerRows, ledgerTimes, open, replayed, selectedEntry } from './screens.ts'

test.beforeEach(async ({ page }) => {
  await replayed(page, 11)
})

test('the ledger shows the recording', async ({ page }) => {
  await open(page, '/events')
  await expect(ledgerRows(page)).toHaveCount(11)
  expect(await ledgerTimes(page)).toEqual(CHECKOUT_TIMES)

  await expect(ledgerRows(page).first().getByRole('gridcell', { name: 'exit', exact: true })).toBeVisible()
  await expect(ledgerRow(page, '14:02:11.482Z').getByRole('gridcell', { name: 'critical', exact: true })).toBeVisible()
  // The gap of the tar process is an image named by its words (reference section 4).
  const tar = ledgerRows(page).filter({ has: page.getByRole('gridcell', { name: '51944', exact: true }) })
  await expect(tar.getByRole('img', { name: 'Arguments were truncated' })).toBeVisible()
  await expect(page.getByText(/^11 of 11 entries in the (last 15 minutes|15 minutes before 14:02 UTC)\.$/)).toBeVisible()
})

test('selecting an entry shows its detail', async ({ page }) => {
  await open(page, '/events')
  await ledgerRow(page, '14:02:11.482Z').click()
  const aside = selectedEntry(page)
  await expect(aside.getByText('14:02:11.482Z, kprobe on tcp_connect')).toBeVisible()
  await expect(aside.getByRole('heading', { level: 2 })).toHaveText('A kprobe event on tcp_connect')
  await expect
    .poll(() => definitions(aside))
    .toEqual({
      PID: '52714',
      'Exec ID': '…NTI3MTQ=',
      Parent: '/bin/sh, pid 52707',
      User: 'uid 1000',
      'Working directory': '/app',
      // Killed by a signal: Tetragon's 0 is no exit code, so the row is left out.
      Container: 'checkout-api 9c41d07be2a1',
      Image: 'registry.example/checkout-api:2.4.1',
      Lineage: "Descends from the container's first process",
      Destination: 'tcp 172.17.0.4:41922 -> 203.0.113.7:4444',
      Policy: 'tmp-binary-connect',
      'What the kernel did': 'Killed the process',
    })
  await expect(aside.getByText('/tmp/.x/kworkerd --pool 203.0.113.7:4444', { exact: true })).toBeVisible()
  await expect(aside.getByRole('link', { name: 'tmp-binary-connect' })).toHaveAttribute('href', '/policies/tmp-binary-connect')
  await expect(ledgerRow(page, '14:02:11.482Z')).toHaveAttribute('aria-selected', 'true')

  // The address holds the selection, and a reload keeps it.
  await expect(page).toHaveURL(/[?&]entry=[0-9a-f]+/)
  const address = page.url()
  await page.reload()
  await expect(page).toHaveURL(address)
  await expect(ledgerRow(page, '14:02:11.482Z')).toHaveAttribute('aria-selected', 'true')
  await expect(selectedEntry(page).getByText('14:02:11.482Z, kprobe on tcp_connect')).toBeVisible()
})

test('the newest entry is chosen when the address names none', async ({ page }) => {
  await open(page, '/events')
  await expect(ledgerRows(page).first()).toHaveAttribute('aria-selected', 'true')
  await expect(selectedEntry(page).getByText('14:02:11.483Z, exit')).toBeVisible()
  await expect(selectedEntry(page).getByRole('heading', { level: 2 })).toHaveText('A process ended')
})

test('the filters are the API’s and live in the address', async ({ page }) => {
  await open(page, '/events')
  await page.getByRole('combobox', { name: 'Kind' }).selectOption('exec')
  await expect(page).toHaveURL(/[?&]kind=exec/)
  await expect(ledgerRows(page)).toHaveCount(9)
  await expect(page.getByRole('gridcell', { name: 'exit', exact: true })).toHaveCount(0)

  await page.getByRole('combobox', { name: 'Kind' }).selectOption('Every kind')
  await page.getByRole('combobox', { name: 'Severity' }).selectOption('Critical only')
  await expect(page).toHaveURL(/[?&]severity=critical/)
  await expect(ledgerRows(page)).toHaveCount(1)
  await expect(ledgerRows(page).first()).toContainText('14:02:11.482Z')

  await page.getByRole('combobox', { name: 'Severity' }).selectOption('Every severity')
  await page.getByRole('combobox', { name: 'Policy' }).selectOption('tmp-binary-connect')
  await expect(page).toHaveURL(/[?&]policy=tmp-binary-connect/)
  await expect(ledgerRows(page)).toHaveCount(1)

  // A filtered address opened afresh shows the same rows.
  await page.reload()
  await expect(ledgerRows(page)).toHaveCount(1)
  await expect(page.getByRole('combobox', { name: 'Policy' })).toHaveValue('tmp-binary-connect')
})

test('an entry the ledger does not hold says so', async ({ page, guard }) => {
  // The browser reports the API's 404 for the entry on its console; that is the case under test.
  guard.allow(/the server responded with a status of 404/)
  await page.goto('/events?entry=0000000000000000')
  await expect(ledgerRows(page)).toHaveCount(11)
  await expect(selectedEntry(page).getByRole('alert')).toBeVisible()
  await expect(selectedEntry(page).getByRole('button', { name: 'Try again' })).toBeVisible()
})
