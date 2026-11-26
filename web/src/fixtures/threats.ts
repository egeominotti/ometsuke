import type { components } from '../api/generated/schema'
import { LEDGER_EVENTS } from './ledger-events'

const connection = LEDGER_EVENTS[0]!
const start = LEDGER_EVENTS[1]!

export const fixtureThreats: components['schemas']['ThreatSignals'] = {
  scanned: LEDGER_EVENTS.length, window: 128, total: 1,
  signals: [{
    id: 'temporary-exec-tcp-sample', title: 'Temporary executable followed by a TCP connection attempt',
    detail: 'The ledger recorded a program start in a temporary directory and a later TCP connect hook for the same execution on the same host. Review the program’s origin and expected network use.',
    activity: 'connections', target: start.process.binary, observed_at: connection.at,
    evidence: [{ entry_id: start.id, label: 'Program start' }, { entry_id: connection.id, label: 'TCP connect observation' }],
  }],
}
