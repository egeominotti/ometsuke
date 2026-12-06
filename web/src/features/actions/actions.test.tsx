import { screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { createFixtureClient } from '@/fixtures/client'
import { renderAt } from '@/test/render'

describe('ActionExecutePage', () => {
  it('requires exact target confirmation and reason before sealing a response action', async () => {
    const client = createFixtureClient()
    const spy = vi.spyOn(client.actions, 'execute')
    await renderAt('/actions/execute?kind=kill-process&pid=52714&case_id=0142', client)

    await userEvent.type(screen.getByLabelText(/Type 52714 to confirm/), '99999')
    await userEvent.type(screen.getByLabelText('Reason, kept in the audit log'), 'Confirmed reverse shell')
    await userEvent.click(screen.getByRole('button', { name: 'Seal and execute' }))
    expect(spy).not.toHaveBeenCalled()
    expect(screen.getByRole('alert')).toHaveTextContent('Type "52714" to confirm this response action.')

    await userEvent.clear(screen.getByLabelText(/Type 52714 to confirm/))
    await userEvent.type(screen.getByLabelText(/Type 52714 to confirm/), '52714')
    await userEvent.click(screen.getByRole('button', { name: 'Seal and execute' }))

    expect(spy).toHaveBeenCalledWith({
      case_id: '0142',
      kind: 'kill-process',
      pid: 52714,
      reason: 'Confirmed reverse shell',
    })
    expect(await screen.findByText('Executed')).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Open audit log' })).toHaveAttribute('href', '/audit')
  })

  it('disables execution for viewer role under OIDC auth', async () => {
    const client = createFixtureClient()
    client.auth.me = () => Promise.resolve({ subject: 'v1', name: 'Viewer', email: 'v@example.test', role: 'viewer', source: 'oidc' })
    await renderAt('/actions/execute?kind=isolate-container&container=9c41d07be2a1f3c5d8e0b7a6c4f2e1d', client)
    expect(await screen.findByText(/requires the operator or admin role \(current role: viewer\)/)).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Seal and execute' })).toBeDisabled()
  })

  it('rejects PIDs above 2147483647, enforces Four-Eyes ID when required, and allows targeting local host', async () => {
    const client = createFixtureClient()
    client.auth.me = () =>
      Promise.resolve({ subject: 'op1', name: 'Op', email: 'op@example.test', role: 'admin', source: 'oidc', require_four_eyes: true })
    const spy = vi.spyOn(client.actions, 'execute')
    await renderAt('/actions/execute?kind=freeze-process&pid=3000000000&node=worker-02', client)

    expect(await screen.findByText('Remote node: worker-02')).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Target local host instead' }))
    expect(screen.queryByText('Remote node: worker-02')).toBeNull()

    await userEvent.type(screen.getByLabelText(/Type 3000000000 to confirm/), '3000000000')
    await userEvent.type(screen.getByLabelText('Reason, kept in the audit log'), 'Test bounds')
    await userEvent.click(screen.getByRole('button', { name: 'Seal and execute' }))
    expect(screen.getByRole('alert')).toHaveTextContent(/between 2 and 2147483647/)
    expect(spy).not.toHaveBeenCalled()

    const pidInput = screen.getByLabelText('Target PID')
    await userEvent.clear(pidInput)
    await userEvent.type(pidInput, '4242')
    const confirmInput = screen.getByLabelText(/Type 4242 to confirm/)
    await userEvent.clear(confirmInput)
    await userEvent.type(confirmInput, '4242')
    await userEvent.click(screen.getByRole('button', { name: 'Seal and execute' }))
    expect(screen.getByRole('alert')).toHaveTextContent(/cosigned Four-Eyes approval ID/)
    expect(screen.getByRole('link', { name: 'Open Four-Eyes console' })).toHaveAttribute(
      'href',
      '/governance?tab=four-eyes&kind=action-execute&subject=freeze-process%3A4242',
    )
    expect(spy).not.toHaveBeenCalled()
  })
})
