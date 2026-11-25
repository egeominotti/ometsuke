import { screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import type { ConsoleClient } from '@/api/client'
import type { DeskApi } from '@/api/pending/desk'
import { createUnavailable } from '@/api/unavailable'
import { createFixtureClient } from '@/fixtures/client'
import { renderAt } from '@/test/render'

const GAUGE = '0.94 on a scale from 0 to 1. Below 0.15 is no, above 0.85 is yes, between them is uncertain.'
const REASON = 'Unknown binary fetched and run from /tmp, calling the address it came from.'
const NO_REASON = 'Give a reason: it is kept in the audit log.'

/** Opens case 0142 and waits until it is drawn. */
async function openCase(client: ConsoleClient = createFixtureClient()) {
  const rendered = await renderAt('/decisions/0142', client)
  await screen.findByRole('img', { name: GAUGE })
  return rendered
}

const evidence = () => screen.getByRole('table', { name: 'Evidence' })
const reason = () => screen.getByRole('textbox', { name: 'Reason, kept in the audit log' })

describe('one case', () => {
  it('names the case, its status and where it belongs', async () => {
    await openCase()
    expect(screen.getByRole('heading', { level: 1, name: 'Case 0142' })).toBeInTheDocument()
    expect(screen.getByText('Waiting for your seal')).toHaveAttribute('data-tone', 'warning')
    expect(screen.getByRole('link', { name: 'Decisions' })).toHaveAttribute('href', '/decisions')
    expect(screen.getByText('opened 14:02:11.482Z, container checkout-api on lab-vm-01')).toBeInTheDocument()
    expect(screen.getByRole('heading', { level: 2, name: 'A downloaded binary was executed and called out' })).toBeInTheDocument()
    expect(document.title).toBe('Case 0142 · Ometsuke')
  })

  it('draws the route: two answers, the judged step with its gauge and the proposed action', async () => {
    await openCase()
    const route = screen.getByRole('region', { name: 'Route' })
    expect(within(route).getByText('No')).toHaveClass('text-metric')
    expect(within(route).getByText('Yes')).toBeInTheDocument()
    expect(within(route).getByText('Judged by jev 1.13.0')).toBeInTheDocument()
    expect(within(route).getAllByText('0.94')[0]).toHaveClass('text-metric')
    expect(within(route).getByRole('img', { name: GAUGE })).toBeInTheDocument()
    expect(within(route).getByText('checkout-api 9c41d07be2a1')).toHaveClass('font-mono')
    expect(route.querySelectorAll('[data-mark="question"]')).toHaveLength(3)
    expect(route.querySelectorAll('[data-mark="action"]')).toHaveLength(1)
    expect(within(route).getByRole('link', { name: 'Graph exec-in-container, revision 7' })).toHaveAttribute('href', '/graphs')
  })

  it('points the explanation at the five entries it rests on', async () => {
    await openCase()
    const refs = screen.getAllByRole('link', { name: /^Entry \d$/ })
    expect(refs.map((r) => r.getAttribute('aria-label'))).toEqual(['Entry 1', 'Entry 2', 'Entry 3', 'Entry 4', 'Entry 5'])
    for (const ref of refs) expect(ref).toHaveAttribute('href', '#entries')
    expect(document.getElementById('entries')).toHaveAttribute('aria-label', 'Evidence')
    expect(screen.getByRole('link', { name: 'tmp-binary-connect' })).toHaveAttribute('href', '/policies/tmp-binary-connect')
    expect(screen.getByText('0.94', { selector: 'span' })).toHaveClass('text-metric')
  })

  it('lists the evidence numbered 1 to 5 and says how much of it backs the explanation', async () => {
    await openCase()
    const rows = within(evidence()).getAllByRole('row')
    expect(rows.map((r) => r.firstElementChild?.textContent)).toEqual(['1', '2', '3', '4', '5'])
    expect(within(rows[4] as HTMLElement).getByText('tcp_connect 203.0.113.7:4444')).toBeInTheDocument()
    expect(within(rows[4] as HTMLElement).getByText('14:02:11.482Z')).toBeInTheDocument()
    expect(within(rows[0] as HTMLElement).getByText('52699')).toBeInTheDocument()
    expect(screen.getByText('4 of 4 claims are backed by an entry')).toHaveClass('text-success')
  })

  it('does not seal without a reason: it says why and moves to the reason', async () => {
    const client = createFixtureClient()
    const seal = vi.spyOn(client.desk, 'seal')
    await openCase(client)
    await userEvent.clear(reason())
    await userEvent.click(screen.getByRole('button', { name: 'Approve and isolate' }))
    expect(screen.getByRole('alert')).toHaveTextContent(NO_REASON)
    expect(reason()).toHaveFocus()
    await userEvent.type(reason(), '   ')
    await userEvent.click(screen.getByRole('button', { name: 'Reject' }))
    expect(seal).not.toHaveBeenCalled()
  })

  it('approves with the reason given and opens the audit log', async () => {
    const client = createFixtureClient()
    const seal = vi.spyOn(client.desk, 'seal')
    const rendered = await openCase(client)
    expect(reason()).toHaveValue(REASON)
    await userEvent.click(screen.getByRole('button', { name: 'Approve and isolate' }))
    expect(seal).toHaveBeenCalledExactlyOnceWith('0142', 'approved', REASON)
    await waitFor(() => expect(rendered.location().pathname).toBe('/audit'))
  })

  it('rejects with the reason given', async () => {
    const client = createFixtureClient()
    const seal = vi.spyOn(client.desk, 'seal')
    const rendered = await openCase(client)
    await userEvent.clear(reason())
    await userEvent.type(reason(), 'Known job.')
    await userEvent.click(screen.getByRole('button', { name: 'Reject' }))
    expect(seal).toHaveBeenCalledExactlyOnceWith('0142', 'rejected', 'Known job.')
    await waitFor(() => expect(rendered.location().pathname).toBe('/audit'))
  })

  it('stays on the case and says so when the seal is not recorded', async () => {
    const client = createFixtureClient()
    vi.spyOn(client.desk, 'seal').mockRejectedValue(new Error('down'))
    const rendered = await openCase(client)
    await userEvent.click(screen.getByRole('button', { name: 'Approve and isolate' }))
    expect(await screen.findByRole('alert')).toHaveTextContent('Ometsuke did not answer. Try again.')
    expect(rendered.location().pathname).toBe('/decisions/0142')
  })

  it('asks the language model and adds its answer above the note', async () => {
    const client = createFixtureClient()
    const ask = vi.spyOn(client.desk, 'ask')
    await openCase(client)
    const panel = screen.getByRole('textbox', { name: 'Ask the language model about this case' }).closest('div[class*="flex-col"]') as HTMLElement
    expect(within(panel).getByText('Where did x.sh come from?')).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Ask' }))
    expect(ask).toHaveBeenCalledExactlyOnceWith('0142', 'Did anything else run from /tmp in this container today?')
    const answer = await within(panel).findByText(/No other program was started from \/tmp/)
    const note = within(panel).getByText(/It answers only from the ledger of this host/)
    expect(answer.compareDocumentPosition(note) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy()
    expect(within(panel).getAllByText('Did anything else run from /tmp in this container today?', { selector: 'span' })).toHaveLength(1)
    expect(screen.getByRole('textbox', { name: 'Ask the language model about this case' })).toHaveValue('')
  })

  it('keeps the question and says so when the model does not answer', async () => {
    const client = createFixtureClient()
    vi.spyOn(client.desk, 'ask').mockRejectedValue(new Error('down'))
    await openCase(client)
    await userEvent.click(screen.getByRole('button', { name: 'Ask' }))
    expect(await screen.findByRole('alert')).toHaveTextContent('Ometsuke did not answer. Try again.')
    expect(screen.getByRole('textbox', { name: 'Ask the language model about this case' })).toHaveValue(
      'Did anything else run from /tmp in this container today?',
    )
  })

  it('does not ask an empty question', async () => {
    const client = createFixtureClient()
    const ask = vi.spyOn(client.desk, 'ask')
    await openCase(client)
    const field = screen.getByRole('textbox', { name: 'Ask the language model about this case' })
    await userEvent.clear(field)
    await userEvent.click(screen.getByRole('button', { name: 'Ask' }))
    expect(ask).not.toHaveBeenCalled()
    expect(field).toHaveFocus()
  })

  it('says what it reads while the case is on its way', async () => {
    const client = createFixtureClient()
    vi.spyOn(client.desk, 'case').mockReturnValue(new Promise(() => undefined))
    await renderAt('/decisions/0142', client)
    expect(await screen.findByText('Reading the case')).toHaveAttribute('role', 'status')
    expect(screen.getByRole('heading', { level: 1, name: 'Case 0142' })).toBeInTheDocument()
  })

  it('says a case that does not exist was not found', async () => {
    await renderAt('/decisions/0999', createFixtureClient())
    expect(await screen.findByRole('alert')).toHaveTextContent('Not found')
    expect(screen.getByRole('heading', { level: 1, name: 'Case 0999' })).toBeInTheDocument()
  })

  it('is not available without the decisions backend', async () => {
    const client: ConsoleClient = { ...createFixtureClient(), desk: createUnavailable<DeskApi>('decisions') }
    await renderAt('/decisions/0142', client)
    expect(await screen.findByRole('heading', { name: 'No cases yet' })).toBeInTheDocument()
    expect(screen.getByRole('heading', { level: 1, name: 'Case 0142' })).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Approve and isolate' })).toBeNull()
  })
})
