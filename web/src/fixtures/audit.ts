import type { AuditApi, AuditRow, AuditVerdict } from '../api/pending/audit'

const entry = (verdict: AuditVerdict, at: string, what: string, target: string, reason: string, by: string): AuditRow => ({
  at,
  verdict,
  what,
  target,
  reason,
  by,
})

/**
 * The Audit log mockup (AuditLog:75-83), word for word and in its order: the fifth entry is later
 * than the fourth, as the mockup has it, and the screen does not sort.
 */
export const AUDIT: { rows: AuditRow[] } = {
  rows: [
    entry('machine', '2026-11-25T14:02:11Z', 'Opened case 0142', 'graph exec-in-container, revision 7', 'Route confidence 0.94', 'Ometsuke'),
    entry(
      'machine',
      '2026-11-25T06:12:41Z',
      'Loaded 5 policies again after Tetragon restarted',
      'tmp-binary-connect and 4 more',
      'Kept copies were reloaded',
      'Ometsuke',
    ),
    entry('approved', '2026-11-24T22:18:05Z', 'Isolated a container', 'payments-db 71e0c3aa90f2', 'Not expected in a database container.', 'Operator'),
    entry(
      'rejected',
      '2026-11-24T16:02:47Z',
      'Rejected the kill proposed in case 0139',
      'pid 44817, /usr/bin/rsync',
      'Known backup job.',
      'Operator',
    ),
    entry('machine', '2026-11-24T16:05:10Z', 'Drafted a policy from case 0139', 'ssh-key-read-guard, unproven', 'Asked for by Operator', 'Ometsuke'),
    entry('approved', '2026-11-23T09:40:22Z', 'Killed a process', 'pid 40112, /bin/sh', 'Same campaign as case 0131.', 'Operator'),
    entry('approved', '2026-11-21T08:15:00Z', 'Switched a policy to enforce', 'tmp-binary-connect', 'Seven clean days in watch mode.', 'Operator'),
    entry('approved', '2026-11-18T10:31:09Z', 'Loaded a policy in watch mode', 'shadow-write-guard', 'First load after schema check.', 'Operator'),
    entry(
      'rejected',
      '2026-11-17T17:44:36Z',
      'Refused to switch a policy to enforce',
      'etc-file-integrity',
      'One hook is missing on this kernel.',
      'Night shift',
    ),
  ],
}

export const fixtureAudit: AuditApi = {
  entries: () => Promise.resolve(AUDIT),
  exportTo: () => '/api/v1/audit/export',
}
