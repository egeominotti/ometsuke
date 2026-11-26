import { join } from 'node:path'
import type { components } from '../src/api/generated/schema'
import { RECORDINGS } from './paths.ts'
import { open, replayed } from './screens.ts'
import { expect, test } from './stubs/models.ts'

test.use({ liveAgent: true, modelRecording: join(RECORDINGS, 'hostile-case.jsonl') })

test('an operator follows both records behind a signal, explains it and reviews its exact watch draft', async ({ page, console, answerRequests }) => {
  const writes: string[] = []
  page.on('request', (request) => {
    const path = new URL(request.url()).pathname
    if (request.method() !== 'GET' && /^\/api\/v1\/(?:protection|policies\/(?:load|[^/]+\/(?:enforce|watch)))$/.test(path)) writes.push(path)
  })
  await open(page, console.link())
  await replayed(page, 3)
  await page.getByRole('link', { name: 'Threat signals', exact: true }).click()
  const body = await (await page.request.get('/api/v1/threat-signals')).json() as components['schemas']['ThreatSignals']
  expect(body.signals).toHaveLength(1)
  const signal = body.signals[0]!
  expect(signal.evidence).toHaveLength(2)
  for (const { entry_id } of signal.evidence) {
    const evidence = page.locator('a[href="/events?entry=' + encodeURIComponent(entry_id) + '"]')
    await evidence.click()
    await expect(page.getByRole('complementary', { name: 'Selected entry' })).toBeVisible()
    expect(new URL(page.url()).searchParams.get('entry')).toBe(entry_id)
    await page.goBack()
  }
  expect(answerRequests).toHaveLength(0)
  await page.getByRole('link', { name: 'Explain with AI' }).click()
  const question = 'Which observations support this signal?'
  await page.getByLabel('Your question').fill(question)
  const explanation = page.waitForResponse((r) => new URL(r.url()).pathname === '/api/v1/assist' && r.request().method() === 'POST')
  await page.getByRole('button', { name: 'Ask assistant' }).click()
  const explained = await explanation
  expect(explained.status(), await explained.text()).toBe(200)
  expect(explained.request().postDataJSON()).toEqual({ section: 'threats', signal_id: signal.id, question })
  await expect(page.getByRole('link', { name: 'Source 1', exact: true }).first()).toBeVisible()
  await page.goBack()
  await page.getByRole('link', { name: 'Draft a watch policy' }).click()
  await page.getByLabel('Your question').fill('Suggest a watch policy for this signal.')
  const request = page.waitForResponse((r) => new URL(r.url()).pathname === '/api/v1/assist' && r.request().method() === 'POST')
  await page.getByRole('button', { name: 'Ask assistant' }).click()
  const response = await request
  expect(response.status(), await response.text()).toBe(200)
  expect(response.request().postDataJSON()).toMatchObject({ section: 'policies', signal_id: signal.id, draft_policy: true })
  await page.getByRole('button', { name: 'Review policy draft' }).click()
  await expect(page.getByLabel('Activity to record')).toHaveValue(signal.activity)
  await expect(page.getByLabel('Absolute path')).toHaveValue(signal.target)
  await page.getByRole('button', { name: 'Review policy' }).click()
  await expect(page.getByLabel('TracingPolicy, as YAML')).toHaveValue(/policy-mode[\s\S]*monitor/)
  await expect(page.getByText(/It matches the Tetragon/)).toBeVisible()
  expect(answerRequests).toHaveLength(2)
  expect(answerRequests.join(' ')).not.toContain(signal.target)
  expect(writes).toEqual([])
})

test('the operator verifies a signal-bound response definition and signs its monitor-only load', async ({ page, console, answerRequests }) => {
  await open(page, console.link())
  await replayed(page, 3)
  await open(page, '/threats')
  const report = await (await page.request.get('/api/v1/threat-signals')).json() as components['schemas']['ThreatSignals']
  const signal = report.signals[0]
  if (!signal?.response_policy) throw new Error('The recorded observations did not support a response policy.')
  const draft = signal.response_policy
  const writes: string[] = []
  page.on('request', (request) => {
    if (request.method() === 'POST') writes.push(new URL(request.url()).pathname)
  })
  await page.getByRole('link', { name: 'Review response policy' }).click()
  expect(new URL(page.url()).searchParams.get('signal')).toBe(signal.id)
  const field = page.getByLabel('TracingPolicy, as YAML')
  await expect(field).toHaveValue(draft.text)
  await page.getByRole('button', { name: 'Check it against the schema' }).click()
  await expect(page.getByText('It matches the Tetragon 1.8.0 schema.')).toBeVisible()
  const reason = page.getByLabel('Reason, kept in the audit log')
  await page.getByRole('button', { name: 'Seal and load' }).click()
  await expect(reason).toBeFocused()
  expect(writes).not.toContain('/api/v1/policies/load')
  await reason.fill('Observe the exact response scope on the in-memory agent.')
  await page.getByRole('button', { name: 'Seal and load' }).click()
  await expect(page).toHaveURL('/policies/' + draft.name)
  await expect(page.getByRole('heading', { name: draft.name })).toBeVisible()
  const inventory = await (await page.request.get('/api/v1/policies')).json() as { rows: { name: string; standing: string }[] }
  expect(inventory.rows.find((r) => r.name === draft.name)?.standing).toBe('watching')
  expect(writes.filter((p) => p === '/api/v1/policies/load')).toHaveLength(1)
  expect(writes.some((p) => p.endsWith('/enforce'))).toBe(false)
  await open(page, '/audit')
  await expect(page.getByText('Observe the exact response scope on the in-memory agent.', { exact: true })).toBeVisible()
  await open(page, '/policies/load?signal=expired-test-signal')
  await expect(page.getByText(/response policy is no longer available/)).toBeVisible()
  await expect(field).toHaveCount(0)
  expect(answerRequests).toHaveLength(0)
})
