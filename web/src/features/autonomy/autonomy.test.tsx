import { fireEvent, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { expect, it, vi } from 'vitest'
import { ProblemError } from '@/api/client'
import { createFixtureClient } from '@/fixtures/client'
import { renderAt } from '@/test/render'

it('requires a deliberate directory delegation and issues no change on opening the page', async () => {
  const client = createFixtureClient()
  const update = vi.spyOn(client.autonomy, 'update')
  const initial = await client.autonomy.read()
  await renderAt('/protection', client)
  await userEvent.click(await screen.findByRole('link', { name: 'Autonomous investigation' }))
  await screen.findByRole('heading', { name: 'Autonomous investigation is off' })
  const arm = screen.getByRole('button', { name: 'Start investigation' })
  expect(update).not.toHaveBeenCalled()
  expect(arm).toBeDisabled()
  const scope = '/tmp/private-scope'
  fireEvent.change(screen.getByLabelText('Directory to protect'), { target: { value: scope } })
  fireEvent.change(screen.getByLabelText('Reason for this delegation'), { target: { value: 'Applications here should work offline.' } })
  expect(arm).toBeDisabled()
  fireEvent.change(screen.getByLabelText('Type the directory again to confirm'), { target: { value: scope } })
  await userEvent.click(arm)
  expect(update).toHaveBeenCalledWith({ revision: initial.revision, action: 'arm', scope, confirm_scope: scope, reason: 'Applications here should work offline.' })
  expect(await screen.findByRole('heading', { name: 'Observing the directory' })).toBeVisible()
  const disarm = screen.getByRole('button', { name: 'Revoke delegation' })
  expect(disarm).toBeDisabled()
  fireEvent.change(screen.getByLabelText('Type the directory again to confirm'), { target: { value: scope } })
  fireEvent.change(screen.getByLabelText('Reason for revocation'), { target: { value: 'Review completed.' } })
  await userEvent.click(disarm)
  expect(await screen.findByRole('heading', { name: 'Autonomous investigation is off' })).toBeVisible()
})

it('displays cleanup uncertainty and verified counts to a reader without controls', async () => {
  const client = createFixtureClient()
  const initial = await client.autonomy.read()
  client.canOperate = () => Promise.resolve(false)
  client.autonomy.read = () => Promise.resolve({ ...initial, state: 'cleanup', scope: '/tmp/owned', detail: 'Kernel cleanup could not be verified.', enforcement_policy: 'sample-deny', withheld: 3, blocked: 2,
    targets: [{ target: '/tmp/owned/tool', state: 'paused', detail: 'Last known enforcement state.', monitor_policy: 'sample-watch', enforcement_policy: 'sample-deny', model: 'sample-model', withheld: 3, blocked: 2 }] })
  await renderAt('/protection/autonomous', client)
  const status = within(await screen.findByRole('region', { name: 'Investigation status' }))
  expect(status.getByText('Kernel cleanup could not be verified.')).toBeVisible()
  expect(status.getByText('sample-deny')).toBeVisible()
  expect(status.getByText('2')).toBeVisible()
  expect(screen.queryByRole('button', { name: 'Revoke delegation' })).toBeNull()
})

it('requires a fresh review when another operator changes the delegation', async () => {
  const client = createFixtureClient()
  const update = vi.spyOn(client.autonomy, 'update').mockRejectedValue(new ProblemError({ status: 409, title: 'Delegation changed' }))
  await renderAt('/protection/autonomous', client)
  const scope = '/var/tmp/review'
  fireEvent.change(await screen.findByLabelText('Directory to protect'), { target: { value: scope } })
  fireEvent.change(screen.getByLabelText('Type the directory again to confirm'), { target: { value: scope } })
  fireEvent.change(screen.getByLabelText('Reason for this delegation'), { target: { value: 'Review restricted tools.' } })
  await userEvent.click(screen.getByRole('button', { name: 'Start investigation' }))
  expect(await screen.findByRole('alert')).toHaveTextContent('Delegation changed')
  const arm = screen.getByRole('button', { name: 'Start investigation' })
  expect(arm).toBeDisabled()
  await userEvent.click(screen.getByRole('button', { name: 'Reload current delegation' }))
  expect(screen.getByLabelText('Type the directory again to confirm')).toHaveValue('')
  expect(update).toHaveBeenCalledTimes(1)
})

it('refreshes topbar instruments after changing autonomous delegation', async () => {
  const client = createFixtureClient()
  const instruments = vi.spyOn(client.status, 'instruments')
  await renderAt('/protection/autonomous', client)
  await screen.findByRole('heading', { name: 'Autonomous investigation is off' })
  instruments.mockClear()
  const scope = '/var/tmp/refresh-instruments'
  fireEvent.change(screen.getByLabelText('Directory to protect'), { target: { value: scope } })
  fireEvent.change(screen.getByLabelText('Type the directory again to confirm'), { target: { value: scope } })
  fireEvent.change(screen.getByLabelText('Reason for this delegation'), { target: { value: 'Check instrument refresh.' } })
  await userEvent.click(screen.getByRole('button', { name: 'Start investigation' }))
  await screen.findByRole('heading', { name: 'Observing the directory' })
  expect(instruments).toHaveBeenCalled()
  expect(screen.getByText(/Started monitored investigation/)).toHaveAttribute('role', 'status')
})

it('preserves unsaved form state on transient poll error and keeps conflict when reload fails', async () => {
  vi.useFakeTimers({ shouldAdvanceTime: true })
  try {
    const client = createFixtureClient()
    const initial = await client.autonomy.read()
    let reads = 0
    vi.spyOn(client.autonomy, 'read').mockImplementation(() => {
      reads++
      if (reads === 1) return Promise.resolve(initial)
      return Promise.reject(new Error('transient'))
    })
    vi.spyOn(client.autonomy, 'update').mockRejectedValue(new ProblemError({ status: 409, title: 'Delegation changed' }))
    await renderAt('/protection/autonomous', client)
    const dir = await screen.findByLabelText('Directory to protect')
    fireEvent.change(dir, { target: { value: '/tmp/persist' } })
    fireEvent.change(screen.getByLabelText('Type the directory again to confirm'), { target: { value: '/tmp/persist' } })
    fireEvent.change(screen.getByLabelText('Reason for this delegation'), { target: { value: 'Keep input.' } })
    await vi.advanceTimersByTimeAsync(5_100)
    expect(screen.getByLabelText('Directory to protect')).toHaveValue('/tmp/persist')
    await userEvent.click(screen.getByRole('button', { name: 'Start investigation' }))
    const reload = await screen.findByRole('button', { name: 'Reload current delegation' })
    await userEvent.click(reload)
    expect(screen.getByRole('button', { name: 'Reload current delegation' })).toBeVisible()
  } finally {
    vi.useRealTimers()
  }
})

it('shows OIDC viewer RBAC message on autonomous investigation controls', async () => {
  const client = createFixtureClient()
  client.auth = { me: () => Promise.resolve({ subject: 'u1', name: 'Viewer', email: 'v@example.test', role: 'viewer', source: 'oidc' }) }
  await renderAt('/protection/autonomous', client)
  expect(await screen.findByText(/requires the operator or admin role/i)).toBeVisible()
  expect(screen.queryByText(/open the operator link/i)).toBeNull()
})
