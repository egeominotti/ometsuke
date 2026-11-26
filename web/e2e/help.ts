import { expect, type Locator, type Page } from '@playwright/test'
import type { components } from '../src/api/generated/schema'

export const trigger = (page: Page): Locator => page.getByRole('banner').getByRole('button', { name: 'AI help', exact: true })

export async function openHelp(page: Page): Promise<Locator> {
  await trigger(page).press('Enter')
  const panel = page.getByRole('dialog', { name: 'AI help', exact: true })
  await expect(panel.getByRole('heading', { name: 'AI help', exact: true })).toBeFocused()
  await expect(panel.getByText('Page guide', { exact: true })).toBeVisible()
  return panel
}

/** Submit through the real binary and read back the context the browser chose. */
export async function ask(page: Page, panel: Locator, question: string): Promise<components['schemas']['AssistRequest']> {
  await panel.getByLabel('Ask a question').fill(question)
  const answer = page.waitForResponse((r) => new URL(r.url()).pathname === '/api/v1/assist' && r.request().method() === 'POST')
  await panel.getByRole('button', { name: 'Ask AI', exact: true }).press('Enter')
  const response = await answer
  expect(response.status(), await response.text()).toBe(200)
  await expect(panel.getByText('The first entry records a process.', { exact: true })).toBeVisible()
  return response.request().postDataJSON() as components['schemas']['AssistRequest']
}
