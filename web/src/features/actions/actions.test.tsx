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
})
