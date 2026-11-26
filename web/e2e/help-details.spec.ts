import { readFile } from 'node:fs/promises'
import { join } from 'node:path'
import AxeBuilder from '@axe-core/playwright'
import { openHelp, ask, trigger } from './help.ts'
import { REPO } from './paths.ts'
import { open, replayed } from './screens.ts'
import { expect, test } from './stubs/models.ts'

test.use({ liveAgent: true })

test('case and provider help retain unsaved values and send only the public context', async ({ page, console, answerRequests }) => {
  await open(page, console.link())
  await open(page, '/decisions')
  const link = page.getByRole('article', { name: 'Case 0001' }).getByRole('link')
  await expect(link).toBeVisible({ timeout: 20_000 })
  await link.click()
  const reason = page.getByLabel('Reason, kept in the audit log')
  await expect(reason).toHaveValue('Review the recorded process.')
  await reason.fill('unsaved-case-fixture')
  let panel = await openHelp(page)
  const q = 'Which evidence is available for this case?'
  expect(await ask(page, panel, q)).toEqual({ question: q, section: 'decisions', topic: 'case-detail', case_id: '0001' })
  await panel.getByRole('button', { name: 'Close help' }).click()
  await expect(reason).toHaveValue('unsaved-case-fixture')
  await open(page, '/settings/providers')
  const endpoint = page.getByLabel('Language model endpoint')
  await endpoint.fill('https://unsaved-fixture.invalid/v1')
  await page.getByLabel('Language model credential').selectOption('replace')
  const key = page.getByLabel('New language model API key')
  await key.fill('dummy-unsaved-key')
  panel = await openHelp(page)
  const settings = 'When do I need to replace the key?'
  expect(await ask(page, panel, settings)).toEqual({ question: settings, section: 'providers', topic: 'provider-setup' })
  await panel.getByLabel('Ask a question').press('Escape')
  await expect(endpoint).toHaveValue('https://unsaved-fixture.invalid/v1')
  await expect(key).toHaveValue('dummy-unsaved-key')
  expect(answerRequests).toHaveLength(2)
  expect(answerRequests.join(' ')).not.toMatch(/unsaved-case-fixture|unsaved-fixture|dummy-unsaved-key/)
})

test('policy help preserves YAML, guided drafts and confirmation fields', async ({ page, console, answerRequests }) => {
  const name = 'ometsuke-lab-enforce'
  const yaml = await readFile(join(REPO, 'testdata/policies', name + '.yaml'), 'utf8')
  await open(page, console.link())
  await replayed(page, 53)
  await open(page, '/policies/load?guide=1')
  await page.getByLabel('Policy name').fill('private-watch-fixture')
  await page.getByLabel('Absolute path').fill('/tmp/private-watch-fixture')
  let panel = await openHelp(page)
  await expect(panel.getByText('Guided policy setup', { exact: true })).toBeVisible()
  await panel.getByLabel('Ask a question').press('Escape')
  await expect(page).toHaveURL('/policies/load?guide=1')
  await expect(page.getByLabel('Absolute path')).toHaveValue('/tmp/private-watch-fixture')
  await open(page, '/policies/load')
  const definition = page.getByLabel('TracingPolicy, as YAML')
  await definition.fill('# unsaved-fixture-definition\n' + yaml)
  panel = await openHelp(page)
  const load = 'How do I check this definition?'
  expect(await ask(page, panel, load)).toEqual({ question: load, section: 'policies', topic: 'policy-load' })
  await panel.getByLabel('Ask a question').press('Escape')
  await expect(definition).toHaveValue('# unsaved-fixture-definition\n' + yaml)
  await expect(trigger(page)).toBeFocused()
  await definition.fill(yaml)
  await page.getByRole('button', { name: 'Check it against the schema' }).click()
  await expect(page.getByText('It matches the Tetragon 1.8.0 schema.')).toBeVisible()
  await page.getByLabel('Reason, kept in the audit log').fill('Load the recording policy on the in-memory agent.')
  await page.getByRole('button', { name: 'Seal and load' }).click()
  await expect(page).toHaveURL('/policies/' + name)
  panel = await openHelp(page)
  const detail = 'What does the current mode mean?'
  expect(await ask(page, panel, detail)).toEqual({ question: detail, section: 'policies', topic: 'policy-detail', policy_name: name })
  await panel.getByRole('button', { name: 'Close help' }).click()
  await page.getByRole('link', { name: 'Switch to enforce' }).click()
  const reason = page.getByLabel('Reason, kept in the audit log')
  const confirm = page.getByLabel('Type the policy name to confirm')
  await reason.fill('unsaved-enforcement-reason')
  await confirm.fill('private-confirmation-fixture')
  panel = await openHelp(page)
  const enforce = 'What is the effect of this mode change?'
  expect(await ask(page, panel, enforce)).toEqual({ question: enforce, section: 'policies', topic: 'policy-enforce', policy_name: name })
  for (const theme of ['dark', 'light'] as const) {
    await page.emulateMedia({ colorScheme: theme })
    expect((await new AxeBuilder({ page }).analyze()).violations).toEqual([])
  }
  await panel.getByLabel('Ask a question').press('Escape')
  await expect(page).toHaveURL('/policies/' + name + '/enforce')
  await expect(reason).toHaveValue('unsaved-enforcement-reason')
  await expect(confirm).toHaveValue('private-confirmation-fixture')
  expect(answerRequests.join(' ')).not.toMatch(/private-watch-fixture|unsaved-fixture-definition|unsaved-enforcement-reason|private-confirmation-fixture/)
  const response = await page.request.get('/api/v1/policies')
  const policies = await response.json() as { rows: { name: string; standing: string }[] }
  expect(policies.rows.find((row) => row.name === name)?.standing).toBe('watching')
})
