import { screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { setActiveNode } from '@/api/nodeScope'
import { createFixtureClient } from '@/fixtures/client'
import { renderAt } from '@/test/render'

describe('Infinite multi-node desk, Isometric map and Add Node wizard', () => {
  it('filters nodes, toggles the Isometric 3D fleet map, and inspects a remote node', async () => {
    setActiveNode(null)
    const client = createFixtureClient()
    await renderAt('/nodes', client)
    await screen.findByText(/2 managed nodes/)

    // Switch to Isometric 3D Fleet Map view.
    await userEvent.click(screen.getByRole('button', { name: 'Isometric map' }))
    const mapRegion = screen.getByRole('region', { name: /Isometric fleet topology/i })
    expect(mapRegion).toBeInTheDocument()

    // Click node block inside isometric map to select worker-02.
    await userEvent.click(within(mapRegion).getByRole('button', { name: /worker-02/i }))
    expect(within(screen.getByRole('complementary', { name: 'Selected node' })).getByText('worker-02.internal')).toBeInTheDocument()

    // Toggle Add node Post-Quantum onboarding panel.
    await userEvent.click(screen.getByRole('button', { name: 'Add node' }))
    expect(screen.getByText(/Post-Quantum Zero-Trust onboarding/i)).toBeInTheDocument()
    expect(screen.getByRole('button', { name: '1-click install command' })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Ephemeral SSH push' })).toBeInTheDocument()

    // Inspect live activates remote scope banner without altering Topbar at rest.
    await userEvent.click(screen.getByRole('button', { name: 'Inspect live' }))
    expect(screen.getByText(/Remote node scope/i)).toBeInTheDocument()
    setActiveNode(null)
  })

  it('handles 150 nodes with search filtering cleanly', async () => {
    setActiveNode(null)
    const client = createFixtureClient()
    const many = Array.from({ length: 150 }, (_, i) => ({
      id: `srv-${String(i + 1).padStart(3, '0')}`,
      hostname: `srv-${String(i + 1).padStart(3, '0')}.prod`,
      cluster: i < 100 ? 'prod-eu' : 'staging-us',
      labels: {},
      tetragon_version: 'v1.8.0',
      kernel_version: '6.12.0',
      capabilities: ['kprobe'],
      loss_count: i % 30 === 0 ? 2 : 0,
      last_seen: '2026-11-29T18:00:00Z',
      status: i % 30 === 0 ? ('degraded' as const) : ('online' as const),
    }))
    vi.spyOn(client.fleet, 'listNodes').mockResolvedValue(many)

    await renderAt('/nodes', client)
    expect(await screen.findByText(/150 managed nodes/)).toBeInTheDocument()

    await userEvent.type(screen.getByLabelText('Filter fleet nodes'), 'srv-142')
    expect(screen.getByRole('button', { name: 'srv-142' })).toBeInTheDocument()

    await userEvent.clear(screen.getByLabelText('Filter fleet nodes'))
    await userEvent.type(screen.getByLabelText('Filter fleet nodes'), 'does-not-exist-xyz')
    expect(screen.getByText('No nodes match active filters.')).toBeInTheDocument()
    await userEvent.click(screen.getByRole('button', { name: 'Clear filters' }))
    expect(screen.getByRole('columnheader', { name: /Node/ })).toBeInTheDocument()
  })
})
