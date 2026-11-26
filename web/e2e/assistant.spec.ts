import AxeBuilder from '@axe-core/playwright'
import { expect, test } from './stubs/models.ts'
import type { components } from '../src/api/generated/schema'
import { open, replayed } from './screens.ts'

test.use({ liveAgent: true })

test('an operator can ask about a selected event and follow its source citation', async ({ page, console }) => {
  await open(page, console.link())
  await replayed(page, 53)
  await open(page, '/events')
  const link = page.getByRole('link', { name: 'Ask assistant' })
  await expect(link).toBeVisible()
  const entry = new URL(page.url()).searchParams.get('entry')
  expect(entry).toBeTruthy()
  await link.click()
  await page.getByLabel('Your question').fill('What evidence does this event contain?')
  const result = page.waitForResponse((r) => r.url().endsWith('/api/v1/assist') && r.request().method() === 'POST')
  await page.getByRole('button', { name: 'Ask assistant' }).press('Enter')
  const response = await result
  expect(response.status()).toBe(200)
  expect(response.request().postDataJSON()).toMatchObject({ section: 'events', entry_id: entry })
  await expect(page.getByText('The first entry records a process.', { exact: true })).toBeVisible()
  const citation = page.getByRole('link', { name: 'Source 1', exact: true }).first()
  await expect(citation).toHaveAttribute('href', '#source-1')
  await citation.click()
  await expect(page.locator('#source-1')).toBeVisible()
  for (const theme of ['dark', 'light'] as const) {
    await page.emulateMedia({ colorScheme: theme })
    expect((await new AxeBuilder({ page }).analyze()).violations).toEqual([])
  }
})

test('a policy suggestion stays a draft through review and schema validation', async ({ page, console }) => {
  const changes: string[] = []
  page.on('request', (request) => {
    const path = new URL(request.url()).pathname
    if (request.method() !== 'GET' && /^\/api\/v1\/policies\/(load|[^/]+\/(enforce|watch))$/.test(path)) changes.push(path)
  })
  await open(page, console.link())
  await replayed(page, 53)
  await open(page, '/policies')
  await page.getByRole('link', { name: 'Suggest a watch policy' }).click()
  await expect(page.getByRole('heading', { name: 'Policy assistant' })).toBeVisible()
  await page.getByLabel('Your question').fill('Suggest a watch policy for the observed activity.')
  const answered = page.waitForResponse((r) => r.url().endsWith('/api/v1/assist') && r.request().method() === 'POST')
  await page.getByRole('button', { name: 'Ask assistant' }).click()
  const response = await answered
  expect(response.status()).toBe(200)
  expect(response.request().postDataJSON()).toMatchObject({ section: 'policies', draft_policy: true })
  const { draft } = await response.json() as components['schemas']['AssistResponse']
  if (!draft) throw new Error('The assistant did not return a policy draft for the recorded activity.')
  expect(draft.scope).toBe('exact')
  await page.getByRole('button', { name: 'Review policy draft' }).click()
  await expect(page.getByLabel('Policy name')).toHaveValue(draft.name)
  await expect(page.getByLabel('Absolute path')).toHaveValue(draft.path)
  await expect(page.getByLabel('Activity to record')).toHaveValue(draft.activity)
  await page.getByRole('button', { name: 'Review policy' }).click()
  await expect(page.getByRole('status').filter({ hasText: 'It matches the Tetragon' })).toBeVisible()
  await expect(page.getByLabel('TracingPolicy, as YAML')).toHaveValue(/policy-mode[\s\S]*monitor/)
  expect(changes).toEqual([])
})

test('a reader can open the assistant without sending a model request', async ({ page }) => {
  const questions: string[] = []
  page.on('request', (request) => {
    if (new URL(request.url()).pathname === '/api/v1/assist') questions.push(request.method())
  })
  await open(page, '/assist?section=events')
  await expect(page.getByText(/Open the operator link/)).toBeVisible()
  await expect(page.getByRole('button', { name: 'Ask assistant' })).toHaveCount(0)
  expect(questions).toEqual([])
})
