import { readFile } from 'node:fs/promises'
import { join } from 'node:path'
import AxeBuilder from '@axe-core/playwright'
import { expect, test } from './binary.ts'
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
})
