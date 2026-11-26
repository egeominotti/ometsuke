import AxeBuilder from '@axe-core/playwright'
import { expect, test } from './binary.ts'
import { fitsSideways, open, selectedEntry } from './screens.ts'

test('reviews a recorded alert on a phone and follows its evidence in the ledger', async ({ page, console }) => {
  await page.setViewportSize({ width: 390, height: 844 })
  await open(page, console.link())
  await page.getByRole('link', { name: 'Alert', exact: true }).click()
  const record = page.getByRole('article').first()
  await expect(record).toBeVisible()
  await record.getByRole('button', { name: 'Review evidence' }).click()
  const selected = new URL(page.url()).searchParams.get('alert_id')
  expect(selected).toBeTruthy()
  await expect(record.getByRole('link', { name: 'Explain this alert' })).toHaveAttribute('href', '/assist?section=alerts&alert_id=' + encodeURIComponent(selected!))
  for (const theme of ['light', 'dark'] as const) {
    await page.emulateMedia({ colorScheme: theme })
    const size = await fitsSideways(page)
    expect(size.scroll).toBeLessThanOrEqual(size.client)
    expect((await new AxeBuilder({ page }).analyze()).violations).toEqual([])
  }
  const evidence = record.locator('a[href^="/events?entry="]').first()
  const href = await evidence.getAttribute('href')
  await evidence.click()
  await expect(page).toHaveURL(href!)
  await expect(selectedEntry(page)).toBeVisible()
})

test('saves a webhook and forgets its URL on an explicit operator request', async ({ page, console }) => {
  await open(page, console.link())
  await page.getByRole('link', { name: 'Alert', exact: true }).click()
  await page.getByRole('button', { name: 'Edit delivery' }).click()
  const address = page.getByLabel('Webhook URL')
  await expect(address).toHaveValue('')
  await address.fill('http://127.0.0.1:1/synthetic-receiver')
  await page.getByRole('button', { name: 'Save delivery settings' }).click()
  await expect(page.getByText('127.0.0.1', { exact: true })).toBeVisible()
  await page.reload()
  await page.getByRole('button', { name: 'Edit delivery' }).click()
  await expect(address).toHaveValue('')
  await page.getByRole('checkbox', { name: 'Remove saved webhook' }).check()
  await page.getByRole('button', { name: 'Save delivery settings' }).click()
  await expect(page.getByText('None configured')).toBeVisible()
})

for (const host of ['127.0.0.1', '127.0.0.2']) {
  test('binds an open form to the saved URL before its rotation to ' + host, async ({ page, console, guard }) => {
    guard.allow(/status of 409 .*\/api\/v1\/alerts\/settings\)$/)
    await open(page, console.link())
    await page.getByRole('link', { name: 'Alert', exact: true }).click()
    const edit = page.getByRole('button', { name: 'Edit delivery' })
    const save = page.getByRole('button', { name: 'Save delivery settings' })
    await edit.click()
    await page.getByLabel('Webhook URL').fill('http://127.0.0.1:1/first')
    await save.click()
    await expect(page.getByText('127.0.0.1', { exact: true })).toBeVisible()
    await edit.click()
    await page.getByRole('checkbox', { name: 'Remove saved webhook' }).check()

    const other = await page.context().newPage()
    await open(other, console.base + '/alerts')
    await other.getByRole('button', { name: 'Edit delivery' }).click()
    await other.getByLabel('Webhook URL').fill('http://' + host + ':1/rotated')
    await other.getByRole('button', { name: 'Save delivery settings' }).click()
    await expect(other.getByText('Delivery settings saved.')).toBeVisible()
    await other.close()

    // The editor remains open across a poll that reads the new private URL revision.
    await page.bringToFront()
    await page.waitForResponse((r) => r.url().endsWith('/api/v1/alerts') && r.ok())
    const attempted = page.waitForResponse((r) => r.url().endsWith('/api/v1/alerts/settings'))
    await save.click()
    expect((await attempted).status()).toBe(409)
    await expect(page.getByRole('alert')).toContainText('Delivery settings changed')
    await expect(save).toBeDisabled()
    await page.getByRole('button', { name: 'Review current settings' }).click()
    await expect(page.getByText(host, { exact: true })).toBeVisible()
    await edit.click()
    await expect(page.getByRole('checkbox', { name: 'Remove saved webhook' })).not.toBeChecked()
    await expect(page.getByLabel('Webhook URL')).toHaveValue('')
  })
}
