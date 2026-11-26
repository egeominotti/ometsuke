import AxeBuilder from '@axe-core/playwright'
import type { components } from '../src/api/generated/schema'
import { ask, openHelp } from './help.ts'
import { fitsSideways, open, replayed } from './screens.ts'
import { expect, test } from './stubs/models.ts'

const refused = 'What does the synthetic refusal record?'
type Report = components['schemas']['ModelUsageReport']

test.use({ liveAgent: true, refusedQuestion: refused })

test('the usage ledger records reported tokens, failed calls and judgments and survives restart', async ({ page, console, guard }) => {
  await open(page, console.link())
  await replayed(page, 53)
  await open(page, '/events')
  const help = await openHelp(page)
  await ask(page, help, 'Which evidence supports this event?')
  guard.allow(/(?:status of 50[23]|POST .* answered 50[23]).*assist|\/api\/v1\/assist answered 50[23]/)
  await help.getByLabel('Ask a question').fill(refused)
  const rejected = page.waitForResponse((r) => new URL(r.url()).pathname === '/api/v1/assist' && r.request().method() === 'POST')
  await help.getByRole('button', { name: 'Ask AI' }).click()
  expect((await rejected).status()).toBeGreaterThanOrEqual(400)
  await help.getByRole('button', { name: 'Close help' }).click()
  // The graph waits for nearby events before asking its judge. Open the usage
  // report after that provider call has settled so it reads a complete period.
  await expect.poll(async () => {
    const response = await page.request.get('/api/v1/model-usage?operation=judgment')
    const usage = await response.json() as Report
    return usage.recent.some((call) => call.protocol === 'jev' && call.operation === 'judgment' && call.outcome === 'success')
  }, { timeout: 20_000 }).toBe(true)
  await page.getByRole('navigation', { name: 'Main' }).getByRole('link', { name: 'Model usage' }).click()
  await expect(page.getByRole('heading', { name: 'Model usage', exact: true })).toBeVisible()
  const recent = page.getByRole('table', { name: 'Recent calls' })
  const groups = page.getByRole('table', { name: 'Usage by provider, model and operation' })
  await expect(recent.getByRole('row').filter({ hasText: 'Section question' }).filter({ hasText: 'Success' })).toContainText('8 reported')
  const failed = recent.getByRole('row').filter({ hasText: 'Section question' }).filter({ hasText: /Upstream error|Declined/ })
  await expect(failed).toContainText('Unknown')
  await expect(failed).toContainText('(partial)')
  await expect(groups.getByRole('row').filter({ hasText: 'Judgment' }).first()).toContainText('jev')
  const selected = page.getByLabel('Provider protocol')
  await selected.selectOption({ label: 'jev' })
  await expect(recent.getByRole('row').filter({ hasText: 'Section question' })).toHaveCount(0)
  await expect(groups.getByRole('row').filter({ hasText: 'Judgment' })).toBeVisible()
  await selected.selectOption({ label: 'All providers' })
  await page.getByLabel('Model', { exact: true }).selectOption('test-model')
  await page.getByLabel('Operation', { exact: true }).selectOption('section-question')
  await expect(recent.getByRole('row')).toHaveCount(3)
  await expect(groups.getByRole('row')).toHaveCount(2)
  const today = new Date().toISOString().slice(0, 10)
  const filter = new URLSearchParams({ from: today, to: today, model: 'test-model', operation: 'section-question' })
  const read = async () => (await (await page.request.get('/api/v1/model-usage?' + filter.toString())).json()) as Report
  const report = await read()
  expect(report.totals).toMatchObject({ calls: 2, failures: 1, reported_input_tokens: 8, reported_output_tokens: 4, unknown_output_calls: 1 })
  expect(JSON.stringify(report)).not.toMatch(/What does the synthetic|Which evidence supports/)
  await page.goto('about:blank')
  await console.stop()
  await console.start()
  expect(await read()).toEqual(report)
  await open(page, '/model-usage')
  await expect(recent.getByRole('row').filter({ hasText: 'Section question' }).first()).toBeVisible()
  await page.getByLabel('Date range').selectOption('custom')
  const yesterday = new Date(Date.now() - 86_400_000).toISOString().slice(0, 10)
  await page.getByLabel('From, UTC').fill(yesterday)
  await page.getByLabel('Through, UTC').fill(yesterday)
  await page.getByRole('button', { name: 'Apply dates' }).click()
  await expect(page.getByText('No provider calls were recorded in this period.')).toBeVisible()
  await page.getByLabel('Date range').selectOption('1')
  await expect(recent).toBeVisible()
  for (const theme of ['dark', 'light'] as const) {
    await page.emulateMedia({ colorScheme: theme })
    await page.setViewportSize({ width: 1024, height: 768 })
    const { scroll, client } = await fitsSideways(page)
    expect(scroll).toBeLessThanOrEqual(client)
    expect((await new AxeBuilder({ page }).analyze()).violations).toEqual([])
  }
})

test.describe('a fresh empty installation', () => {
  test.use({ firstRun: true })

  test('a reader can open model usage from both settings pages before a provider is used', async ({ page, answerRequests }) => {
    for (const path of ['/settings', '/settings/providers']) {
      await open(page, path)
      await page.getByRole('link', { name: 'View model usage' }).click()
      await expect(page).toHaveURL('/model-usage')
      await expect(page.getByText('No provider calls were recorded in this period.')).toBeVisible()
      await expect(page.getByRole('table', { name: 'Recent calls' })).toHaveCount(0)
    }
    expect(answerRequests).toHaveLength(0)
  })
})
