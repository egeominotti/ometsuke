import { readFile } from 'node:fs/promises'
import { join } from 'node:path'
import AxeBuilder from '@axe-core/playwright'
import type { components } from '../src/api/generated/schema'
import { ask, openHelp } from './help.ts'
import { REPO } from './paths.ts'
import { open } from './screens.ts'
import { expect, test } from './stubs/models.ts'

test.use({ liveAgent: true })

test('a reader can inspect the protection profile and local guide', async ({ page }) => {
  await open(page, '/protection')
  await expect(page.getByRole('heading', { name: 'Manual control' })).toBeVisible()
  await expect(page.getByText(/open the operator link/i)).toBeVisible()
  await expect(page.getByRole('button', { name: 'Activate automatic monitoring' })).toHaveCount(0)
  const help = await openHelp(page)
  await expect(help.getByText('Protection mode', { exact: true })).toBeVisible()
  await expect(help.getByRole('button', { name: 'Ask AI' })).toHaveCount(0)
})

test('an operator arms and disarms a proven watch on the in-memory agent', async ({ page, console, answerRequests }) => {
  const name = 'ometsuke-lab-enforce'
  const yaml = await readFile(join(REPO, 'testdata/policies', name + '.yaml'), 'utf8')
  await open(page, console.link())
  await open(page, '/policies')
  await page.getByRole('link', { name: 'Load a policy' }).click()
  const policy = page.getByRole('dialog')
  await policy.getByLabel('TracingPolicy, as YAML').fill(yaml)
  await policy.getByRole('button', { name: 'Check it against the schema' }).click()
  await expect(policy.getByText('It matches the Tetragon 1.8.0 schema.')).toBeVisible()
  await policy.getByLabel('Reason, kept in the audit log').fill('Observe the in-memory fixture.')
  await policy.getByRole('button', { name: 'Seal and load' }).click()
  await expect(page).toHaveURL('/policies/' + name)
  await open(page, '/policies')
  await page.getByRole('link', { name: 'Protection mode' }).click()
  const monitored = page.getByLabel('Monitored policy')
  await monitored.selectOption(name)
  const arm = page.getByRole('button', { name: 'Activate automatic monitoring' })
  await expect(arm).toBeDisabled()
  const typed = page.getByLabel('Type the policy name to confirm')
  const reason = page.getByLabel('Reason for this change')
  await typed.fill('different-name')
  await reason.fill('Review new observations from this fixture.')
  await expect(arm).toBeDisabled()
  const help = await openHelp(page)
  const question = 'What does the current protection profile do?'
  expect(answerRequests).toHaveLength(0)
  expect(await ask(page, help, question)).toEqual({ section: 'policies', topic: 'protection', question })
  expect(answerRequests.join(' ')).not.toMatch(/ometsuke-lab-enforce|Review new observations from this fixture/)
  await help.getByRole('button', { name: 'Close help' }).press('Escape')
  await expect(reason).toHaveValue('Review new observations from this fixture.')
  await typed.fill(name)
  for (const theme of ['dark', 'light'] as const) {
    await page.emulateMedia({ colorScheme: theme })
    expect((await new AxeBuilder({ page }).analyze()).violations).toEqual([])
  }
  const put = () => page.waitForResponse((r) => new URL(r.url()).pathname === '/api/v1/protection' && r.request().method() === 'PUT')
  const activated = put()
  await arm.press('Enter')
  const response = await activated
  expect(response.status(), await response.text()).toBe(200)
  const start = response.request().postDataJSON() as components['schemas']['ProtectionChange']
  expect(start).toMatchObject({ mode: 'automatic', policy_name: name, confirm_name: name, binding: expect.any(String) })
  await page.reload()
  await expect(page.getByRole('heading', { name: 'Automatic monitoring armed' })).toBeVisible()
  await expect(reason).toHaveValue('')
  const stop = page.getByRole('button', { name: 'Return to manual control' })
  await expect(stop).toBeDisabled()
  await typed.fill(name)
  await reason.fill('Return the fixture to manual review.')
  const disarmed = put()
  await stop.press('Enter')
  const returned = await disarmed
  expect(returned.status(), await returned.text()).toBe(200)
  await expect(page.getByRole('heading', { name: 'Manual control' })).toBeVisible()
  const state = await (await page.request.get('/api/v1/policies')).json() as { rows: { name: string; standing: string }[] }
  expect(state.rows.find((row) => row.name === name)?.standing).toBe('watching')
  await open(page, '/audit')
  await expect(page.getByText('Review new observations from this fixture.', { exact: true })).toBeVisible()
  await expect(page.getByText('Return the fixture to manual review.', { exact: true })).toBeVisible()
})
