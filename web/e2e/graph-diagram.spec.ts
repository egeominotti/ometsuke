import { expect, test } from './binary.ts'
import { open } from './screens.ts'

test('the installed graph exposes its real branches, thresholds and terminal proposals', async ({ page }) => {
  await open(page, '/graphs')
  const diagram = page.getByRole('region', { name: 'Decision diagram', exact: true })
  const clipped = await diagram.locator('.diagram-node-label').evaluateAll((labels) =>
    labels.filter((label) => label.scrollHeight > label.clientHeight + 1).map((label) => label.textContent))
  expect(clipped, 'Every question in the installed graph fits inside its node').toEqual([])
  const step = diagram.getByRole('group', { name: 'Decision steps' }).getByRole('button', { name: /Was it put there and then executed by the same session/ })
  await step.focus()
  await page.keyboard.press('Enter')
  const details = diagram.getByRole('region', { name: 'Step details' })
  await expect(details).toContainText('0.15')
  await expect(details).toContainText('0.85')
  await details.getByRole('button', { name: /^Uncertain/ }).click()
  await expect(details.getByRole('heading')).toHaveText('Bring it to a person')
  await expect(details.getByRole('list', { name: 'Possible outcomes' })).toHaveCount(0)
  await page.setViewportSize({ width: 390, height: 844 })
  await diagram.getByRole('group', { name: 'Decision steps' }).getByRole('button', { name: /Was it put there and then executed by the same session/ }).click()
  await expect(details.getByRole('button', { name: /^No/ })).toBeVisible()
})
