/* The Audit log on the real binary. A recording connects to nothing and seals nothing, so its log is
   empty: the page says so, offers no export, and draws nothing of the fixtures. The record of a
   connect is checked from outside in `e2e/audit_test.go`, which drives a fake agent. */
import { expect, test } from './binary.ts'
import { open, replayed } from './screens.ts'

test('the audit log of a recording is empty and says so', async ({ page }) => {
  await replayed(page, 11)
  await open(page, '/audit')
  const main = page.getByRole('main')
  await expect(main.getByRole('heading', { level: 1 })).toHaveText('Audit log')
  await expect(main.getByText('Nothing has been sealed or changed yet.', { exact: true })).toBeVisible()
  await expect(main.getByRole('table')).toHaveCount(0)
  await expect(main.getByRole('link', { name: 'Export as JSON lines' })).toHaveCount(0)
  await expect(main.getByText('Not configured', { exact: true })).toHaveCount(0)
  await expect(page).toHaveTitle('Audit log · Ometsuke')
  const text = await page.locator('body').innerText()
  for (const words of ['shadow-write-guard', 'Night shift', 'Opened case 0142']) expect(text).not.toContain(words)
})

test('the export of an empty log is an empty attachment of JSON lines', async ({ request }) => {
  const list = await request.get('/api/v1/audit')
  expect(list.status()).toBe(200)
  expect(await list.json()).toEqual({ rows: [] })
  const exported = await request.get('/api/v1/audit/export')
  expect(exported.status()).toBe(200)
  expect(exported.headers()['content-type']).toBe('application/x-ndjson')
  expect(exported.headers()['content-disposition']).toBe('attachment; filename="ometsuke-audit.jsonl"')
  expect(await exported.text()).toBe('')
})
