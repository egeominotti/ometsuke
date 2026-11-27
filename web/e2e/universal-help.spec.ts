import AxeBuilder from '@axe-core/playwright'
import type { Page } from '@playwright/test'
import { ask, openHelp, trigger } from './help.ts'
import { open, replayed } from './screens.ts'
import { expect, test } from './stubs/models.ts'

test.use({ liveAgent: true })

const areas = [
  ['Overview', '/', 'overview'], ['Events', '/events', 'events'], ['Process tree', '/tree', 'tree'],
  ['Alert', '/alerts', 'alerts'], ['Threat signals', '/threats', 'threats'], ['Decisions', '/decisions', 'decisions'], ['Decision graphs', '/graphs', 'graphs'], ['Policies', '/policies', 'policies'],
  ['Health', '/health', 'health'], ['Audit log', '/audit', 'audit'], ['Settings', '/settings', 'settings'],
] as const

for (const [label, path, section] of areas) {
  test('AI help opens from ' + label + ' and submits only the selected context', async ({ page, console, answerRequests }) => {
    await open(page, console.link())
    await replayed(page, 53)
    await open(page, path)
    const panel = await openHelp(page)
    const question = 'How can I use this page?'
    const field = panel.getByLabel('Ask a question')
    await panel.getByRole('button', { name: /\?$/ }).first().click()
    await expect(field).not.toHaveValue('')
    await field.fill(question)
    expect(answerRequests).toHaveLength(0)
    const payload = await ask(page, panel, question)
    expect(payload.section).toBe(section)
    if (section === 'events') expect(payload.entry_id).toBe(new URL(page.url()).searchParams.get('entry'))
    const allowed = ['section', 'question']
    if (section === 'events' || section === 'tree') allowed.push('entry_id')
    if (section === 'graphs') {
      const selected = page.getByRole('link', { name: 'Explain this step' })
      const url = new URL((await selected.getAttribute('href')) ?? '', page.url())
      expect(payload.graph_name).toBe(url.searchParams.get('graph_name'))
      expect(payload.graph_step).toBe(url.searchParams.get('graph_step'))
      allowed.push('graph_name', 'graph_step')
    }
    if (section === 'threats') allowed.push('signal_id')
    expect(Object.keys(payload).filter((key) => !allowed.includes(key))).toEqual([])
    expect(answerRequests).toHaveLength(1)
    await panel.getByRole('button', { name: 'Close help' }).press('Enter')
    await expect(panel).toBeHidden()
    await expect(trigger(page)).toBeFocused()
  })
}

async function openOverviewHelp(page: Page, link: string) {
  // A live agent can show the first-run screen until the first entries arrive.
  await replayed(page, 53)
  await open(page, link)
  const panel = await openHelp(page)
  await expect(panel.getByText('Overview', { exact: true })).toBeVisible()
  return panel
}

test('keyboard help leaves its route intact and clears stale answers when the operator navigates', async ({ page, console }) => {
  const panel = await openOverviewHelp(page, console.link())
  await ask(page, panel, 'What is recorded on this page?')
  for (const theme of ['dark', 'light'] as const) {
    await page.emulateMedia({ colorScheme: theme })
    expect((await new AxeBuilder({ page }).analyze()).violations).toEqual([])
  }
  const nav = page.getByRole('navigation', { name: 'Main' })
  await nav.getByRole('link', { name: 'Settings', exact: true }).click()
  await expect(page).toHaveURL('/settings')
  await expect(panel.getByText('Settings', { exact: true })).toBeVisible()
  await expect(panel.getByLabel('Ask a question')).toHaveValue('')
  await expect(panel.getByText('The first entry records a process.', { exact: true })).toHaveCount(0)
  await panel.getByLabel('Ask a question').press('Escape')
  await expect(panel).toBeHidden()
  await expect(trigger(page)).toBeFocused()
})

test('Escape during a route change returns focus to the help button', async ({ page, console }) => {
  const panel = await openOverviewHelp(page, console.link())
  const escape = await panel.getByLabel('Ask a question').evaluateHandle((oldField) => {
    // Deliver Escape as soon as the new field is mounted, before pending route effects run.
    const key = new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true })
    const observer = new MutationObserver(() => {
      if (oldField.isConnected) return
      const field = document.querySelector<HTMLTextAreaElement>('[role="dialog"] textarea')
      if (!field) return
      observer.disconnect()
      field.focus()
      field.dispatchEvent(key)
    })
    observer.observe(document.body, { childList: true, subtree: true })
    return key
  })
  await page.getByRole('navigation', { name: 'Main' }).getByRole('link', { name: 'Settings', exact: true }).click()
  await expect(page).toHaveURL('/settings')
  await expect(panel).toBeHidden()
  expect(await escape.evaluate((key) => key.defaultPrevented)).toBe(true)
  await expect(trigger(page)).toBeFocused()
})

test('help stays reachable after scrolling and leaves the rest of the page keyboard accessible', async ({ page, console }) => {
  await page.setViewportSize({ width: 1024, height: 768 })
  await open(page, console.link())
  await replayed(page, 53)
  await open(page, '/health')
  await page.evaluate(() => window.scrollTo(0, document.body.scrollHeight))
  expect(await page.evaluate(() => window.scrollY)).toBeGreaterThan(0)
  await expect(trigger(page)).toBeInViewport()
  const panel = await openHelp(page)
  await expect(panel).toBeInViewport({ ratio: 1 })
  const settings = panel.getByRole('link', { name: /Model provider settings/ })
  await settings.focus()
  await page.keyboard.press('Tab')
  await expect(page.getByRole('button', { name: 'Operator', exact: true })).toBeFocused()
  await page.keyboard.press('Escape')
  await expect(trigger(page)).toBeFocused()
})

test('a reader can use the local page guide', async ({ page, answerRequests }) => {
  await open(page, '/audit')
  const panel = await openHelp(page)
  await expect(panel.getByRole('button', { name: 'Ask AI', exact: true })).toHaveCount(0)
  expect(answerRequests).toHaveLength(0)
})

test.describe('the empty host', () => {
  test.use({ firstRun: true })

  test('an operator asks installation questions before connecting or recording any events', async ({ page, console, answerRequests }) => {
    await open(page, console.link())
    const socket = page.getByLabel('Tetragon socket')
    await socket.fill('unix:///run/unsaved.sock')
    const panel = await openHelp(page)
    expect(answerRequests).toHaveLength(0)
    expect(await ask(page, panel, 'How do I connect the agent?')).toEqual({
      section: 'onboarding', topic: 'install', question: 'How do I connect the agent?',
    })
    await panel.getByRole('button', { name: 'Close help' }).click()
    await expect(socket).toHaveValue('unix:///run/unsaved.sock')
    expect(answerRequests.join(' ')).not.toContain('unsaved.sock')
  })
})
