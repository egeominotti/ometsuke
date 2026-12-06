import { fireEvent, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { expect, it, vi } from 'vitest'
import { ProblemError } from '@/api/client'
import type { components } from '@/api/generated/schema'
import { fixtureAutonomy } from '@/fixtures/autonomy'
import { createFixtureClient } from '@/fixtures/client'
import { renderAt } from '@/test/render'

const scope = '/tmp/controlled'
const paths = [scope + '/first', scope + '/second']
const target = paths[0]!
const revision = 'reviewed-observation-17'

async function reviewClient() {
  const client = createFixtureClient()
  const view: components['schemas']['AutonomyView'] = {
    ...await client.autonomy.read(), scope, revision, state: 'review', detail: 'Two reviewed executables are in monitor mode.',
    targets: paths.map((path, i) => ({ state: 'review', target: path, detail: 'A new monitored connection matched.',
      monitor_policy: 'watch-' + i, enforcement_policy: '', model: 'local-model', withheld: 2, blocked: 0 })),
  }
  client.autonomy = fixtureAutonomy(view)
  return client
}
async function firstTarget() {
  return within(await screen.findByRole('region', { name: 'Executable ' + target }))
}

it('seals one executable after the operator enters its exact path and reason', async () => {
  const client = await reviewClient()
  const update = vi.spyOn(client.autonomy, 'update')
  await renderAt('/protection/autonomous', client)
  const first = await firstTarget()
  const approve = first.getByRole('button', { name: 'Approve connection blocking' })
  expect(approve).toBeDisabled()
  expect(update).not.toHaveBeenCalled()
  expect(first.getByText(/future socket connections/)).toHaveTextContent(target)
  const typed = first.getByLabelText('Type the full executable path to confirm')
  fireEvent.change(typed, { target: { value: paths[1] } })
  fireEvent.change(first.getByLabelText('Reason for approving this block'), { target: { value: 'Reviewed this executable and verified the intended effect.' } })
  expect(approve).toBeDisabled()
  fireEvent.change(typed, { target: { value: target } })
  await userEvent.click(approve)
  expect(update).toHaveBeenCalledTimes(1)
  expect(update).toHaveBeenCalledWith({ revision, scope, confirm_scope: scope, target, confirm_target: target, action: 'approve', reason: 'Reviewed this executable and verified the intended effect.' })
  expect(await first.findByText('Enforcement verified')).toBeVisible()
  expect(within(screen.getByRole('region', { name: 'Executable ' + paths[1] })).getByRole('button', { name: 'Approve connection blocking' })).toBeDisabled()
})

it('closes a stale approval and requires the operator to read the new revision and retype', async () => {
  const client = await reviewClient()
  const update = vi.spyOn(client.autonomy, 'update').mockRejectedValue(new ProblemError({ status: 409, title: 'The monitored load changed.' }))
  await renderAt('/protection/autonomous', client)
  const first = await firstTarget()
  const typed = first.getByLabelText('Type the full executable path to confirm')
  fireEvent.change(typed, { target: { value: target } })
  fireEvent.change(first.getByLabelText('Reason for approving this block'), { target: { value: 'Reviewed.' } })
  const approve = first.getByRole('button', { name: 'Approve connection blocking' })
  await userEvent.click(approve)
  expect(await first.findByRole('alert')).toHaveTextContent('The monitored load changed.')
  expect(approve).toBeDisabled()
  await userEvent.click(first.getByRole('button', { name: 'Reload proposal' }))
  expect(typed).toHaveValue('')
  expect(approve).toBeDisabled()
  expect(update).toHaveBeenCalledTimes(1)
})

it('lets viewers read the proposed effect without offering an approval', async () => {
  const client = await reviewClient()
  client.canOperate = () => Promise.resolve(false)
  await renderAt('/protection/autonomous', client)
  const first = await firstTarget()
  expect(await first.findByText(/open the operator link/i)).toBeVisible()
  expect(first.queryByRole('button', { name: 'Approve connection blocking' })).toBeNull()
})

it('shows OIDC viewer RBAC message for executable approvals', async () => {
  const client = await reviewClient()
  client.auth = { me: () => Promise.resolve({ subject: 'u1', name: 'Viewer', email: 'v@example.test', role: 'viewer', source: 'oidc' }) }
  await renderAt('/protection/autonomous', client)
  const first = await firstTarget()
  expect(await first.findByText(/requires the operator or admin role/i)).toBeVisible()
  expect(first.queryByText(/open the operator link/i)).toBeNull()
})
