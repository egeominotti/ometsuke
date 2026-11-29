import { ProblemError, type ConsoleClient } from '../api/client'
import type { components } from '../api/generated/schema'

type S = components['schemas']
type Channel = S['AlertChannel']
type Update = S['AlertChannelUpdate']

const ALL_CHANNELS: Channel[] = ['webhook', 'email', 'telegram', 'slack', 'pagerduty', 'syslog', 'otlp']

/** Only the hostname and revision enter a response. */
export function fixtureAlerts(): ConsoleClient['alerts'] {
  const saved: Record<Channel, Update> = {
    webhook: { enabled: true, webhook_url: 'https://notify.example.test/receiver' },
    email: { enabled: false },
    telegram: { enabled: false },
    slack: { enabled: false },
    pagerduty: { enabled: false },
    syslog: { enabled: false },
    otlp: { enabled: false },
  }
  const versions: Record<Channel, number> = {
    webhook: 1,
    email: 1,
    telegram: 1,
    slack: 1,
    pagerduty: 1,
    syslog: 1,
    otlp: 1,
  }
  function settings(channel: Channel): S['AlertChannelSettings'] {
    const fields = saved[channel]
    let host = ''
    if (fields.webhook_url) host = new URL(fields.webhook_url).hostname
    if (fields.smtp_host) host = fields.smtp_host
    if (fields.bot_token) host = 'api.telegram.org'
    if (fields.slack_webhook_url) host = new URL(fields.slack_webhook_url).hostname
    if (fields.pagerduty_routing_key)
      host = fields.pagerduty_endpoint ? new URL(fields.pagerduty_endpoint).hostname : 'events.pagerduty.com'
    if (fields.syslog_host) host = fields.syslog_host
    if (fields.otlp_endpoint) host = new URL(fields.otlp_endpoint).hostname
    return { channel, enabled: fields.enabled, configured: Boolean(host), destination_host: host, revision: String(versions[channel]) }
  }
  function updateChannel(channel: Channel, change: Update) {
    if (change.expected_revision !== undefined && change.expected_revision !== String(versions[channel])) {
      return Promise.reject(new ProblemError({ status: 409, title: 'Delivery settings changed' }))
    }
    const next = change.remove ? { enabled: false } : { ...saved[channel], ...change }
    delete next.expected_revision
    delete next.remove
    if (JSON.stringify(next) !== JSON.stringify(saved[channel])) {
      saved[channel] = next
      versions[channel]++
    }
    return Promise.resolve(settings(channel))
  }
  return {
    read: () =>
      Promise.resolve({
        settings: settings('webhook'),
        channels: ALL_CHANNELS.map(settings),
        alerts: [
          {
            id: 'db6a7f57d976bc0fb1bcebe46f81174d1f7b7a7b8474e53224c9e54a6ba90c53',
            kind: 'temporary-exec-tcp',
            severity: 'high',
            title: 'Temporary executable followed by a TCP connection attempt',
            observed_at: '2026-11-25T14:02:11.482Z',
            evidence_ids: ['entry-02', 'entry-01'],
            delivery_state: 'delivered',
            attempts: 1,
            deliveries: [
              { channel: 'webhook', state: 'delivered', attempts: 1 },
              { channel: 'email', state: 'failed', attempts: 5 },
              { channel: 'telegram', state: 'disabled', attempts: 0 },
              { channel: 'slack', state: 'disabled', attempts: 0 },
              { channel: 'pagerduty', state: 'disabled', attempts: 0 },
              { channel: 'syslog', state: 'disabled', attempts: 0 },
              { channel: 'otlp', state: 'disabled', attempts: 0 },
            ],
          },
        ],
      }),
    update: (change) => updateChannel('webhook', { ...change, remove: change.webhook_url === '' }),
    updateChannel,
    uncertainEmails: () => Promise.resolve({ emails: [] }),
    resolveEmail: () => Promise.reject(new ProblemError({ status: 409, title: 'The email receipt is already settled' })),
  }
}
