import { act, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { LiveStatus, StreamHandlers } from '@/api/client'
import { createHttpAgent } from '@/api/http/agent'
import type { AgentApi } from '@/api/pending/agent'
import { NOT_CONNECTED } from '@/api/testkit'
import { createUnavailable } from '@/api/unavailable'
import { createFixtureClient } from '@/fixtures/client'
import { param, renderAt } from '@/test/render'

const EXPRESSION = "process.docker.startsWith('9c41') && process.in_init_tree"
const FILTER = 'Tetragon collection filter (read-only)'

beforeEach(() => {
  vi.spyOn(HTMLElement.prototype, 'clientHeight', 'get').mockReturnValue(695)
  vi.spyOn(HTMLElement.prototype, 'clientWidth', 'get').mockReturnValue(700)
})

afterEach(() => {
  vi.restoreAllMocks()
})

describe('the filters', () => {
  it('writes the kind to the address and asks the API for it', async () => {
    const client = createFixtureClient()
    const entries = vi.spyOn(client.ledger, 'entries')
    const app = await renderAt('/events', client)
    await userEvent.selectOptions(screen.getByLabelText('Kind'), 'exec')
    expect(param(app, 'kind')).toBe('exec')
    await waitFor(() => expect(entries).toHaveBeenCalledWith(expect.objectContaining({ kind: ['exec'] }), expect.anything()))
    expect(screen.getByLabelText('Kind')).toHaveValue('exec')
  })

  it('offers every kind of the contract', async () => {
    await renderAt('/events', createFixtureClient())
    const options = [...screen.getByLabelText<HTMLSelectElement>('Kind').options].map((o) => o.text)
    expect(options).toEqual(['Every kind', 'exec', 'exit', 'kprobe', 'tracepoint', 'uprobe', 'lsm', 'usdt', 'loader'])
  })

  it('asks for critical entries only', async () => {
    const client = createFixtureClient()
    const entries = vi.spyOn(client.ledger, 'entries')
    const app = await renderAt('/events', client)
    await userEvent.selectOptions(screen.getByLabelText('Severity'), 'Critical only')
    expect(param(app, 'severity')).toBe('critical')
    await waitFor(() =>
      expect(entries).toHaveBeenCalledWith(expect.objectContaining({ minSeverity: 'critical' }), expect.anything()),
    )
    await userEvent.selectOptions(screen.getByLabelText('Severity'), 'Every severity')
    expect(param(app, 'severity')).toBeNull()
  })

  it('reads the filters from the address', async () => {
    const client = createFixtureClient()
    const entries = vi.spyOn(client.ledger, 'entries')
    await renderAt('/events?severity=medium&policy=tmp-binary-connect&container=9c41', client)
    await waitFor(() =>
      expect(entries).toHaveBeenCalledWith(
        expect.objectContaining({ minSeverity: 'medium', policy: 'tmp-binary-connect', container: '9c41' }),
        expect.anything(),
      ),
    )
    expect(screen.getByLabelText('Severity')).toHaveValue('Medium and above')
    expect(screen.getByLabelText('Policy')).toHaveValue('tmp-binary-connect')
  })

  it('lists the policies of the entries loaded so far', async () => {
    const app = await renderAt('/events', createFixtureClient())
    const policy = screen.getByLabelText<HTMLSelectElement>('Policy')
    await waitFor(() => expect([...policy.options].map((o) => o.text)).toContain('tmp-binary-connect'))
    expect(policy.options[0]?.text).toBe('Every policy')
    await userEvent.selectOptions(policy, 'tmp-binary-connect')
    expect(param(app, 'policy')).toBe('tmp-binary-connect')
  })

  it('shows the expression Tetragon filters with', async () => {
    await renderAt('/events', createFixtureClient())
    await waitFor(() => expect(screen.getByLabelText(FILTER)).toHaveValue(EXPRESSION))
  })

  it('disables the expression while the agent is unavailable', async () => {
    const client = { ...createFixtureClient(), agent: createUnavailable<AgentApi>('agent', NOT_CONNECTED) }
    await renderAt('/events', client)
    const field = screen.getByLabelText(FILTER)
    await waitFor(() => expect(field).toHaveAttribute('placeholder', 'Not connected to Tetragon'))
    expect(field).toBeDisabled()
    expect(field).toHaveValue('')
  })

  it.each([
    ['replay', 'This instance replays a recording'],
    ['connected', 'No Tetragon filter configured'],
  ])('describes the filter when the agent is %s and the expression is empty', async (state, placeholder) => {
    const fetch = () => Promise.resolve(Response.json({ state, socket: '', filter: '' }))
    const client = { ...createFixtureClient(), agent: createHttpAgent({ fetch }) }
    await renderAt('/events', client)
    const field = screen.getByLabelText(FILTER)
    await waitFor(() => expect(field).toHaveAttribute('placeholder', placeholder))
    expect(field).toHaveValue('')
  })

  it('holds and resumes the stream', async () => {
    await renderAt('/events', createFixtureClient())
    expect(await screen.findByText('live, 412 a minute')).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Pause live updates' }))
    expect(screen.getByText('held, 0 waiting')).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Resume live updates' }))
    expect(screen.getByText('live, 412 a minute')).toBeInTheDocument()
  })
  it('says the stream is connecting, then reconnecting in the warning tone', async () => {
    const base = createFixtureClient()
    let report: ((s: LiveStatus) => void) | undefined
    const client = {
      ...base,
      ledger: {
        ...base.ledger,
        stream: (h: StreamHandlers) => {
          report = (s) => h.onStatus(s)
          return { close() {} }
        },
      },
    }
    await renderAt('/events', client)
    expect(screen.getByText('connecting')).toHaveAttribute('data-tone', 'live')
    act(() => report?.({ state: 'reconnecting', perMinute: 0 }))
    expect(screen.getByText('reconnecting')).toHaveAttribute('data-tone', 'warning')
  })
  it('names control characters in a kind taken from the address', async () => {
    await renderAt(`/events?kind=${encodeURIComponent('ex\u202Eec')}`, createFixtureClient())
    const kind = screen.getByLabelText<HTMLSelectElement>('Kind')
    expect(kind.selectedOptions[0]?.text).toBe('ex⟨U+202E⟩ec')
    expect(kind).toHaveValue('ex\u202Eec')
  })
})

