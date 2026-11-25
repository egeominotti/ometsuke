import { act, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { type ConsoleClient, NotAvailableError, type StreamHandlers } from '@/api/client'
import type { AgentApi } from '@/api/pending/agent'
import { makeEntry, NOT_CONNECTED } from '@/api/testkit'
import { createUnavailable } from '@/api/unavailable'
import { createFixtureClient } from '@/fixtures/client'
import { renderAt, withInstruments } from '@/test/render'

const HINT = 'The socket has no sign-in of its own. Whoever can open it can change kernel policy, so Ometsuke stays on this host.'
const ALERT = 'Connecting to an agent is not available in this release. Start Ometsuke with a recording to replay.'

/** A fixture client whose ledger is empty and whose stream a test drives. */
function emptyLedger(): { client: ConsoleClient; handlers: () => StreamHandlers[] } {
  const client = createFixtureClient()
  const open: StreamHandlers[] = []
  client.ledger.entries = () => Promise.resolve({ entries: [], next: null })
  client.ledger.stream = (h) => {
    open.push(h)
    return { close: () => open.splice(open.indexOf(h), 1) }
  }
  return { client, handlers: () => open }
}

describe('the first run', () => {
  it('draws its own header, the picture and the form', async () => {
    await renderAt('/first-run', emptyLedger().client)
    expect(screen.getByRole('img', { name: 'ometsuke' })).toBeInTheDocument()
    expect(screen.getByText('no agent connected')).toHaveClass('text-warning')
    expect(screen.getByRole('img', { name: 'The Ometsuke inspector standing in front of the moon' })).toBeInTheDocument()
    expect(screen.getByRole('heading', { level: 1, name: 'No kernel to watch yet' })).toBeInTheDocument()
    expect(screen.getByRole('textbox', { name: 'Tetragon socket' })).toHaveValue('unix:///var/run/tetragon/tetragon.sock')
    expect(screen.getByRole('button', { name: 'Connect' })).toHaveAttribute('type', 'submit')
    expect(screen.getByRole('link', { name: 'Replay a recorded ledger instead' })).toHaveAttribute('href', '/settings')
    expect(screen.queryByRole('navigation', { name: 'Main' })).toBeNull()
    expect(document.title).toBe('First run · Ometsuke')
  })

  it('says connecting is not available, keeping what was typed', async () => {
    const client = { ...emptyLedger().client, agent: createUnavailable<AgentApi>('agent', NOT_CONNECTED) }
    await renderAt('/first-run', client)
    const field = screen.getByRole('textbox', { name: 'Tetragon socket' })
    await userEvent.clear(field)
    await userEvent.type(field, 'unix:///run/tetragon.sock')
    await userEvent.click(screen.getByRole('button', { name: 'Connect' }))
    expect(await screen.findByRole('alert')).toHaveTextContent(ALERT)
    expect(screen.getByRole('alert')).toHaveClass('text-warning')
    expect(field).toHaveValue('unix:///run/tetragon.sock')
  })

  it('passes the socket to the agent', async () => {
    const { client } = emptyLedger()
    const asked: string[] = []
    client.agent.connect = (socket) => {
      asked.push(socket)
      return Promise.resolve()
    }
    await renderAt('/first-run', client)
    await userEvent.click(screen.getByRole('button', { name: 'Connect' }))
    expect(asked).toEqual(['unix:///var/run/tetragon/tetragon.sock'])
    expect(screen.queryByRole('alert')).toBeNull()
  })

  it('goes to the overview when the stream delivers an entry, and not because a list is empty', async () => {
    const { client, handlers } = emptyLedger()
    const rendered = await renderAt('/first-run', client)
    await waitFor(() => expect(handlers()).toHaveLength(1))
    expect(rendered.location().pathname).toBe('/first-run')
    act(() => handlers()[0]!.onEntry(makeEntry('first', { node: 'lab-vm-01' })))
    await waitFor(() => expect(rendered.location().pathname).toBe('/'))
    expect(screen.getByRole('heading', { level: 1, name: 'Overview' })).toBeInTheDocument()
  })

  it('goes to the overview when opened by its address on a ledger with entries', async () => {
    const rendered = await renderAt('/first-run', createFixtureClient())
    await waitFor(() => expect(rendered.location().pathname).toBe('/'))
    expect(screen.getByRole('heading', { level: 1, name: 'Overview' })).toBeInTheDocument()
  })

  it('stays while the ledger is empty', async () => {
    const { client, handlers } = emptyLedger()
    const rendered = await renderAt('/first-run', client)
    await waitFor(() => expect(handlers()).toHaveLength(1))
    await new Promise((resolve) => setTimeout(resolve, 50))
    expect(rendered.location().pathname).toBe('/first-run')
  })

  it('ties the field to its hint and its refusal, and is busy while connecting', async () => {
    const { client } = emptyLedger()
    let refuse: (reason: unknown) => void = () => {}
    client.agent.connect = () => new Promise<void>((_, reject) => (refuse = reject))
    await renderAt('/first-run', client)
    const field = screen.getByRole('textbox', { name: 'Tetragon socket' })
    expect(field).toHaveAccessibleDescription(HINT)
    const connect = screen.getByRole('button', { name: 'Connect' })
    const asked = vi.spyOn(client.agent, 'connect')
    await userEvent.click(connect)
    // Busy, it keeps the focus and does nothing (aria-disabled, not disabled).
    expect(connect).toHaveAttribute('aria-disabled', 'true')
    expect(connect).not.toBeDisabled()
    expect(connect).toHaveFocus()
    expect(connect).toHaveAttribute('aria-busy', 'true')
    await userEvent.click(connect)
    expect(asked).toHaveBeenCalledOnce()
    act(() => refuse(new NotAvailableError('agent', NOT_CONNECTED)))
    await screen.findByRole('alert')
    expect(connect).not.toHaveAttribute('aria-disabled')
    expect(connect).not.toHaveAttribute('aria-busy')
    expect(field).toHaveAccessibleDescription(`${HINT} ${ALERT}`)
  })

  it('opens from the overview when the ledger is empty', async () => {
    const { client } = emptyLedger()
    const rendered = await renderAt('/', client)
    await waitFor(() => expect(rendered.location().pathname).toBe('/first-run'))
    expect(screen.getByRole('heading', { level: 1, name: 'No kernel to watch yet' })).toBeInTheDocument()
  })

  it('asks for the newest entry once for the top bar and the overview', async () => {
    const client = withInstruments(createFixtureClient(), {})
    const entries = vi.spyOn(client.ledger, 'entries')
    await renderAt('/', client)
    await screen.findByRole('table', { name: 'Latest entries' })
    expect(entries.mock.calls.filter(([q]) => q.limit === 1)).toHaveLength(1)
    expect(screen.getByRole('banner')).toHaveTextContent('lab-vm-01')
  })

  it('stays away while the ledger has entries', async () => {
    const rendered = await renderAt('/', createFixtureClient())
    await screen.findByRole('table', { name: 'Latest entries' })
    expect(rendered.location().pathname).toBe('/')
  })

  it('does not open from another page, even with an empty ledger', async () => {
    const { client } = emptyLedger()
    const rendered = await renderAt('/events', client)
    expect(await screen.findAllByText(/^No entries yet/)).not.toHaveLength(0)
    expect(rendered.location().pathname).toBe('/events')
  })
})
