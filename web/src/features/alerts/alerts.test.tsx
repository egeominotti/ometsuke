import { screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { expect, it, vi } from 'vitest'
import { createFixtureClient } from '@/fixtures/client'
import { renderAt } from '@/test/render'

it('opens each ledger record behind an alert and explains its evidence', async () => {
  await renderAt('/alerts', createFixtureClient())
  expect(await screen.findByRole('link', { name: 'Alert' })).toHaveAttribute('aria-current', 'page')
  const record = within(await screen.findByRole('article', { name: /temporary executable/i }))
  expect(record.getByText('high')).toBeVisible()
  expect(record.getByText('25 Nov 14:02:11Z')).toBeVisible()
  expect(record.getByText('Webhook · Delivered · 1 attempt')).toBeVisible()
  expect(record.getByText('Email · Failed · 5 attempts')).toBeVisible()
  expect(record.getByText('Telegram · Disabled · 0 attempts')).toBeVisible()
  await userEvent.click(record.getByRole('button', { name: 'Review evidence' }))
  expect(record.getByRole('link', { name: 'entry-02' })).toHaveAttribute('href', '/events?entry=entry-02')
  expect(record.getByRole('link', { name: 'entry-01' })).toHaveAttribute('href', '/events?entry=entry-01')
  expect(record.getByRole('link', { name: 'Explain this alert' })).toHaveAttribute(
    'href',
    '/assist?section=alerts&alert_id=db6a7f57d976bc0fb1bcebe46f81174d1f7b7a7b8474e53224c9e54a6ba90c53',
  )
})

it('saves the webhook with masked input and keeps the stored address when disabling delivery', async () => {
  const user = userEvent.setup()
  const client = createFixtureClient()
  await renderAt('/alerts', client)
  const address = await screen.findByLabelText('Webhook URL')
  expect(address).toHaveAttribute('type', 'password')
  expect(address).toHaveValue('')
  await user.type(address, 'https://hooks.example.test/secret-path')
  await user.click(screen.getByRole('button', { name: 'Save webhook settings' }))
  expect(await screen.findByText('hooks.example.test')).toBeVisible()
  expect(screen.queryByDisplayValue(/secret-path/)).toBeNull()
  await user.click(screen.getByRole('checkbox', { name: 'Enable webhook delivery' }))
  await user.click(screen.getByRole('button', { name: 'Save webhook settings' }))
  expect(await screen.findByRole('button', { name: /Webhook.*Off/i })).toBeVisible()
  expect(await client.alerts.read()).toMatchObject({ settings: { enabled: false, destination_host: 'hooks.example.test' } })
})

it('keeps the empty alert list readable without an operator session', async () => {
  const client = createFixtureClient()
  client.canOperate = () => Promise.resolve(false)
  client.alerts = {
    ...client.alerts,
    read: () => Promise.resolve({ settings: { enabled: false, destination_host: '', revision: 'initial' }, alerts: [] }),
  }
  await renderAt('/alerts', client)
  expect(await screen.findByText('No alerts recorded')).toBeVisible()
  expect(screen.getByText(/operator link/i)).toBeVisible()
  expect(screen.getByLabelText('Webhook URL')).toBeDisabled()
  expect(screen.getByRole('button', { name: 'Save webhook settings' })).toBeDisabled()
  await userEvent.click(screen.getByRole('button', { name: /Email.*Off/i }))
  expect(screen.getByLabelText('SMTP host')).toBeDisabled()
  expect(screen.getByLabelText('SMTP password')).toHaveAttribute('type', 'password')
  expect(screen.getByRole('button', { name: 'Save email settings' })).toBeDisabled()
  await userEvent.click(screen.getByRole('button', { name: /Telegram.*Off/i }))
  expect(screen.getByLabelText('Bot token')).toBeDisabled()
  expect(screen.getByLabelText('Chat ID')).toBeDisabled()
  expect(screen.getByRole('button', { name: 'Save Telegram settings' })).toBeDisabled()
})

it('asks about the selected alert without including an unsaved webhook address', async () => {
  const user = userEvent.setup()
  const client = createFixtureClient()
  const ask = vi.spyOn(client, 'assist')
  await renderAt('/alerts', client)
  await user.click(await screen.findByRole('button', { name: 'Review evidence' }))
  await user.type(screen.getByLabelText('Webhook URL'), 'https://new.example.test/private-token')
  await user.click(screen.getByRole('button', { name: 'AI help' }))
  const panel = within(screen.getByRole('dialog', { name: 'AI help' }))
  await user.type(panel.getByLabelText('Ask a question'), 'What was recorded?')
  await user.click(panel.getByRole('button', { name: 'Ask AI' }))
  expect(ask).toHaveBeenCalledWith({
    section: 'alerts',
    alert_id: 'db6a7f57d976bc0fb1bcebe46f81174d1f7b7a7b8474e53224c9e54a6ba90c53',
    question: 'What was recorded?',
  })
})

it('keeps the first revision when an operator tries to retain a destination that changed', async () => {
  const user = userEvent.setup()
  const client = createFixtureClient()
  await renderAt('/alerts', client)
  await screen.findByLabelText('Webhook URL')
  const original = (await client.alerts.read()).settings
  await client.alerts.update({ enabled: true, webhook_url: 'https://rotated.example.test/updated', expected_revision: original.revision })
  await user.click(screen.getByRole('checkbox', { name: 'Enable webhook delivery' }))
  await user.click(screen.getByRole('button', { name: 'Save webhook settings' }))
  expect(await screen.findByRole('alert')).toHaveTextContent('Delivery settings changed')
  expect((await client.alerts.read()).settings).toMatchObject({ enabled: true, destination_host: 'rotated.example.test' })
  await user.click(screen.getByRole('button', { name: 'Review current settings' }))
  expect(await screen.findByText('rotated.example.test')).toBeVisible()
  expect(screen.getByRole('checkbox', { name: 'Enable webhook delivery' })).toBeChecked()
})

it('saves email and Telegram independently, preserving each saved credential on a toggle', async () => {
  const user = userEvent.setup()
  const client = createFixtureClient()
  await renderAt('/alerts', client)
  await user.click(await screen.findByRole('button', { name: /Email.*Off/i }))
  await user.type(screen.getByLabelText('SMTP host'), 'mail.example.test')
  await user.type(screen.getByLabelText('From address'), 'sender@example.test')
  await user.type(screen.getByLabelText('To address'), 'receiver@example.test')
  await user.type(screen.getByLabelText('SMTP username'), 'local-user')
  await user.type(screen.getByLabelText('SMTP password'), 'local-pass')
  expect(screen.getByLabelText('Enable email delivery')).not.toBeChecked()
  await user.click(screen.getByRole('button', { name: 'Save email settings' }))
  expect(await screen.findByText('mail.example.test')).toBeVisible()
  expect(screen.getByLabelText('SMTP password')).toHaveValue('')
  await user.click(screen.getByLabelText('Enable email delivery'))
  await user.click(screen.getByRole('button', { name: 'Save email settings' }))
  expect(await screen.findByRole('button', { name: /Email.*On/i })).toBeVisible()
  await user.click(screen.getByRole('button', { name: /Telegram.*Off/i }))
  const token = screen.getByLabelText('Bot token')
  expect(token).toHaveAttribute('type', 'password')
  await user.type(token, '1234:synthetic_token')
  await user.type(screen.getByLabelText('Chat ID'), '-10012345')
  await user.click(screen.getByLabelText('Enable Telegram delivery'))
  await user.click(screen.getByRole('button', { name: 'Save Telegram settings' }))
  expect(await screen.findByRole('button', { name: /Telegram.*On/i })).toBeVisible()
  expect(screen.getByLabelText('Bot token')).toHaveValue('')
  expect(screen.getByRole('button', { name: /Email.*On/i })).toBeVisible()
  expect(JSON.stringify(await client.alerts.read())).not.toMatch(/local-pass|synthetic_token|-10012345/)
})

it('opens the original workload generation and time window from an egress alert', async () => {
  const client = createFixtureClient()
  const current = await client.alerts.read()
  const first = current.alerts[0]
  if (!first) throw new Error('Missing fixture alert')
  client.alerts.read = () =>
    Promise.resolve({
      ...current,
      alerts: [
        {
          ...first,
          evidence_ids: [],
          egress: {
            key: 'systemd:backup.service',
            generation: 'fixture-generation-01',
            address: '198.51.100.24',
            port: 443,
            revision: 'policy-4',
            count: 2,
            last: '2026-11-25T13:42:00Z',
          },
        },
      ],
    })
  await renderAt('/alerts', client)
  await userEvent.click(await screen.findByRole('button', { name: 'Review evidence' }))
  await userEvent.click(screen.getByRole('link', { name: 'Review workload egress' }))
  expect(await screen.findByText(/window ends at the alert/i)).toHaveTextContent('25 Nov 13:42:00Z')
  expect(screen.getByText('2 outside policy')).toBeVisible()
})

it('configures Slack, PagerDuty, Syslog and OTLP channels without echoing credentials', async () => {
  const user = userEvent.setup()
  const client = createFixtureClient()
  await renderAt('/alerts', client)

  await user.click(await screen.findByRole('button', { name: /Slack.*Off/i }))
  await user.type(screen.getByLabelText('Slack webhook URL'), 'https://hooks.slack.com/services/T/B/secret-slack')
  await user.click(screen.getByLabelText('Enable Slack delivery'))
  await user.click(screen.getByRole('button', { name: 'Save Slack settings' }))
  expect(await screen.findByRole('button', { name: /Slack.*On/i })).toBeVisible()

  await user.click(screen.getByRole('button', { name: /Syslog.*Off/i }))
  await user.type(screen.getByLabelText('Syslog host'), 'syslog.example.test')
  await user.click(screen.getByLabelText('Enable Syslog delivery'))
  await user.click(screen.getByRole('button', { name: 'Save Syslog settings' }))
  expect(await screen.findByRole('button', { name: /Syslog.*On/i })).toBeVisible()

  expect(JSON.stringify(await client.alerts.read())).not.toMatch(/secret-slack/)
})

it('explicitly clears saved SMTP and OTLP credentials when requested', async () => {
  const user = userEvent.setup()
  const client = createFixtureClient()
  const updateChannel = vi.spyOn(client.alerts, 'updateChannel')
  await renderAt('/alerts', client)

  await user.click(await screen.findByRole('button', { name: /Email.*Off/i }))
  await user.type(screen.getByLabelText('SMTP host'), 'mail.example.test')
  await user.type(screen.getByLabelText('From address'), 'sender@example.test')
  await user.type(screen.getByLabelText('To address'), 'receiver@example.test')
  await user.type(screen.getByLabelText('SMTP username'), 'old-user')
  await user.type(screen.getByLabelText('SMTP password'), 'old-pass')
  await user.click(screen.getByRole('button', { name: 'Save email settings' }))
  await screen.findByText('Email settings saved.')

  await user.click(screen.getByLabelText('Clear saved SMTP username and password'))
  await user.click(screen.getByRole('button', { name: 'Save email settings' }))
  expect(updateChannel).toHaveBeenLastCalledWith('email', expect.objectContaining({ smtp_user: '', smtp_password: '' }))

  await user.click(screen.getByRole('button', { name: /OTLP.*Off/i }))
  await user.type(screen.getByLabelText('OTLP/HTTP logs endpoint'), 'https://otel.example.test/v1/logs')
  await user.type(screen.getByLabelText('Bearer token (optional)'), 'old-token')
  await user.click(screen.getByRole('button', { name: 'Save OTLP settings' }))
  await screen.findByText('OTLP settings saved.')

  await user.click(screen.getByLabelText('Clear saved bearer token'))
  await user.click(screen.getByRole('button', { name: 'Save OTLP settings' }))
  expect(updateChannel).toHaveBeenLastCalledWith('otlp', expect.objectContaining({ otlp_bearer_token: '' }))
})
