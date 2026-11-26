import AxeBuilder from '@axe-core/playwright'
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

test('keyboard help leaves its route intact and clears stale answers when the operator navigates', async ({ page, console }) => {
  await open(page, console.link())
  await replayed(page, 53)
  const panel = await openHelp(page)
  await ask(page, panel, 'What is recorded on this page?')
  for (const theme of ['dark', 'light'] as const) {
    await page.emulateMedia({ colorScheme: theme })
    expect((await new AxeBuilder({ page }).analyze()).violations).toEqual([])
  }
  const nav = page.getByRole('navigation', { name: 'Main' })
  await nav.getByRole('link', { name: 'Settings', exact: true }).click()
  await expect(page).toHaveURL('/settings')
  const next = (await panel.isVisible()) ? panel : await openHelp(page)
  await expect(next.getByLabel('Ask a question')).toHaveValue('')
  await expect(next.getByText('The first entry records a process.', { exact: true })).toHaveCount(0)
  await next.getByLabel('Ask a question').press('Escape')
  await expect(next).toBeHidden()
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
