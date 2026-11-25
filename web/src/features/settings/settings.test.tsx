import { screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import type { ConsoleClient } from '@/api/client'
import type { SettingsApi } from '@/api/pending/settings'
import { NOT_CONNECTED } from '@/api/testkit'
import { createUnavailable } from '@/api/unavailable'
import { createFixtureClient } from '@/fixtures/client'
import { SETTINGS } from '@/fixtures/settings'
import { renderAt } from '@/test/render'

async function open(client: ConsoleClient = createFixtureClient()) {
  await renderAt('/settings', client)
  await screen.findByRole('region', { name: 'Judgment' })
}

const links = () => screen.getByRole('region', { name: 'What Ometsuke talks to' })

describe('Settings', () => {
  it('lists the five links, each with its state in its tone', async () => {
    await open()
    expect(screen.getByRole('heading', { level: 1, name: 'Settings' })).toBeInTheDocument()
    expect(document.title).toBe('Settings · Ometsuke')
    const states = [...links().querySelectorAll('[data-tone]')]
    expect(states.map((s) => s.textContent)).toEqual(['connected', 'connected', 'in use', 'not in use', 'reachable'])
    expect(states.map((s) => s.getAttribute('data-tone'))).toEqual(['success', 'success', 'success', 'muted', 'success'])
    expect(states[3]).toHaveClass('text-ink-muted')
    expect(within(links()).getByText('Liquid AI d1-ultra')).toHaveClass('font-semibold')
    expect(within(links()).getByText('unix:///var/run/docker.sock')).toHaveClass('font-mono')
    expect(within(links()).getByText(/^A judge, jev or d1-ultra/)).toHaveClass('text-ink-muted')
  })

  it('names where the language model key comes from, never the key', async () => {
    await open()
    expect(within(links()).getByText('endpoint and model from ometsuke.yaml, key from the environment')).toBeInTheDocument()
    expect(screen.queryByText(/sk-|Bearer/)).toBeNull()
  })

  it('shows the three thresholds read-only', async () => {
    await open()
    const fields = ['No, at or below', 'Yes, at or above', 'Route needed to propose a cut'].map((label) =>
      screen.getByLabelText<HTMLInputElement>(label),
    )
    expect(fields.map((f) => f.value)).toEqual(['0.15', '0.85', '0.90'])
    for (const field of fields) expect(field).toHaveAttribute('readonly')
    const [low] = fields as [HTMLInputElement]
    await userEvent.type(low, '9')
    expect(low.value).toBe('0.15')
    expect(screen.getByText('These are the defaults for new questions. They were tuned on jev 1.13.0; a graph keeps its own values per question.')).toBeInTheDocument()
  })

  it('shows the budget used as a meter and a number', async () => {
    await open()
    const meter = screen.getByRole('img', { name: '12 percent of the daily budget used' })
    expect(meter.querySelector('[data-part="fill"]')).toHaveStyle({ width: '12%' })
    expect(screen.getByText('12% used')).toHaveClass('font-mono')
  })

  it('keeps the choice for a spent budget and says "Not available yet" when it is changed', async () => {
    await open()
    const select = screen.getByLabelText<HTMLSelectElement>('When the budget runs out')
    expect(select.value).toBe('Stop judging and bring uncertain events to a person')
    expect([...select.options].map((o) => o.text)).toEqual([
      'Stop judging and bring uncertain events to a person',
      'Stop judging and only record',
    ])
    await userEvent.selectOptions(select, 'Stop judging and only record')
    expect(select.value).toBe('Stop judging and bring uncertain events to a person')
    expect(screen.getByText('Not available yet')).toHaveAttribute('aria-live', 'polite')
  })

  it.each([
    ['none', [false, false], 'No choice is in force'],
    ['several', [true, true], 'More than one choice is marked as in force'],
  ])('says so when %s of the choices for a spent budget is in force, and picks none', async (_, marks, words) => {
    const client = createFixtureClient()
    const whenOut = SETTINGS.judgment.whenOut.map((choice, i) => ({ ...choice, selected: marks[i] ?? false }))
    vi.spyOn(client.settings, 'read').mockResolvedValue({ ...SETTINGS, judgment: { ...SETTINGS.judgment, whenOut } })
    await open(client)
    const select = screen.getByLabelText<HTMLSelectElement>('When the budget runs out')
    expect(select.value).toBe('')
    expect(select.selectedOptions[0]?.text).toBe(words)
    expect(select.selectedOptions[0]).toBeDisabled()
    expect(select.options).toHaveLength(3)
  })

  it.each([
    [150, 'over budget', 'More than the daily budget used', 'text-warning', '100%'],
    [Number.NaN, 'not available', 'The share of the daily budget used is not available', 'text-ink-muted', '0%'],
    [-3, 'not available', 'The share of the daily budget used is not available', 'text-ink-muted', '0%'],
  ])('says honestly what a budget of %s means', async (percent, used, label, tone, fill) => {
    const client = createFixtureClient()
    vi.spyOn(client.settings, 'read').mockResolvedValue({ ...SETTINGS, judgment: { ...SETTINGS.judgment, budgetPercent: percent } })
    await open(client)
    expect(screen.getByText(used)).toHaveClass('font-mono', tone)
    expect(screen.getByRole('img', { name: label }).querySelector('[data-part="fill"]')).toHaveStyle({ width: fill })
    expect(screen.queryByText(/NaN|150%/)).toBeNull()
  })

  it('shows access and keeping, and keeps redaction on when it is changed', async () => {
    await open()
    const access = screen.getByRole('region', { name: 'Access and retention' })
    expect([...access.querySelectorAll('dt')].map((dt) => dt.textContent)).toEqual([
      'Listening on',
      'Reach from elsewhere',
      'Actions that need a seal',
      'Ledger kept for',
      'Audit log kept for',
      'Policies after a restart',
    ])
    expect(within(access).getByText('127.0.0.1:7070')).toHaveClass('font-mono')
    const redact = screen.getByRole('checkbox', { name: /^Redact secrets in arguments before anything leaves this host/ })
    expect(redact).toBeChecked()
    await userEvent.click(redact)
    expect(redact).toBeChecked()
    expect(screen.getByText('Not available yet')).toHaveAttribute('aria-live', 'polite')
  })

  it('prints hostile or unknown words as text', async () => {
    const client = createFixtureClient()
    const link = SETTINGS.links[0]!
    vi.spyOn(client.settings, 'read').mockResolvedValue({
      ...SETTINGS,
      links: [{ ...link, address: '<script>alert(1)</script>​', state: 'hasOwnProperty', tone: 'calm' as never }],
    })
    await open(client)
    expect(within(links()).getByText('<script>alert(1)</script>⟨U+200B⟩')).toBeInTheDocument()
    expect(within(links()).getByText('hasOwnProperty')).toHaveAttribute('data-tone', 'muted')
    expect(within(links()).getByText('hasOwnProperty')).toHaveClass('text-ink-muted')
    expect(document.querySelector('main script')).toBeNull()
  })

  it('says what it reads, and a failure it can retry', async () => {
    const client = createFixtureClient()
    const read = vi.spyOn(client.settings, 'read').mockRejectedValue(new Error('down'))
    await renderAt('/settings', client)
    expect(screen.getByText('Reading the settings')).toHaveAttribute('role', 'status')
    expect(await screen.findByRole('alert', {}, { timeout: 5000 })).toHaveTextContent('Ometsuke did not answer. Try again.')
    read.mockResolvedValue(SETTINGS)
    await userEvent.click(screen.getByRole('button', { name: 'Try again' }))
    await screen.findByRole('region', { name: 'Judgment' })
  })

  it('says it is not available yet without the settings backend', async () => {
    await renderAt('/settings', { ...createFixtureClient(), settings: createUnavailable<SettingsApi>('settings', NOT_CONNECTED) })
    expect(await screen.findByRole('heading', { name: NOT_CONNECTED.heading })).toBeInTheDocument()
    expect(screen.getByRole('heading', { level: 1, name: 'Settings' })).toBeInTheDocument()
  })
})
