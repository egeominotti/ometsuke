import { ProblemError, type ConsoleClient } from '../api/client'

/** Only the hostname and revision enter a response. */
export function fixtureAlerts(): ConsoleClient['alerts'] {
  let destination = 'https://notify.example.test/receiver'
  let version = 1
  let settings = { enabled: true, destination_host: new URL(destination).hostname, revision: String(version) }
  return {
    read: () => Promise.resolve({
      settings,
      alerts: [{
        id: 'db6a7f57d976bc0fb1bcebe46f81174d1f7b7a7b8474e53224c9e54a6ba90c53', kind: 'temporary-exec-tcp', severity: 'high',
        title: 'Temporary executable followed by a TCP connection attempt', observed_at: '2026-11-25T14:02:11.482Z',
        evidence_ids: ['entry-02', 'entry-01'], delivery_state: 'delivered', attempts: 1,
      }],
    }),
    update: (change) => {
      if (change.expected_revision !== undefined && change.expected_revision !== settings.revision) {
        return Promise.reject(new ProblemError({ status: 409, title: 'Delivery settings changed' }))
      }
      const updated = change.webhook_url ?? destination
      if (updated !== destination || settings.enabled !== change.enabled) {
        const hostname = updated && new URL(updated).hostname
        destination = updated
        version++
        settings = { enabled: change.enabled, destination_host: hostname, revision: String(version) }
      }
      return Promise.resolve(settings)
    },
  }
}
