import { fireEvent, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { expect, it, vi } from 'vitest'
import { ProblemError } from '@/api/client'
import { createFixtureClient } from '@/fixtures/client'
import { renderAt } from '@/test/render'

const name = 'shadow-write-guard'
const revision = 'reviewed-load-123'

it('carries a proposal revision through preview and confirmation and closes a stale form', async () => {
  const client = createFixtureClient()
  const read = await client.protection.read()
  client.protection.read = () => Promise.resolve({ ...read, state: 'review', policy_name: name, revision })
  const preview = vi.spyOn(client.policies, 'enforcePreview')
  const confirm = vi.spyOn(client.policies, 'switchToEnforce').mockRejectedValue(new ProblemError({ title: 'Proposal expired', status: 409 }))
  await renderAt('/protection', client)
  const link = await screen.findByRole('link', { name: 'Review enforcement proposal' })
  expect(link).toHaveAttribute('href', '/policies/' + name + '/enforce?protection_revision=' + revision)
  await userEvent.click(link)
  await screen.findByRole('button', { name: 'Confirm enforcement' })
  expect(preview).toHaveBeenCalledWith(name, revision)
  fireEvent.change(screen.getByLabelText('Reason, kept in the audit log'), { target: { value: 'Reviewed the linked proposal.' } })
  fireEvent.change(screen.getByLabelText('Type the policy name to confirm'), { target: { value: name } })
  await userEvent.click(screen.getByRole('button', { name: 'Confirm enforcement' }))
  expect(confirm).toHaveBeenCalledWith(name, 'Reviewed the linked proposal.', revision)
  expect(await screen.findByRole('link', { name: 'Return to protection' })).toHaveAttribute('href', '/protection')
  expect(screen.queryByRole('button', { name: 'Confirm enforcement' })).toBeNull()
})

it('never reads the generic preview when the address has a missing proposal revision', async () => {
  const client = createFixtureClient()
  const preview = vi.spyOn(client.policies, 'enforcePreview')
  await renderAt('/policies/' + name + '/enforce?protection_revision=', client)
  expect(await screen.findByRole('link', { name: 'Return to protection' })).toBeVisible()
  expect(preview).not.toHaveBeenCalled()
})
