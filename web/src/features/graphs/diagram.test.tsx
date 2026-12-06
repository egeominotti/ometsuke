import { screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { expect, it } from 'vitest'
import { createFixtureClient } from '@/fixtures/client'
import { renderAt } from '@/test/render'

it('shows the recorded case and lets the operator follow a different outcome to its terminal node', async () => {
  await renderAt('/graphs', createFixtureClient())
  const diagram = await screen.findByRole('region', { name: 'Decision diagram' })
  expect(within(diagram).getByRole('link', { name: 'Case 0142' })).toHaveAttribute('href', '/decisions/0142')
  const nodes = within(within(diagram).getByRole('group', { name: 'Decision steps' }))
  expect(within(diagram).getByText('View entry condition').parentElement).not.toHaveAttribute('open')
  const step = nodes.getByRole('button', { name: /Did it open a connection to the outside/ })
  await userEvent.click(step)
  const inspector = within(diagram).getByRole('region', { name: 'Step details' })
  await userEvent.click(within(inspector).getByText('View technical rule'))
  expect(within(inspector).getByText(/tcp_connect/)).toBeVisible()
  await userEvent.click(within(inspector).getByRole('button', { name: /No.*Propose to terminate the process/ }))
  expect(within(inspector).getByRole('heading', { name: 'Propose to terminate the process' })).toBeVisible()
  expect(within(inspector).getByText('This proposal requires operator review.')).toBeVisible()
  expect(within(inspector).queryByRole('list', { name: 'Possible outcomes' })).toBeNull()
  expect(nodes.getByRole('button', { name: /Propose to terminate the process/ })).toHaveAttribute('aria-pressed', 'true')
})

it('shows the installed branches alone when no matching case was recorded', async () => {
  const client = createFixtureClient()
  const sample = await client.graphs.view()
  if (!sample.topology) throw new Error('missing graph fixture')
  const topology = { ...sample.topology, recorded: undefined }
  client.graphs.view = () => Promise.resolve({ ...sample, topology })
  await renderAt('/graphs', client)
  const diagram = await screen.findByRole('region', { name: 'Decision diagram' })
  expect(within(diagram).getByText(/No recorded case path/)).toBeVisible()
  expect(within(diagram).queryByRole('link', { name: /Case / })).toBeNull()
  expect(within(diagram).getByRole('button', { name: /Start · Event evidence/ })).toBeVisible()
  expect(within(diagram).getAllByRole('button', { name: /^Proposed action/ })).toHaveLength(3)
})

it('selects the step addressed by the ?step= search parameter', async () => {
  await renderAt('/graphs?step=connect', createFixtureClient())
  const diagram = await screen.findByRole('region', { name: 'Decision diagram' })
  const inspector = within(diagram).getByRole('region', { name: 'Step details' })
  expect(within(inspector).getByRole('heading', { name: 'Did it open a connection to the outside?' })).toBeVisible()
})
