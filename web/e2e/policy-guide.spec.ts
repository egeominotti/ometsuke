import AxeBuilder from '@axe-core/playwright'
import { expect, test } from './binary.ts'
import { open } from './screens.ts'

test.use({ replay: { live: true } })

for (const [activity, scope, path, hook] of [
  ['File opens', 'A directory', '/tmp/guide', 'security_file_open'],
  ['TCP connections', 'An exact path', '/usr/bin/example', 'tcp_connect'],
] as const) {
  test('guided policy setup for ' + activity, async ({ page, console }) => {
    await open(page, console.link())
    await open(page, '/policies')
    await page.getByRole('link', { name: 'Guided setup' }).click()
    await page.getByLabel('Activity to record').selectOption({ label: activity })
    await page.getByLabel('Match').selectOption({ label: scope })
    await page.getByLabel('Policy name').fill('guided-watch')
    await page.getByLabel('Absolute path').fill(path)
    for (const theme of ['dark', 'light'] as const) {
      await page.emulateMedia({ colorScheme: theme })
      expect((await new AxeBuilder({ page }).analyze()).violations).toEqual([])
    }
    await page.getByRole('button', { name: 'Review policy' }).click()
    await expect(page.getByRole('status').filter({ hasText: 'It matches the Tetragon' })).toBeVisible()
    await expect(page.getByLabel('TracingPolicy, as YAML')).toHaveValue(new RegExp(hook))
    await page.getByRole('button', { name: 'Change settings' }).click()
    await expect(page.getByLabel('Absolute path')).toHaveValue(path)
    await page.getByRole('button', { name: 'Review policy' }).click()
    await page.getByLabel('Reason, kept in the audit log').fill('Record activity for the guided example.')
    await page.getByRole('button', { name: 'Seal and load' }).click()
    await expect(page).toHaveURL('/policies/guided-watch')
    await expect(page.getByRole('link', { name: 'Switch to enforce' })).toHaveCount(0)
  })
}
