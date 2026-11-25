import { screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import type { ConsoleClient } from '@/api/client'
import type { HealthApi } from '@/api/pending/health'
import { NOT_CONNECTED } from '@/api/testkit'
import { createUnavailable } from '@/api/unavailable'
import { createFixtureClient } from '@/fixtures/client'
import { HEALTH } from '@/fixtures/health'
import { renderAt } from '@/test/render'

const SUMMARY =
  'Tetragon is connected and keeping up. 3 events were lost at 13:41, when the kernel buffer filled for a moment. What you see for that minute is incomplete.'

const table = () => screen.getByRole('table', { name: 'Loss by stage' })
/** The rows of the table below its header, which only readers of the table hear. */
const stages = () => within(table()).getAllByRole('row').slice(1)

async function open(client: ConsoleClient = createFixtureClient()) {
  await renderAt('/health', client)
  await screen.findByRole('table', { name: 'Loss by stage' })
}

describe('Health', () => {
  it('says how Tetragon is keeping up, the loss in its tone', async () => {
    await open()
    expect(screen.getByRole('heading', { level: 1, name: 'Health' })).toBeInTheDocument()
    expect(screen.getByText(/^Tetragon is connected/).textContent).toBe(SUMMARY)
    expect(screen.getByText('3 events were lost at 13:41')).toHaveClass('text-warning')
    expect(document.title).toBe('Health · Ometsuke')
  })

  it('lists the five stages in order, each with its loss in its tone', async () => {
    await open()
    expect(screen.getByRole('heading', { level: 2, name: 'Where an event can be lost on its way here' })).toBeInTheDocument()
    // The rail is hidden, so the stage is the first cell a reader meets.
    expect(stages().map((r) => within(r).getAllByRole('cell')[0]?.textContent)).toEqual([
      'Kernel ring buffer',
      'Agent queue',
      'Missing process data',
      'Stream to Ometsuke',
      'Ometsuke ledger',
    ])
    const header = within(table()).getAllByRole('row')[0] as HTMLElement
    expect(header).toHaveClass('sr-only')
    expect(within(header).getAllByRole('columnheader').map((h) => h.textContent)).toEqual(['Stage', 'What happens there', 'Load', 'Lost'])
    expect(screen.getByRole('region', { name: 'Table of loss by stage' })).toHaveAttribute('tabindex', '0')
    const first = stages()[0] as HTMLElement
    const cells = within(first).getAllByRole('cell', { hidden: true })
    expect(cells[0]).toHaveAttribute('aria-hidden', 'true')
    expect(cells[0]?.querySelector('[data-shape="diamond"]')).toHaveAttribute('data-tone', 'warning')
    expect(within(first).getByText('3 at 13:41')).toHaveClass('text-warning')
    expect(within(first).getByText('64 KiB per CPU, 4 CPUs')).toHaveClass('font-mono')
    expect(within(stages()[1] as HTMLElement).getByText('0')).toHaveClass('text-success')
  })

  it('says what the kernel can do, six probes with their states', async () => {
    await open()
    const kernel = screen.getByRole('region', { name: 'Kernel' })
    expect(within(kernel).getByText('Linux 6.8.0, arm64, BTF present')).toBeInTheDocument()
    const states = [...kernel.querySelectorAll('[data-tone]')].filter((el) => el.getAttribute('aria-hidden') !== 'true')
    expect(states.map((s) => s.textContent)).toEqual(['available', 'available', 'missing', 'off', 'available', 'available'])
    expect(states.map((s) => s.getAttribute('data-tone'))).toEqual(['success', 'success', 'danger', 'warning', 'success', 'success'])
    expect(within(kernel).getByText('Refuse a system call')).toBeInTheDocument()
    expect(within(kernel).getByText('add bpf to lsm= at boot to enable')).toHaveClass('text-ink-muted')
  })

  it('describes the agent in seven rows and warns about its socket', async () => {
    await open()
    const agent = screen.getByRole('region', { name: 'Agent' })
    const terms = [...agent.querySelectorAll('dt')].map((dt) => dt.textContent)
    expect(terms).toEqual([
      'Version',
      'Socket',
      'Connected since',
      'Process cache',
      'Parents not found',
      'Ancestors',
      'Policies kept by',
    ])
    expect(within(agent).getByText('unix:///var/run/tetragon/tetragon.sock')).toHaveClass('font-mono')
    expect(within(agent).getByText('On for exec and policy events')).not.toHaveClass('font-mono')
    expect(within(agent).getByText('Anyone who can open this socket can change kernel policy')).toHaveClass('text-warning')
    expect(within(agent).getByText('Tetragon does not ask who is calling. Ometsuke listens on 127.0.0.1 only for the same reason.')).toBeInTheDocument()
  })

  it('leaves out when it connected until it first did', async () => {
    const client = createFixtureClient()
    const { connectedSince, ...agent } = HEALTH.agent
    void connectedSince
    vi.spyOn(client.health, 'report').mockResolvedValue({ ...HEALTH, agent })
    await open(client)
    const terms = [...screen.getByRole('region', { name: 'Agent' }).querySelectorAll('dt')].map((dt) => dt.textContent)
    expect(terms).not.toContain('Connected since')
    expect(terms.slice(0, 2)).toEqual(['Version', 'Socket'])
  })

  it('formats the counts and times the API sends, in UTC', async () => {
    const client = createFixtureClient()
    const stage = HEALTH.stages[0]!
    vi.spyOn(client.health, 'report').mockResolvedValue({
      ...HEALTH,
      summary: [{ at: '2026-11-25T23:05:30-02:00', text: 'Lost at {at}', tone: 'danger' }],
      stages: [{ ...stage, lost: { count: 12480, at: '2026-11-26T01:07:59.999Z' } }, { ...stage, lost: { count: 0, at: null } }],
      agent: { ...HEALTH.agent, connectedSince: '2026-11-24T23:59:59.5-01:00', socket: 'unix:///run/t\u202e.sock' },
    })
    await open(client)
    expect(screen.getByText('Lost at 01:05')).toHaveAttribute('data-tone', 'danger')
    expect(stages().map((r) => within(r).getAllByRole('cell')[3]?.textContent)).toEqual(['12,480 at 01:07', '0'])
    const agent = screen.getByRole('region', { name: 'Agent' })
    expect(within(agent).getByText('25 Nov 00:59:59Z')).toHaveClass('font-mono')
    expect(within(agent).getByText('unix:///run/t⟨U+202E⟩.sock')).toBeInTheDocument()
  })

  it('prints hostile or unknown words as text', async () => {
    const client = createFixtureClient()
    const stage = HEALTH.stages[0]!
    const probe = HEALTH.kernel.probes[0]!
    vi.spyOn(client.health, 'report').mockResolvedValue({
      ...HEALTH,
      stages: [{ ...stage, stage: '<img src=x>‮', tone: 'constructor' as never }],
      kernel: { ...HEALTH.kernel, probes: [{ ...probe, state: 'toString', tone: 'calm' as never }] },
    })
    await open(client)
    const row = stages()[0] as HTMLElement
    expect(within(row).getByText('<img src=x>⟨U+202E⟩')).toBeInTheDocument()
    expect(within(row).getByText('3 at 13:41')).toHaveClass('text-ink-muted')
    expect(row.querySelector('[data-shape="diamond"]')).toHaveAttribute('data-tone', 'neutral')
    expect(screen.getByText('toString')).toHaveAttribute('data-tone', 'muted')
    expect(document.querySelector('main img')).toBeNull()
  })

  it('says what it reads, and a failure it can retry', async () => {
    const client = createFixtureClient()
    const report = vi.spyOn(client.health, 'report').mockRejectedValue(new Error('down'))
    await renderAt('/health', client)
    expect(screen.getByText('Reading the health')).toHaveAttribute('role', 'status')
    expect(await screen.findByRole('alert', {}, { timeout: 5000 })).toHaveTextContent('Ometsuke did not answer. Try again.')
    report.mockResolvedValue(HEALTH)
    await userEvent.click(screen.getByRole('button', { name: 'Try again' }))
    await screen.findByRole('table', { name: 'Loss by stage' })
  })

  it('says it is not available yet without the health backend', async () => {
    await renderAt('/health', { ...createFixtureClient(), health: createUnavailable<HealthApi>('health', NOT_CONNECTED) })
    expect(await screen.findByRole('heading', { name: NOT_CONNECTED.heading })).toBeInTheDocument()
    expect(screen.getByRole('heading', { level: 1, name: 'Health' })).toBeInTheDocument()
    expect(screen.queryByText('Kernel ring buffer')).toBeNull()
  })
})
