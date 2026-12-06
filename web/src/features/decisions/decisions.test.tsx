import { screen, within } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import type { ConsoleClient } from '@/api/client'
import type { DecisionsView, DeskApi, WaitingCase } from '@/api/pending/desk'
import { NOT_CONNECTED } from '@/api/testkit'
import { createUnavailable } from '@/api/unavailable'
import { createFixtureClient } from '@/fixtures/client'
import { WAITING } from '@/fixtures/desk-cases'
import { renderAt } from '@/test/render'

const SUMMARY =
  'Two cases are awaiting review. In the last 7 days, 212 events reached a graph: 201 were closed by the graph alone and 11 came to a person.'

function withList(client: ConsoleClient, list: () => Promise<DecisionsView>): ConsoleClient {
  return { ...client, desk: { ...client.desk, list } }
}

const waiting = () => screen.getByRole('region', { name: 'Waiting' })
const sealedTable = () => screen.getByRole('table', { name: 'Sealed cases' })

describe('the Decisions screen', () => {
  it('says how many cases wait and how many reached a graph (Decisions:30)', async () => {
    await renderAt('/decisions', createFixtureClient())
    const summary = await screen.findByText(SUMMARY)
    expect(summary.tagName).toBe('P')
    expect(summary.childNodes).toHaveLength(1)
    expect(screen.getByRole('heading', { level: 1, name: 'Decisions' })).toBeInTheDocument()
    expect(document.title).toBe('Decisions · Ometsuke')
  })

  it('lists the waiting cases with their time, owed seal and route confidence', async () => {
    await renderAt('/decisions', createFixtureClient())
    await screen.findByText(SUMMARY)
    const cases = within(waiting()).getAllByRole('article')
    expect(cases).toHaveLength(2)
    const [first, second] = cases as [HTMLElement, HTMLElement]
    expect(within(first).getByText('Case 0142')).toBeInTheDocument()
    expect(within(first).getByText('14:02:11Z')).toBeInTheDocument()
    expect(within(first).getByText('critical')).toHaveAttribute('data-filled', 'true')
    expect(within(first).getByText('0.94')).toHaveClass('font-mono')
    expect(within(first).getByText('0.94').parentElement?.firstChild?.textContent).toBe('route confidence ')
    expect(within(second).getByText('0.52, uncertain')).toBeInTheDocument()
    expect(within(second).getByText('14:00:37Z')).toBeInTheDocument()
    expect(first.querySelector('[data-verdict="owed"]')).toHaveAttribute('data-size', '48')
    expect(within(first).getByRole('link', { name: 'Read the case' })).toHaveAttribute('href', '/decisions/0142')
    expect(within(second).getByRole('link', { name: 'Read the case' })).toHaveAttribute('href', '/decisions/0141')
  })

  it('lists six sealed cases, three approved and three rejected, with the day and minute', async () => {
    await renderAt('/decisions', createFixtureClient())
    await screen.findByText(SUMMARY)
    const rows = within(sealedTable()).getAllByRole('row')
    expect(rows).toHaveLength(6)
    expect(within(sealedTable()).getAllByRole('img', { name: 'Approved' })).toHaveLength(3)
    expect(screen.getByRole('region', { name: 'Table of sealed cases' })).toHaveAttribute('tabindex', '0')
    expect(within(sealedTable()).getAllByRole('img', { name: 'Rejected' })).toHaveLength(3)
    for (const seal of within(sealedTable()).getAllByRole('img')) expect(seal).toHaveAttribute('data-size', '30')
    expect(within(rows[0] as HTMLElement).getByText('24 Nov 22:18Z')).toBeInTheDocument()
    expect(within(rows[0] as HTMLElement).getByText('Not expected in a database container.')).toBeInTheDocument()
    expect(within(rows[0] as HTMLElement).getByRole('link', { name: '0140' })).toHaveAttribute('href', '/decisions/0140')
    expect(within(rows[0] as HTMLElement).getByRole('link', { name: 'A package manager ran inside payments-db' })).toHaveAttribute(
      'href',
      '/decisions/0140',
    )
    expect(screen.getByRole('link', { name: 'Full audit log' })).toHaveAttribute('href', '/audit')
    const legend = screen.getByText(/The audit log records/)
    expect(within(legend).getByText('✓')).toHaveAttribute('aria-hidden', 'true')
    expect(within(legend).getByText('×')).toHaveAttribute('aria-hidden', 'true')
  })

  it('says so when nothing is waiting and nothing was sealed', async () => {
    const client = withList(createFixtureClient(), () => Promise.resolve({ summary: ['Nothing is waiting.'], waiting: [], sealed: [] }))
    await renderAt('/decisions', client)
    expect(await screen.findByText('No cases are awaiting review')).toHaveClass('font-display')
    expect(screen.getByText('No case was sealed in the last 7 days.')).toBeInTheDocument()
    expect(screen.queryByRole('table')).toBeNull()
  })

  it('says what it reads while the cases are on their way', async () => {
    await renderAt('/decisions', withList(createFixtureClient(), () => new Promise<DecisionsView>(() => undefined)))
    expect(await screen.findByText('Reading the cases')).toHaveAttribute('role', 'status')
    expect(screen.getByRole('heading', { level: 1, name: 'Decisions' })).toBeInTheDocument()
  })

  it('shows a failure with a way to try again', async () => {
    const client = withList(createFixtureClient(), () => Promise.reject(new Error('down')))
    await renderAt('/decisions', client)
    expect(await screen.findByRole('alert')).toHaveTextContent('Ometsuke did not answer. Try again.')
    expect(screen.getByRole('button', { name: 'Try again' })).toBeInTheDocument()
  })

  it('shows hostile text as text', async () => {
    const view: DecisionsView = {
      summary: ['<img src=x>'],
      waiting: [{ ...(WAITING[0] as WaitingCase), title: '<script>a</script>', command: 'sh\u202Eevil' }],
      sealed: [],
    }
    await renderAt('/decisions', withList(createFixtureClient(), () => Promise.resolve(view)))
    expect(await screen.findByText('<script>a</script>')).toBeInTheDocument()
    expect(screen.getByText('sh⟨U+202E⟩evil')).toBeInTheDocument()
    expect(document.querySelector('main img, main script')).toBeNull()
  })

  it('is not available without the decisions backend', async () => {
    const client: ConsoleClient = { ...createFixtureClient(), desk: createUnavailable<DeskApi>('decisions', NOT_CONNECTED) }
    await renderAt('/decisions', client)
    expect(await screen.findByRole('heading', { name: NOT_CONNECTED.heading })).toBeInTheDocument()
    expect(screen.getByRole('heading', { level: 1, name: 'Decisions' })).toBeInTheDocument()
    expect(screen.queryByText('Case 0142')).toBeNull()
  })
})
