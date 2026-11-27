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
  await expect(record.getByRole('link', { name: 'Explain this alert' })).toHaveAttribute(
    'href',
    '/assist?section=alerts&alert_id=' + encodeURIComponent(selected!),
  )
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
  const address = page.getByLabel('Webhook URL')
  await expect(address).toHaveValue('')
  await address.fill('http://127.0.0.1:1/synthetic-receiver')
  await page.getByRole('button', { name: 'Save webhook settings' }).click()
  await expect(page.getByText('127.0.0.1', { exact: true })).toBeVisible()
  await page.reload()
  await expect(address).toHaveValue('')
  await page.getByRole('checkbox', { name: 'Remove saved webhook' }).check()
  await page.getByRole('button', { name: 'Save webhook settings' }).click()
  await expect(page.getByText('None configured')).toBeVisible()
})

for (const host of ['127.0.0.1', '127.0.0.2']) {
  test('binds an open form to the saved URL before its rotation to ' + host, async ({ page, console, guard }) => {
    guard.allow(/status of 409 .*\/api\/v1\/alerts\/channels\/webhook\)$/)
    await open(page, console.link())
    await page.getByRole('link', { name: 'Alert', exact: true }).click()
    const save = page.getByRole('button', { name: 'Save webhook settings' })
    await page.getByLabel('Webhook URL').fill('http://127.0.0.1:1/first')
    await save.click()
    await expect(page.getByText('127.0.0.1', { exact: true })).toBeVisible()
    await page.getByRole('checkbox', { name: 'Remove saved webhook' }).check()

    const other = await page.context().newPage()
    await open(other, console.base + '/alerts')
    await other.getByLabel('Webhook URL').fill('http://' + host + ':1/rotated')
    await other.getByRole('button', { name: 'Save webhook settings' }).click()
    await expect(other.getByText('Webhook settings saved.')).toBeVisible()
    await other.close()

    // The editor remains open across a poll that reads the new private URL revision.
    await page.bringToFront()
    await page.waitForResponse((r) => r.url().endsWith('/api/v1/alerts') && r.ok())
    const attempted = page.waitForResponse((r) => r.url().endsWith('/api/v1/alerts/channels/webhook'))
    await save.click()
    expect((await attempted).status()).toBe(409)
    await expect(page.getByRole('alert')).toContainText('Delivery settings changed')
    await expect(save).toBeDisabled()
    await page.getByRole('button', { name: 'Review current settings' }).click()
    await expect(page.getByText(host, { exact: true })).toBeVisible()
    await expect(page.getByRole('checkbox', { name: 'Remove saved webhook' })).not.toBeChecked()
    await expect(page.getByLabel('Webhook URL')).toHaveValue('')
  })
}

test('opens every notification form from a read-only alert link', async ({ page, console }) => {
  await open(page, console.base + '/alerts')
  await expect(page.getByText(/Open the operator link/)).toBeVisible()
  await expect(page.getByLabel('Webhook URL')).toBeVisible()
  await expect(page.getByRole('button', { name: 'Save webhook settings' })).toBeDisabled()
  await page.getByRole('button', { name: /Email · Off/ }).click()
  await expect(page.getByLabel('SMTP host')).toBeVisible()
  await expect(page.getByLabel('SMTP security')).toBeDisabled()
  await expect(page.getByRole('button', { name: 'Save email settings' })).toBeDisabled()
  await page.getByRole('button', { name: /Telegram · Off/ }).click()
  await expect(page.getByLabel('Bot token')).toBeVisible()
  await expect(page.getByRole('button', { name: 'Save Telegram settings' })).toBeDisabled()
})

test('stores email and Telegram destinations and enables email independently', async ({ page, console }) => {
  await open(page, console.link())
  await page.getByRole('link', { name: 'Alert', exact: true }).click()
  await page.getByRole('button', { name: /Email · Off/ }).click()
  await page.getByLabel('SMTP host').fill('127.0.0.1')
  await page.getByLabel('SMTP port').fill('2525')
  await page.getByLabel('SMTP security').selectOption('loopback')
  await page.getByLabel('From address').fill('sender@example.test')
  await page.getByLabel('To address').fill('local@example.test')
  await page.getByRole('button', { name: 'Save email settings' }).click()
  await expect(page.getByText('Email settings saved.')).toBeVisible()
  await expect(page.getByLabel('Enable email delivery')).not.toBeChecked()
  await page.getByLabel('Enable email delivery').check()
  await page.getByRole('button', { name: 'Save email settings' }).click()
  await expect(page.getByRole('button', { name: 'Email · On' })).toBeVisible()
  await page.getByRole('button', { name: /Telegram · Off/ }).click()
  await page.getByLabel('Bot token').fill('123456789:abcdefghijklmnopqrstuvwxyzABCDEFGHI')
  await page.getByLabel('Chat ID').fill('-10012345')
  await page.getByRole('button', { name: 'Save Telegram settings' }).click()
  await expect(page.getByText('Telegram settings saved.')).toBeVisible()
  await expect(page.getByLabel('Bot token')).toHaveValue('')
  await expect(page.getByLabel('Chat ID')).toHaveValue('')
  await expect(page.getByRole('button', { name: 'Telegram · Off' })).toBeVisible()
  await page.reload()
  await expect(page.getByRole('button', { name: 'Email · On' })).toBeVisible()
  await expect(page.getByRole('button', { name: 'Telegram · Off' })).toBeVisible()
})
