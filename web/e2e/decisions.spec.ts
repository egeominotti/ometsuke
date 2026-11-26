import AxeBuilder from '@axe-core/playwright'
import { open } from './screens.ts'
import { expect, test } from './stubs/models.ts'

test('a case can be read, questioned, sealed and traced to the same audit record', async ({ page, console }) => {
  await open(page, console.link())
  const title = 'A process was recorded in the container'
  await expect.poll(async () => {
    const response = await page.request.get('/api/v1/decisions')
    return ((await response.json()) as { waiting: { title: string }[] }).waiting.map((row) => row.title)
  }, { timeout: 20_000 }).toContain(title)
  await open(page, '/decisions')
  await page.getByRole('article', { name: 'Case 0001' }).getByRole('link').click()
  await expect(page.getByRole('heading', { name: title })).toBeVisible()
  const evidence = page.getByRole('table', { name: 'Evidence' })
  await expect(evidence.getByRole('row').first()).toBeVisible()
  for (const theme of ['dark', 'light'] as const) {
    await page.emulateMedia({ colorScheme: theme })
    expect((await new AxeBuilder({ page }).analyze()).violations).toEqual([])
  }
  const question = 'What did the first entry record?'
  await page.getByLabel('Ask the language model about this case').fill(question)
  await page.getByRole('button', { name: 'Ask', exact: true }).click()
  await expect(page.getByText(question, { exact: true })).toBeVisible()
  const reason = page.getByLabel('Reason, kept in the audit log')
  await expect(reason).toHaveValue('Review the recorded process.')
  await reason.fill('I reviewed the recorded evidence.')
  await page.getByRole('button', { name: 'Reject', exact: true }).click()
  await expect.poll(async () => ((await (await page.request.get('/api/v1/decisions/0001')).json()) as { status: string }).status).toBe('sealed')
  await open(page, '/audit')
  await expect(page.getByText('I reviewed the recorded evidence.', { exact: true })).toBeVisible()
  await open(page, '/decisions/0001')
  await expect(page.getByRole('button', { name: 'Reject', exact: true })).toHaveCount(0)
})

test('the audit records keyboard approval of the unchanged draft', async ({ page, console }) => {
  await open(page, console.link())
  await open(page, '/decisions')
  const link = page.getByRole('article', { name: 'Case 0001' }).getByRole('link')
  await expect(link).toBeVisible({ timeout: 15_000 })
  await link.press('Enter')
  const reason = page.getByLabel('Reason, kept in the audit log')
  await expect(reason).toHaveValue('Review the recorded process.', { timeout: 10_000 })
  await page.getByRole('button', { name: 'Approve', exact: true }).press('Enter')
  await open(page, '/audit')
  await expect(page.getByText(/accepting Ometsuke's draft/)).toBeVisible()
})

test('graph replay shows the local sample and outcomes with keyboard access', async ({ page, console }) => {
  await open(page, console.link())
  await open(page, '/graphs')
  await expect.poll(async () => {
    const entries = await page.request.get('/api/v1/entries?limit=100')
    return ((await entries.json()) as { entries: unknown[] }).entries.length
  }).toBe(53)
  const replay = page.getByRole('button', { name: 'Replay 200 recorded events' })
  await replay.press('Enter')
  const results = page.getByRole('region', { name: 'Replay results' })
  await expect(results).toContainText('Sampled 53')
  await expect(results).toContainText('Judgment unavailable')
  await expect(page.getByRole('combobox', { name: 'Judge' })).toBeDisabled()
  for (const theme of ['dark', 'light'] as const) {
    await page.emulateMedia({ colorScheme: theme })
    expect((await new AxeBuilder({ page }).analyze()).violations).toEqual([])
  }
})
