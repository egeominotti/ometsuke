import { readFile } from 'node:fs/promises'
import { join } from 'node:path'
import { expect, test } from './binary.ts'
import { REPO } from './paths.ts'
import { open } from './screens.ts'

test.use({ replay: { live: true } })

test('an open proposal that expires before confirmation cannot switch the replacement policy', async ({ page, console, guard }) => {
  guard.allow(/status of 409 .*\/api\/v1\/policies\/ometsuke-lab-enforce\/enforce\)$/)
  const name = 'ometsuke-lab-enforce'
  const definition = await readFile(join(REPO, 'testdata/policies', name + '.yaml'), 'utf8')
  await open(page, console.link())
  await open(page, '/policies/load')
  await page.getByLabel('TracingPolicy, as YAML').fill(definition)
  await page.getByRole('button', { name: 'Check it against the schema' }).click()
  await expect(page.getByText('It matches the Tetragon 1.8.0 schema.')).toBeVisible()
  await page.getByLabel('Reason, kept in the audit log').fill('Observe the in-memory test policy.')
  await page.getByRole('button', { name: 'Seal and load' }).click()
  await expect(page).toHaveURL('/policies/' + name)
  const path = '/policies/' + name + '/enforce'
  const api = '/api/v1' + path
  const query = '?protection_revision=previous-review'
  // Supply the view the browser had while the old proposal was open. The actual seal goes to the running binary.
  const oldPreview = await page.request.get(api)
  expect(oldPreview.status()).toBe(200)
  await page.route('**' + api + query, (route) => route.fulfill({ response: oldPreview }))
  await open(page, path + query)
  await page.getByLabel('Type the policy name to confirm').fill(name)
  await page.getByLabel('Reason, kept in the audit log').fill('Reviewed the previous load.')
  const posts: string[] = []
  page.on('request', (r) => { if (new URL(r.url()).pathname === api && r.method() === 'POST') posts.push(r.postData() ?? '') })
  const result = page.waitForResponse((r) => new URL(r.url()).pathname === api && r.request().method() === 'POST')
  await page.getByRole('button', { name: 'Confirm enforcement' }).click()
  expect((await result).status()).toBe(409)
  await expect(page.getByRole('alert')).toContainText('This proposal is no longer current.')
  await expect(page.getByRole('button', { name: 'Confirm enforcement' })).toHaveCount(0)
  expect(posts.map((body) => JSON.parse(body) as unknown)).toEqual([{ confirm: name, reason: 'Reviewed the previous load.', protection_revision: 'previous-review' }])
  await page.getByRole('link', { name: 'Return to protection' }).click()
  await expect(page.getByRole('heading', { name: 'Manual control' })).toBeVisible()
  const policies = await (await page.request.get('/api/v1/policies')).json() as { rows: { name: string; standing: string }[] }
  expect(policies.rows.find((p) => p.name === name)?.standing).toBe('watching')
})
