import { screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { createFixtureClient } from '@/fixtures/client'
import { renderAt } from '@/test/render'

describe('Nodes page', () => {
  it('lists managed nodes, opens node details and links to node-filtered events', async () => {
    await renderAt('/nodes', createFixtureClient())
    expect(await screen.findByText(/2 managed nodes: 1 online, 1 degraded, 0 offline\./)).toBeInTheDocument()
    const aside = screen.getByRole('complementary', { name: 'Selected node' })
    expect(within(aside).getByText('lab-vm-01.internal')).toBeInTheDocument()
    expect(within(aside).getByRole('link', { name: 'View node events' })).toHaveAttribute('href', '/events?node=lab-vm-01')

    await userEvent.click(screen.getByRole('button', { name: 'worker-02' }))
    expect(within(screen.getByRole('complementary', { name: 'Selected node' })).getByText('worker-02.internal')).toBeInTheDocument()
  })

  it('assigns a sealed fleet policy from a curated catalog template', async () => {
    const client = createFixtureClient()
    const spy = vi.spyOn(client.fleet, 'assignPolicy')
    await renderAt('/nodes', client)
    await screen.findByText(/2 managed nodes/)

    await userEvent.selectOptions(screen.getByLabelText('Catalog template (optional)'), 'reverse-shell')
    expect(screen.getByLabelText('Policy name')).toHaveValue('ometsuke-reverse-shell')
    await userEvent.type(screen.getByLabelText('Reason, kept in the audit seal'), 'Cluster shell egress watch')
    await userEvent.click(screen.getByRole('button', { name: 'Seal and assign policy' }))

    expect(spy).toHaveBeenCalledWith(
      'lab-vm-01',
      expect.objectContaining({
        name: 'ometsuke-reverse-shell',
        mode: 'monitor',
        reason: 'Cluster shell egress watch',
      }),
    )
    expect(await screen.findByText(/Assigned ometsuke-reverse-shell/)).toBeInTheDocument()
  })

  it('blocks fleet policy assignment for non-admin OIDC roles', async () => {
    const client = createFixtureClient()
    client.auth.me = () => Promise.resolve({ subject: 'u1', name: 'Op', email: 'op@example.test', role: 'operator', source: 'oidc' })
    await renderAt('/nodes', client)
    expect(await screen.findByText(/requires the admin role \(current role: operator\)/)).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Seal and assign policy' })).toBeDisabled()
  })
})
