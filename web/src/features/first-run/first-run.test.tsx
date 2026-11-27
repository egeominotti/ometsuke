import { act, cleanup, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { type ConsoleClient, MissingTokenError, NotAvailableError, ProblemError, type StreamHandlers } from '@/api/client'
import type { AgentApi } from '@/api/pending/agent'
import { makeEntry, NOT_CONNECTED } from '@/api/testkit'
import { createUnavailable } from '@/api/unavailable'
import { createFixtureClient } from '@/fixtures/client'
import { renderAt, withInstruments } from '@/test/render'

const HINT = 'The socket has no sign-in of its own. Whoever can open it can change kernel policy, so Ometsuke stays on this host.'
const ALERT = 'Not connected to Tetragon'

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
    expect(screen.getByRole('heading', { level: 1, name: 'Connect to Tetragon' })).toBeInTheDocument()
    expect(screen.getByRole('textbox', { name: 'Tetragon socket' })).toHaveValue('unix:///var/run/tetragon/tetragon.sock')
    expect(screen.getByRole('button', { name: 'Connect' })).toHaveAttribute('type', 'submit')
    expect(screen.getByRole('link', { name: 'Replay a recorded ledger instead' })).toHaveAttribute('href', '/first-run?guide=replay')
    await userEvent.click(screen.getByRole('link', { name: 'Replay a recorded ledger instead' }))
    expect(await screen.findByRole('heading', { name: 'Try the recorded ledger' })).toBeInTheDocument()
    expect(screen.getByText('ometsuke demo')).toBeVisible()
    expect(screen.queryByRole('navigation', { name: 'Main' })).toBeNull()
    expect(document.title).toBe('First run · Ometsuke')
  })

  it('says why it could not connect, and what to do, keeping what was typed', async () => {
    const { client } = emptyLedger()
    const denied = 'the account running Ometsuke may not open /run/tetragon.sock: add it to the socket\'s group, or run Ometsuke as root'
    client.agent.connect = () =>
      Promise.reject(new ProblemError({ status: 502, code: 'unavailable', title: 'Tetragon did not answer', detail: denied }))
    await renderAt('/first-run', client)
    const field = screen.getByRole('textbox', { name: 'Tetragon socket' })
    await userEvent.clear(field)
    await userEvent.type(field, 'unix:///run/tetragon.sock')
    await userEvent.click(screen.getByRole('button', { name: 'Connect' }))
    expect(await screen.findByRole('alert')).toHaveTextContent(`Tetragon did not answer: ${denied}`)
    expect(screen.getByRole('alert')).toHaveClass('text-warning')
    expect(field).toHaveValue('unix:///run/tetragon.sock')
  })

  it('says a replay cannot connect, and that a console without the link can change nothing', async () => {
    for (const [error, said] of [
      [new ProblemError({ status: 409, code: 'conflict', title: 'This instance replays a recording.' }), 'This instance replays a recording.'],
      [new MissingTokenError(), 'Open the operator link for this run. Ometsuke prints it to standard error by default. In file mode, read operator.url in the data directory.'],
      [
        new ProblemError({ status: 403, code: 'forbidden_token', title: 'Console token refused', detail: 'Open the link Ometsuke printed when it started.' }),
        'Open the operator link for this run. Ometsuke prints it to standard error by default. In file mode, read operator.url in the data directory.',
      ],
    ] as const) {
      const { client } = emptyLedger()
      client.agent.connect = () => Promise.reject(error)
      await renderAt('/first-run', client)
      await userEvent.click(screen.getByRole('button', { name: 'Connect' }))
      expect(await screen.findByRole('alert')).toHaveTextContent(said)
      expect(screen.getByRole('alert').textContent).toBe(said)
      cleanup()
    }
  })

  it('says an agent that is not there is not there', async () => {
    const client = { ...emptyLedger().client, agent: createUnavailable<AgentApi>('agent', NOT_CONNECTED) }
    await renderAt('/first-run', client)
    await userEvent.click(screen.getByRole('button', { name: 'Connect' }))
    expect(await screen.findByRole('alert')).toHaveTextContent(ALERT)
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

  it('replaces a pre-subscription read and keeps an arrival ahead of a late empty snapshot', async () => {
    const { client, handlers } = emptyLedger()
    const empty = { entries: [], next: null }
    let finish: () => void = () => undefined
    const pending = new Promise<typeof empty>((resolve) => { finish = () => resolve(empty) })
    const reads: AbortSignal[] = []
    client.ledger.entries = (query, signal) => {
      if (query.limit !== 1 || !signal) return Promise.resolve(empty)
      reads.push(signal)
      return pending
    }
    const rendered = await renderAt('/first-run', client)
    const stream = handlers()[0]!
    act(() => stream.onOpen())
    await waitFor(() => expect(reads).toHaveLength(2))
    expect(reads[0]?.aborted).toBe(true)
    act(() => stream.onOpen())
    await waitFor(() => expect(reads).toHaveLength(3))
    expect(reads[1]?.aborted).toBe(true)
    act(() => stream.onEntry(makeEntry('first')))
    await act(async () => {
      finish()
      await pending
    })
    expect(reads[2]?.aborted).toBe(true)
    await waitFor(() => expect(rendered.location().pathname).toBe('/'))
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
    expect(screen.getByRole('heading', { level: 1, name: 'Connect to Tetragon' })).toBeInTheDocument()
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
