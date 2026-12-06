import { screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { expect, it, vi } from 'vitest'
import { createFixtureClient } from '@/fixtures/client'
import { renderAt } from '@/test/render'

async function reviewEmail(operator: boolean, sameDestination: boolean) {
  const client = createFixtureClient()
  client.canOperate = () => Promise.resolve(operator)
  const view = await client.alerts.read()
  const row = view.alerts[0]!
  const settings = view.channels!.find((entry) => entry.channel === 'email')!
  settings.enabled = true
  settings.revision = 'current'
  const receipt = row.deliveries!.find((entry) => entry.channel === 'email')!
  receipt.state = 'uncertain'
  receipt.attempts = 2
  receipt.message_id = '<review-id@relay.example.test>'
  receipt.attempt_revision = sameDestination ? 'current' : 'former'
  client.alerts.read = () => Promise.resolve(structuredClone(view))
  const resolve = vi.fn<typeof client.alerts.resolveEmail>((_id, request) => {
    receipt.state = request.resolution === 'retry' ? 'pending' : request.resolution
    return Promise.resolve()
  })
  client.alerts.resolveEmail = resolve
  await renderAt('/alerts?alert_id=' + row.id, client)
  return { resolve, id: row.id }
}

it('requires checking the relay before an uncertain email can be sent again', async () => {
  const { resolve, id } = await reviewEmail(true, true)
  expect(await screen.findByText('Email · Uncertain · 2 attempts')).toBeVisible()
  expect(screen.getByText('<review-id@relay.example.test>')).toBeVisible()
  expect(screen.getByRole('button', { name: 'Record relay outcome' })).toBeDisabled()
  await userEvent.click(
    screen.getByRole('radio', {
      name: 'The relay did not accept this message',
    }),
  )
  await userEvent.click(screen.getByRole('button', { name: 'Queue email again' }))
  expect(await screen.findByText('Email · Pending · 2 attempts')).toBeVisible()
  expect(resolve).toHaveBeenCalledExactlyOnceWith(id, {
    expected_attempts: 2,
    expected_revision: 'current',
    resolution: 'retry',
  })
})

it('reaches older uncertain receipts across pages even when the recent alert list is empty', async () => {
  const client = createFixtureClient()
  const view = await client.alerts.read()
  view.has_uncertain_email = true
  view.alerts = []
  client.alerts.read = () => Promise.resolve(view)
  const oldest = 'a'.repeat(64)
  const later = 'b'.repeat(64)
  client.alerts.uncertainEmails = (after) => {
    const id = after === oldest ? later : oldest
    return Promise.resolve({
      emails: [
        {
          id,
          observed_at: '2026-11-20T14:00:00Z',
          receipt: { channel: 'email', state: 'uncertain', attempts: 1, attempt_revision: '1', message_id: '<' + id + '@example.test>' },
        },
      ],
      next: after === oldest ? undefined : oldest,
    })
  }
  await renderAt('/alerts', client)
  await userEvent.click(await screen.findByRole('button', { name: 'Review uncertain emails' }))
  expect(await screen.findByText('<' + oldest + '@example.test>')).toBeVisible()
  await userEvent.click(screen.getByRole('button', { name: 'Next emails' }))
  expect(await screen.findByText('<' + later + '@example.test>')).toBeVisible()
  await userEvent.click(screen.getByRole('button', { name: 'Previous emails' }))
  expect(await screen.findByText('<' + oldest + '@example.test>')).toBeVisible()
})

it('allows recording an acceptance after the destination changes and blocks sending to the new relay', async () => {
  const { resolve, id } = await reviewEmail(true, false)
  await userEvent.click(await screen.findByRole('radio', { name: 'The relay accepted this message' }))
  await userEvent.click(screen.getByRole('button', { name: 'Record delivery' }))
  expect(await screen.findByText('Email · Delivered · 2 attempts')).toBeVisible()
  expect(resolve).toHaveBeenCalledExactlyOnceWith(id, {
    expected_attempts: 2,
    expected_revision: 'current',
    resolution: 'delivered',
  })
})

it('can close a verified non-delivery after the destination changes without sending to the new relay', async () => {
  const { resolve, id } = await reviewEmail(true, false)
  await userEvent.click(await screen.findByRole('radio', { name: 'The relay did not accept this message' }))
  expect(screen.queryByRole('button', { name: 'Queue email again' })).not.toBeInTheDocument()
  await userEvent.click(screen.getByRole('button', { name: 'Record non-delivery' }))
  expect(await screen.findByText('Email · Failed · 2 attempts')).toBeVisible()
  expect(resolve).toHaveBeenCalledExactlyOnceWith(id, {
    expected_attempts: 2,
    expected_revision: 'current',
    resolution: 'failed',
  })
})

it('keeps a read-only session from reconciling a receipt', async () => {
  const { resolve } = await reviewEmail(false, true)
  expect(
    await screen.findByRole('radio', {
      name: 'The relay accepted this message',
    }),
  ).toBeDisabled()
  expect(screen.getByRole('button', { name: 'Record relay outcome' })).toBeDisabled()
  expect(resolve).not.toHaveBeenCalled()
  const form = screen.getByRole('form', { name: 'Verify email delivery' })
  expect(within(form).getByText(/open the operator link/i)).toBeVisible()
})

it('shows OIDC viewer RBAC notice when viewer opens email delivery review', async () => {
  const client = createFixtureClient()
  client.auth = { me: () => Promise.resolve({ subject: 'u1', name: 'Viewer', email: 'v@example.test', role: 'viewer', source: 'oidc' }) }
  const view = await client.alerts.read()
  const row = view.alerts[0]!
  const settings = view.channels!.find((entry) => entry.channel === 'email')!
  settings.enabled = true
  settings.revision = 'current'
  const receipt = row.deliveries!.find((entry) => entry.channel === 'email')!
  receipt.state = 'uncertain'
  receipt.attempts = 2
  receipt.message_id = '<viewer-id@relay.example.test>'
  receipt.attempt_revision = 'current'
  client.alerts.read = () => Promise.resolve(structuredClone(view))
  await renderAt('/alerts?alert_id=' + row.id, client)
  expect(await screen.findByText(/requires the operator or admin role/i)).toBeVisible()
  expect(screen.getByRole('button', { name: 'Record relay outcome' })).toBeDisabled()
})
