import { fireEvent, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { expect, it, vi } from 'vitest'
import { ProblemError } from '@/api/client'
import { createFixtureClient } from '@/fixtures/client'
import { renderAt } from '@/test/render'

it('requires the reviewed policy name and a reason to activate and to return to manual control', async () => {
  const client = createFixtureClient()
  const setMode = vi.spyOn(client.protection, 'update')
  await renderAt('/protection', client)
  const select = await screen.findByLabelText('Monitored policy')
  await userEvent.selectOptions(select, 'shadow-write-guard')
  const arm = screen.getByRole('button', { name: 'Activate automatic monitoring' })
  expect(arm).toBeDisabled()
  fireEvent.change(screen.getByLabelText('Type the policy name to confirm'), { target: { value: 'shadow-write-guard' } })
  fireEvent.change(screen.getByLabelText('Reason for this change'), { target: { value: 'Reviewed the scope and trigger.' } })
  await userEvent.click(arm)
  expect(setMode).toHaveBeenCalledWith(expect.objectContaining({ mode: 'automatic', policy_name: 'shadow-write-guard', confirm_name: 'shadow-write-guard', binding: 'fixture-proof-1' }))
  const disarm = await screen.findByRole('button', { name: 'Return to manual control' })
  expect(disarm).toBeDisabled()
  fireEvent.change(screen.getByLabelText('Type the policy name to confirm'), { target: { value: 'shadow-write-guard' } })
  fireEvent.change(screen.getByLabelText('Reason for this change'), { target: { value: 'Resume monitoring.' } })
  await userEvent.click(disarm)
  expect(await screen.findByLabelText('Monitored policy')).toBeVisible()
})

it('lets a read-only operator inspect the mode without activating a profile', async () => {
  const client = createFixtureClient()
  client.canOperate = () => Promise.resolve(false)
  await renderAt('/protection', client)
  expect(await screen.findByText(/open the operator link/i)).toBeVisible()
  expect(screen.queryByRole('button', { name: 'Activate automatic monitoring' })).toBeNull()
})

it('keeps stale approvals blocked until the status is reloaded and the operator confirms again', async () => {
  const client = createFixtureClient()
  const problem = new ProblemError({ status: 409, title: 'Stale load', detail: 'The selected policy load changed.' })
  const update = vi.spyOn(client.protection, 'update').mockRejectedValueOnce(problem)
  await renderAt('/protection', client)
  await userEvent.selectOptions(await screen.findByLabelText('Monitored policy'), 'shadow-write-guard')
  const name = screen.getByLabelText('Type the policy name to confirm')
  const reason = screen.getByLabelText('Reason for this change')
  const confirm = screen.getByRole('button', { name: 'Activate automatic monitoring' })
  fireEvent.change(name, { target: { value: 'shadow-write-guard' } })
  fireEvent.change(reason, { target: { value: 'Review this scope.' } })
  await userEvent.click(confirm)
  expect(await screen.findByRole('alert')).toHaveTextContent('The selected policy load changed.')
  expect(confirm).toBeDisabled()
  await userEvent.click(screen.getByRole('button', { name: 'Reload protection status' }))
  expect(name).toHaveValue('')
  expect(reason).toHaveValue('')
  expect(confirm).toBeDisabled()
  expect(update).toHaveBeenCalledTimes(1)
})

it('does not let an in-flight background poll overwrite a completed protection update', async () => {
  vi.useFakeTimers({ shouldAdvanceTime: true })
  try {
    const client = createFixtureClient()
    const initial = await client.protection.read()
    let releaseStalePoll: ((v: typeof initial) => void) | undefined
    let reads = 0
    vi.spyOn(client.protection, 'read').mockImplementation(() => {
      reads++
      if (reads === 1) return Promise.resolve(initial)
      return new Promise((resolve) => {
        releaseStalePoll = resolve
      })
    })
    await renderAt('/protection', client)
    const select = await screen.findByLabelText('Monitored policy')
    fireEvent.change(select, { target: { value: 'shadow-write-guard' } })
    fireEvent.change(screen.getByLabelText('Type the policy name to confirm'), { target: { value: 'shadow-write-guard' } })
    fireEvent.change(screen.getByLabelText('Reason for this change'), { target: { value: 'Reviewed.' } })
    await vi.advanceTimersByTimeAsync(5_100)
    expect(releaseStalePoll).toBeDefined()
    fireEvent.click(screen.getByRole('button', { name: 'Activate automatic monitoring' }))
    expect(await screen.findByRole('heading', { name: 'Automatic monitoring armed' })).toBeVisible()
    releaseStalePoll!(initial)
    await vi.advanceTimersByTimeAsync(50)
    expect(screen.getByRole('heading', { name: 'Automatic monitoring armed' })).toBeVisible()
  } finally {
    vi.useRealTimers()
  }
})
