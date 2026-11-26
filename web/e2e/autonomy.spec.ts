import { mkdtemp, rmdir } from 'node:fs/promises'
import { expect, test } from './binary.ts'
import { open } from './screens.ts'

test.use({ replay: { live: true } })

test('a directory delegation is explicit, observable and revocable through the embedded console', async ({ page, console }) => {
  const scope = await mkdtemp('/tmp/ometsuke-browser-delegation-')
  try {
    await open(page, console.link())
    await open(page, '/protection')
    const mutations: string[] = []
    page.on('request', (request) => {
      if (request.method() === 'PUT' && new URL(request.url()).pathname === '/api/v1/autonomy') mutations.push(request.postData() ?? '')
    })
    await page.getByRole('link', { name: 'Autonomous investigation' }).click()
    await expect(page.getByRole('heading', { name: 'Autonomous investigation is off' })).toBeVisible()
    const arm = page.getByRole('button', { name: 'Start investigation' })
    await page.getByLabel('Directory to protect').fill(scope)
    await page.getByLabel('Reason for this delegation').fill('Review the in-memory observation workflow.')
    await expect(arm).toBeDisabled()
    expect(mutations).toEqual([])
    await page.getByLabel('Type the directory again to confirm').fill(scope)
    await arm.click()
    await expect(page.getByRole('heading', { name: 'Observing the directory' })).toBeVisible()
    expect(mutations).toHaveLength(1)
    await expect(page.getByRole('region', { name: 'Investigation status' })).toContainText(scope)
    await page.reload()
    const revoke = page.getByRole('button', { name: 'Revoke delegation' })
    await expect(revoke).toBeDisabled()
    await page.getByLabel('Type the directory again to confirm').fill(scope)
    await page.getByLabel('Reason for revocation').fill('The local test delegation has finished.')
    await revoke.click()
    await expect(page.getByRole('heading', { name: 'Autonomous investigation is off' })).toBeVisible()
    expect(mutations).toHaveLength(2)
  } finally { await rmdir(scope) }
})

test('a previously open executable review cannot block a connection after its investigation has ended', async ({ page, console, guard }) => {
  guard.allow(/status of 409 .*\/api\/v1\/autonomy\)$/)
  const scope = '/tmp/closed-investigation'
  const path = scope + '/worker'
  await open(page, console.link())
  // Recreate a browser tab displaying an old review, with the current GET values for all other fields.
  const current = await (await page.request.get('/api/v1/autonomy')).json() as import('../src/api/generated/schema').components['schemas']['AutonomyView']
  expect(current.state).toBe('off')
  const old = { ...current, scope, state: 'review', revision: 'expired-review', detail: 'Awaiting an operator.',
    targets: [{ target: path, state: 'review', detail: 'Monitor proof recorded.', monitor_policy: 'watch-worker', enforcement_policy: '', model: 'test-model', withheld: 1, blocked: 0 }] }
  await page.route('**/api/v1/autonomy', async (route) => {
    if (route.request().method() === 'GET') await route.fulfill({ json: old })
    else await route.continue()
  })
  const attempts: unknown[] = []
  page.on('request', (r) => { if (r.method() === 'PUT' && new URL(r.url()).pathname === '/api/v1/autonomy') attempts.push(r.postDataJSON() as unknown) })
  await open(page, '/protection/autonomous')
  const executable = page.getByRole('region', { name: 'Executable ' + path })
  const approve = executable.getByRole('button', { name: 'Approve connection blocking' })
  await expect(approve).toBeDisabled()
  expect(attempts).toEqual([])
  await executable.getByLabel('Type the full executable path to confirm').fill(path)
  await executable.getByLabel('Reason for approving this block').fill('Reviewed the previous evidence.')
  const result = page.waitForResponse((r) => r.request().method() === 'PUT' && new URL(r.url()).pathname === '/api/v1/autonomy')
  await approve.click()
  expect((await result).status()).toBe(409)
  await expect(executable.getByRole('button', { name: 'Reload proposal' })).toBeVisible()
  await expect(approve).toBeDisabled()
  expect(attempts).toEqual([{ action: 'approve', revision: old.revision, scope, confirm_scope: scope, target: path, confirm_target: path, reason: 'Reviewed the previous evidence.' }])
  const state = await (await page.request.get('/api/v1/autonomy')).json() as { state: string; targets: unknown[] }
  expect(state).toMatchObject({ state: 'off', targets: [] })
})
