import { screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import type { ConsoleClient } from '@/api/client'
import type { AuditApi } from '@/api/pending/audit'
import { NOT_CONNECTED } from '@/api/testkit'
import { createUnavailable } from '@/api/unavailable'
import { AUDIT } from '@/fixtures/audit'
import { createFixtureClient } from '@/fixtures/client'
import { renderAt } from '@/test/render'

const table = () => screen.getByRole('table', { name: 'Audit log' })
/** The rows of the table below its header. */
const rows = () => within(table()).getAllByRole('row').slice(1)
const cell = (row: HTMLElement | undefined, n: number) => within(row as HTMLElement).getAllByRole('cell')[n]

async function open(client: ConsoleClient = createFixtureClient()) {
  await renderAt('/audit', client)
  await screen.findByRole('table', { name: 'Audit log' })
}

describe('Audit log', () => {
  it('lists the nine entries in the order the API sent them, by the day and second', async () => {
    await open()
    expect(screen.getByRole('heading', { level: 1, name: 'Audit log' })).toBeInTheDocument()
    expect(document.title).toBe('Audit log · Ometsuke')
    expect(screen.getByText('Review case decisions and policy changes, newest first. Each entry records who acted, what changed and the reason given.')).toBeInTheDocument()
    expect(within(table()).getAllByRole('columnheader').map((h) => h.textContent)).toEqual([
      'When, UTC',
      'Seal',
      'What changed',
      'Reason given',
      'By',
    ])
    expect(rows().map((r) => cell(r, 0)?.textContent)).toEqual([
      '25 Nov 14:02:11Z',
      '25 Nov 06:12:41Z',
      '24 Nov 22:18:05Z',
      '24 Nov 16:02:47Z',
      // The page does not sort: the API put this one after 16:02:47.
      '24 Nov 16:05:10Z',
      '23 Nov 09:40:22Z',
      '21 Nov 08:15:00Z',
      '18 Nov 10:31:09Z',
      '17 Nov 17:44:36Z',
    ])
  })

  it('seals what a person decided, and marks what Ometsuke did by itself', async () => {
    await open()
    const seals = rows().map((r) => within(r).getByRole('img'))
    expect(seals.map((s) => s.getAttribute('aria-label'))).toEqual([
      'Done by Ometsuke',
      'Done by Ometsuke',
      'Approved',
      'Rejected',
      'Done by Ometsuke',
      'Approved',
      'Approved',
      'Approved',
      'Rejected',
    ])
    for (const seal of seals) {
      expect(seal).toHaveAttribute('data-size', '30')
      expect(seal).toHaveClass('text-[15px]')
    }
    const third = rows()[2]
    expect(within(third as HTMLElement).getByText('Isolated a container')).toHaveClass('font-semibold')
    expect(within(third as HTMLElement).getByText('payments-db 71e0c3aa90f2')).toHaveClass('font-mono', 'text-ellipsis')
    expect(cell(third, 3)).toHaveTextContent('Not expected in a database container.')
    expect(cell(third, 4)).toHaveTextContent('Operator')
    expect(cell(rows()[8], 4)).toHaveTextContent('Night shift')
  })

  it('explains the seals below the table', async () => {
    await open()
    const legend = screen.getByText(/approved by a person/)
    expect(legend.textContent).toBe(
      '✓ approved by a person, × rejected by a person. A dashed square is something Ometsuke did by itself, which never includes killing, isolating or enforcing.',
    )
    expect(within(legend).getByText('✓')).toHaveAttribute('aria-hidden', 'true')
    expect(within(legend).getByText('×')).toHaveAttribute('aria-hidden', 'true')
  })

  it('offers no way to change an entry, and the export as a download of the server\'s path', async () => {
    await open()
    expect(within(screen.getByRole('main')).queryAllByRole('button')).toEqual([])
    expect(within(table()).queryByRole('textbox')).toBeNull()
    expect(screen.getByRole('region', { name: 'Audit entries' })).toHaveAttribute('tabindex', '0')
    const exported = screen.getByRole('link', { name: 'Export as JSON lines' })
    expect(exported).toHaveAttribute('href', '/api/v1/audit/export')
    expect(exported).toHaveAttribute('download')
    expect(exported).toHaveAttribute('data-variant', 'outline')
    expect(exported).toHaveClass('font-semibold', 'px-[14px]', 'h-[32px]')
  })

  it('links the export to the path its API names', async () => {
    const client = createFixtureClient()
    vi.spyOn(client.audit, 'exportTo').mockReturnValue('/api/v1/audit/export?from=test')
    await open(client)
    expect(screen.getByRole('link', { name: 'Export as JSON lines' })).toHaveAttribute('href', '/api/v1/audit/export?from=test')
  })

  it('prints hostile or unknown words as text', async () => {
    const client = createFixtureClient()
    const base = AUDIT.rows[0]!
    vi.spyOn(client.audit, 'entries').mockResolvedValue({
      rows: [{ ...base, at: 'not a time', verdict: 'constructor' as never, what: '<img src=x>', target: 'a\nb' }],
    })
    await open(client)
    const row = rows()[0] as HTMLElement
    expect(cell(row, 0)).toHaveTextContent('not a time')
    expect(within(row).queryByRole('img')).toBeNull()
    expect(cell(row, 1)).toHaveTextContent('constructor')
    expect(within(row).getByText('<img src=x>')).toBeInTheDocument()
    expect(within(row).getByText('a\\nb')).toBeInTheDocument()
    expect(document.querySelector('main img')).toBeNull()
  })

  it('says when nothing has been sealed or changed', async () => {
    const client = createFixtureClient()
    vi.spyOn(client.audit, 'entries').mockResolvedValue({ rows: [] })
    await renderAt('/audit', client)
    expect(await screen.findByText('Nothing has been sealed or changed yet.')).toBeInTheDocument()
    expect(screen.queryByRole('table')).toBeNull()
    expect(screen.queryByRole('link', { name: 'Export as JSON lines' })).toBeNull()
  })

  it('says what it reads, and a failure it can retry', async () => {
    const client = createFixtureClient()
    const entries = vi.spyOn(client.audit, 'entries').mockRejectedValue(new Error('down'))
    await renderAt('/audit', client)
    expect(screen.getByText('Reading the audit log')).toHaveAttribute('role', 'status')
    expect(await screen.findByRole('alert', {}, { timeout: 5000 })).toHaveTextContent('Ometsuke did not answer. Try again.')
    entries.mockResolvedValue(AUDIT)
    await userEvent.click(screen.getByRole('button', { name: 'Try again' }))
    await screen.findByRole('table', { name: 'Audit log' })
  })

  it('says it is not available yet without the audit backend', async () => {
    await renderAt('/audit', { ...createFixtureClient(), audit: createUnavailable<AuditApi>('audit', NOT_CONNECTED) })
    expect(await screen.findByRole('heading', { name: NOT_CONNECTED.heading })).toBeInTheDocument()
    expect(screen.getByRole('heading', { level: 1, name: 'Audit log' })).toBeInTheDocument()
    expect(screen.queryByRole('link', { name: 'Export as JSON lines' })).toBeNull()
  })
})
