import { readFile } from 'node:fs/promises'
import { join } from 'node:path'
import AxeBuilder from '@axe-core/playwright'
import { expect, test } from './binary.ts'
import { openHelp } from './help.ts'
import { REPO } from './paths.ts'
import { open } from './screens.ts'

test.use({ replay: { live: true } })

test('an operator validates and loads a monitored policy, checks its proof and reads the audit record', async ({ page, console }) => {
  const name = 'ometsuke-lab-watch'
  const text = await readFile(join(REPO, 'testdata/policies', name + '.yaml'), 'utf8')
  await open(page, console.link())
  await expect.poll(async () => (await page.request.get('/api/v1/policies')).status()).toBe(200)
  await open(page, '/policies')
  await page.getByRole('link', { name: 'Load a policy' }).click()
  const dialog = page.getByRole('dialog')
  await expect(dialog.getByRole('heading')).toHaveText('Load a policy in watch mode')
  const field = dialog.getByLabel('TracingPolicy, as YAML')
  await field.fill('kind: Wrong')
  await dialog.getByRole('button', { name: 'Check it against the schema' }).click()
  await expect(dialog.getByText('The policy has problems')).toBeVisible()
  await field.fill(text)
  await dialog.getByRole('button', { name: 'Check it against the schema' }).click()
  await expect(dialog.getByText('It matches the Tetragon 1.8.0 schema.')).toBeVisible()
  await dialog.getByRole('button', { name: 'Seal and load' }).click()
  const reason = dialog.getByLabel('Reason, kept in the audit log')
  await expect(reason).toBeFocused()
  await reason.fill('Observe the synthetic loopback connections.')
  for (const theme of ['dark', 'light'] as const) {
    await page.emulateMedia({ colorScheme: theme })
    expect((await new AxeBuilder({ page }).analyze()).violations).toEqual([])
  }
  await dialog.getByRole('button', { name: 'Seal and load' }).click()
  await expect(page).toHaveURL(new RegExp('/policies/' + name + '$'))
  await expect(page.getByRole('heading', { name, exact: true })).toBeVisible()
  await expect(page.getByRole('link', { name: 'Switch to enforce' })).toHaveCount(0)
  await open(page, '/audit')
  await expect(page.getByText('Observe the synthetic loopback connections.', { exact: true })).toBeVisible()
  await open(page, '/policies/' + name)
  await page.getByRole('button', { name: 'Edit a copy' }).click()
  const draft = page.getByLabel('TracingPolicy, as YAML')
  await expect(draft).toBeEditable()
  await page.getByRole('button', { name: 'Check it against the schema' }).click()
  await expect(page.getByText(/Give the copy a different policy name/)).toBeVisible()
  const copyName = name + '-copy'
  await draft.fill(text.replace('name: ' + name, 'name: ' + copyName))
  await page.getByRole('button', { name: 'Check it against the schema' }).click()
  await expect(page.getByText('It matches the Tetragon 1.8.0 schema.')).toBeVisible()
  await page.getByLabel('Reason, kept in the audit log').fill('Observe a separate in-memory fixture.')
  await page.getByRole('button', { name: 'Seal and load' }).click()
  await expect(page).toHaveURL('/policies/' + copyName)
  const rows = await (await page.request.get('/api/v1/policies')).json() as { rows: { name: string; standing: string }[] }
  expect(rows.rows.filter((row) => row.standing === 'watching').map((row) => row.name).sort()).toEqual([name, copyName])
})

test('both mode changes require a typed name and a keyboard seal on the in-memory agent', async ({ page, console }) => {
  const name = 'ometsuke-lab-enforce'
  const text = await readFile(join(REPO, 'testdata/policies', name + '.yaml'), 'utf8')
  await open(page, console.link())
  await open(page, '/policies')
  await page.getByRole('link', { name: 'Load a policy' }).press('Enter')
  let dialog = page.getByRole('dialog')
  await dialog.getByLabel('TracingPolicy, as YAML').fill(text)
  await dialog.getByRole('button', { name: 'Check it against the schema' }).press('Enter')
  await expect(dialog.getByText('It matches the Tetragon 1.8.0 schema.')).toBeVisible()
  await dialog.getByLabel('Reason, kept in the audit log').fill('Monitor the in-memory fixture.')
  await dialog.getByRole('button', { name: 'Seal and load' }).press('Enter')
  await expect(page).toHaveURL('/policies/' + name)
  for (const [mode, button, reason] of [
    ['enforce', 'Confirm enforcement', 'Exercise the fake agent mode change.'],
    ['watch', 'Confirm watch mode', 'Restore the fake to watch mode.'],
  ] as const) {
    await open(page, '/policies/' + name + '/' + mode)
    dialog = page.getByRole('dialog')
    await dialog.getByLabel('Reason, kept in the audit log').fill(reason)
    const confirmation = dialog.getByLabel('Type the policy name to confirm')
    await confirmation.fill('incorrect')
    await dialog.getByRole('button', { name: button }).press('Enter')
    await expect(confirmation).toBeFocused()
    await confirmation.fill(name)
    const help = await openHelp(page)
    await expect(help.getByText(mode === 'watch' ? 'Return to watch mode' : 'Confirm enforcement', { exact: true })).toBeVisible()
    await help.getByRole('button', { name: 'Close help' }).press('Escape')
    await expect(page).toHaveURL('/policies/' + name + '/' + mode)
    await expect(confirmation).toHaveValue(name)
    await expect(dialog.getByLabel('Reason, kept in the audit log')).toHaveValue(reason)
    for (const theme of ['dark', 'light'] as const) {
      await page.emulateMedia({ colorScheme: theme })
      expect((await new AxeBuilder({ page }).analyze()).violations).toEqual([])
    }
    await dialog.getByRole('button', { name: button }).press('Enter')
    await expect(page).toHaveURL('/audit')
    await expect(page.getByText(reason, { exact: true })).toBeVisible()
  }
  const response = await page.request.get('/api/v1/policies')
  const body = await response.json() as { rows: { name: string; standing: string }[] }
  expect(body.rows.find((row) => row.name === name)?.standing).toBe('watching')
})
