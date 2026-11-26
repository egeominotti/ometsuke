/* The process tree of checkout-api, reached the way an operator reaches it: from an entry. */
import { expect, test } from './binary.ts'
import {
  CHECKOUT_CONTAINER,
  definitions,
  KWORKERD_EXEC,
  ledgerRow,
  ledgerRows,
  open,
  replayed,
  selectedProcess,
  treeRow,
  treeRows,
} from './screens.ts'

test.beforeEach(async ({ page }) => {
  await replayed(page, 11)
})

test('an entry opens its lineage', async ({ page }) => {
  await open(page, '/events')
  await ledgerRow(page, '14:02:11.482Z').click()
  await page.getByRole('link', { name: 'See its lineage' }).click()
  await expect(page).toHaveURL(`/tree/${CHECKOUT_CONTAINER}?process=${encodeURIComponent(KWORKERD_EXEC)}`)
  await expect(page.getByRole('heading', { level: 1 })).toHaveText('Process tree')
  await expect(page.getByRole('combobox', { name: 'Container' })).toHaveValue(CHECKOUT_CONTAINER)

  await expect(treeRows(page)).toHaveCount(8)
  await expect(treeRow(page, 52714)).toHaveAttribute('aria-selected', 'true')
  // The highlighted path runs from the container's first process to the selected one.
  const lit = page.locator('[role="treegrid"] [data-on-path="true"]')
  await expect(lit).toHaveCount(4)
  expect(await lit.getByRole('gridcell', { name: /^pid \d+$/ }).allInnerTexts()).toEqual([
    'pid 1',
    'pid 52699',
    'pid 52707',
    'pid 52714',
  ])
  await expect(treeRow(page, 1).getByText('not observed', { exact: true })).toBeVisible()
  await expect(treeRow(page, 52714).getByText('critical', { exact: true })).toBeVisible()

  const aside = selectedProcess(page)
  await expect(aside.getByText('pid 52714, lived 3 ms', { exact: true })).toBeVisible()
  await expect
    .poll(() => definitions(aside))
    .toEqual({
      Started: '14:02:11.480Z',
      Ended: '14:02:11.483Z, SIGKILL',
      'Started by': '/bin/sh, pid 52707',
      'Working directory': '/app',
      Depth: "3 steps below the container's first process",
    })
  await expect(aside.getByText('killed by tmp-binary-connect', { exact: true })).toBeVisible()
  await expect(aside.getByText('tcp_connect tcp 172.17.0.4:41922 -> 203.0.113.7:4444', { exact: true })).toBeVisible()

  // Back to Events, filtered to the container.
  await aside.getByRole('link', { name: 'Its entries in the ledger' }).click()
  await expect(page).toHaveURL(new RegExp(`/events\\?container=${CHECKOUT_CONTAINER}`))
  await expect(ledgerRows(page)).toHaveCount(10)
  await expect(page.getByRole('gridcell', { name: '51377', exact: true })).toHaveCount(0)
  // The filter is visible, and the footer names it; clearing it shows every entry again.
  const filter = page.getByRole('group', { name: 'Container' })
  await expect(filter).toHaveText('Containercheckout-api 9c41d07be2a1Clear')
  await expect(page.getByText(/^10 entries of container checkout-api(, of \d+ entries .*| shown; \d+ in the window)\.$/)).toBeVisible()
  await filter.getByRole('button', { name: 'Clear' }).click()
  await expect(page).not.toHaveURL(/container=/)
  await expect(filter).toHaveCount(0)
  await expect(ledgerRows(page)).toHaveCount(11)
})

test('the tree opens the first container', async ({ page }) => {
  await open(page, '/tree')
  await expect(page).toHaveURL(`/tree/${CHECKOUT_CONTAINER}`)
  await expect(page.getByText(/^Processes recorded in checkout-api since 14:00, grouped by parent process\.$/)).toBeVisible()
  await expect(treeRows(page)).toHaveCount(8)
  await expect(page.getByText('Select a process to see what it did.')).toBeVisible()
})

test('a container is found by its short ID', async ({ page }) => {
  // The 12 characters `docker ps` prints; the API matches them by prefix.
  await open(page, '/tree/9c41d07be2a1')
  await expect(treeRows(page)).toHaveCount(8)
  await expect(treeRow(page, 52714).getByText('critical', { exact: true })).toBeVisible()
  await expect(treeRow(page, 1).getByText('not observed', { exact: true })).toBeVisible()
})

test('a container named by its short ID is named, and listed once', async ({ page }) => {
  await open(page, '/tree/9c41d07be2a1')
  await expect(page.getByRole('combobox', { name: 'Container' }).getByRole('option')).toHaveText(['checkout-api, 9c41d07be2a1'])
  await expect(page.getByText(/^Processes recorded in checkout-api since 14:00, grouped by parent process\.$/)).toBeVisible()
  await expect(page.getByRole('combobox', { name: 'Container' })).toHaveValue(CHECKOUT_CONTAINER)
})

test('selecting a row puts the process in the address', async ({ page }) => {
  await open(page, `/tree/${CHECKOUT_CONTAINER}`)
  await treeRow(page, 52710).click()
  await expect(page).toHaveURL(/[?&]process=/)
  await expect(selectedProcess(page).getByText(/^pid 52710, /)).toBeVisible()
  await page.reload()
  await expect(treeRow(page, 52710)).toHaveAttribute('aria-selected', 'true')
  await expect(selectedProcess(page).getByText('/usr/bin/curl -fsSL -o /tmp/.x/kworkerd http://203.0.113.7/k', { exact: true })).toBeVisible()
})
