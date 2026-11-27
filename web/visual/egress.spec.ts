import AxeBuilder from '@axe-core/playwright'
import { expect, test } from '@playwright/test'
import { open } from './capture.ts'

for (const theme of ['dark', 'light'] as const) {
  test('reviews egress controls with a keyboard in ' + theme, async ({ page }) => {
    await page.setViewportSize({ width: 1024, height: 768 })
    await page.emulateMedia({ colorScheme: theme })
    await open(page, '/protection/egress?target=systemd%3Abackup.service', true)
    await page.getByRole('button', { name: 'Edit allowlist' }).press('Enter')
    await page.getByRole('button', { name: 'Add destination' }).press('Enter')
    expect((await new AxeBuilder({ page }).analyze()).violations).toEqual([])
    await page.getByRole('button', { name: 'Cancel' }).press('Enter')
    await page.getByLabel('Observation window').selectOption('custom')
    await page.getByRole('button', { name: 'Review trial' }).press('Enter')
    await expect(page.getByRole('button', { name: 'Start 60-second trial' })).toBeDisabled()
    expect((await new AxeBuilder({ page }).analyze()).violations).toEqual([])
    await page.getByLabel('Type the workload name').fill('backup.service')
    await page.getByLabel('Reason for this change').fill('Verify the fixture destinations.')
    await page.getByRole('button', { name: 'Start 60-second trial' }).press('Enter')
    await page.getByRole('button', { name: 'Review restore' }).press('Enter')
    await expect(page.getByRole('button', { name: 'Restore observation' })).toBeDisabled()
    await page.getByLabel('Type the workload name').fill('backup.service')
    await page.getByLabel('Reason for this change').fill('Return the fixture to observation.')
    await page.getByRole('button', { name: 'Restore observation' }).press('Enter')
    await expect(page.getByText('Observing', { exact: true })).toBeVisible()
  })
}
