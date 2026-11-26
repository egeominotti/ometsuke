import { expect, test } from './binary.ts'

// Each process starts with an empty ledger and synthetic credentials bound to local destinations.
// No ledger evidence or provider requests are needed to edit settings.
test.use({ replay: { lines: [], env: {
  OMETSUKE_LLM_PROVIDER: 'openai-chat', OMETSUKE_LLM_MODEL: 'old-model', OMETSUKE_LLM_FORMAT: 'schema',
  OMETSUKE_LLM_BASE_URL: 'http://127.0.0.1:9/v1', OMETSUKE_LLM_API_KEY: 'fixture-old-value',
} } })

test('a reader sees the configured endpoints but cannot edit them', async ({ page }) => {
  await page.goto('/settings')
  await page.getByRole('link', { name: 'Model providers' }).click()
  const endpoint = page.getByLabel('Language model endpoint')
  await expect(endpoint).toHaveValue('http://127.0.0.1:9/v1')
  await expect(endpoint).toBeDisabled()
  await expect(page.getByRole('button', { name: 'Save settings' })).toHaveCount(0)
  expect(await page.content()).not.toContain('fixture-old-value')
})

test('an operator can keep, replace and clear credentials and reload the budget and destination', async ({ console, page }) => {
  const link = new URL(console.link())
  link.pathname = '/settings/providers'
  await page.goto(link.href)
  const submit = page.getByRole('button', { name: 'Save settings' })
  const key = page.getByLabel('Language model credential')
  const limit = page.getByLabel('Daily limit (USD)')
  await expect(limit).toBeEnabled()
  await limit.fill('2.75')
  await page.getByLabel('When the budget runs out').selectOption('record')
  await submit.click()
  await expect(page.getByRole('status').filter({ hasText: 'Model settings saved.' })).toBeVisible()
  await expect(key.locator('option:checked')).toHaveText('Keep configured key')

  await page.getByLabel('Language model endpoint').fill('http://127.0.0.1:9/v2')
  await expect(submit).toBeDisabled()
  await key.selectOption('replace')
  const password = page.getByLabel('New language model API key')
  await password.fill('fixture-new-value')
  await submit.click()
  await expect(password).toHaveCount(0)
  await expect(key.locator('option:checked')).toHaveText('Keep configured key')

  await page.getByLabel('Language model endpoint').fill('http://127.0.0.1:9/v3')
  await key.selectOption('clear')
  await submit.click()
  await expect(key.locator('option:checked')).toHaveText('No key configured')
  await page.reload()
  await expect(limit).toHaveValue('2.75')
  await expect(page.getByLabel('When the budget runs out')).toHaveValue('record')
  await expect(page.getByLabel('Language model endpoint')).toHaveValue('http://127.0.0.1:9/v3')
  await expect(key.locator('option:checked')).toHaveText('No key configured')
  expect(await page.evaluate(() => JSON.stringify([localStorage, sessionStorage]))).not.toContain('fixture-new-value')
})

test('switching between configured judges keeps each key with its endpoint', async ({ console, page }) => {
  const link = new URL(console.link())
  link.pathname = '/settings/providers'
  await page.goto(link.href)
  const judge = page.getByLabel('Selected judge')
  await expect(judge).toBeEnabled()
  for (const [name, path] of [['jev', 'jev'], ['Liquid AI', 'liquid']]) {
    await page.getByLabel(name + ' endpoint').fill('http://127.0.0.1:9/' + path)
    await page.getByLabel(name + ' credential').selectOption('replace')
    await page.getByLabel('New ' + name + ' API key').fill('synthetic-' + path)
  }
  const save = page.getByRole('button', { name: 'Save settings' })
  await judge.selectOption('jev')
  await save.click()
  await expect(page.getByRole('status').filter({ hasText: 'Model settings saved.' })).toBeVisible()
  await judge.selectOption('liquid')
  await save.click()
  await expect(page.getByRole('status').filter({ hasText: 'Model settings saved.' })).toBeVisible()
  await page.reload()
  await expect(judge).toHaveValue('liquid')
  await expect(page.getByLabel('jev credential').locator('option:checked')).toHaveText('Keep configured key')
  await expect(page.getByLabel('Liquid AI credential').locator('option:checked')).toHaveText('Keep configured key')
})
