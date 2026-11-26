// The audit log of seals and changes. Fed by the policies plan; seals come from the plan after the
// decisions plan. It is a record: entries are only ever added, and nothing in the interface writes
// one. Every word is the server's: a screen prints it through printable().

/**
 * Who decided: a person approved or rejected the proposal, or Ometsuke did it by itself, which never
 * includes killing, isolating or enforcing (AuditLog:57). Only a person seals.
 */
export type AuditVerdict = 'approved' | 'rejected' | 'machine'

/** One entry of the audit log (AuditLog:43-52). */
export interface AuditRow {
  /** When, as an ISO time; printed as the day and the second in UTC. */
  at: string
  verdict: AuditVerdict
  /** What changed: `Isolated a container`. */
  what: string
  /** What it changed: `payments-db 71e0c3aa90f2`. */
  target: string
  /** The reason given with the seal, or why Ometsuke did it. */
  reason: string
  /** Who sealed it, or `Ometsuke`. */
  by: string
}

export interface AuditApi {
  /** The entries, in the order the server keeps them; the screen does not sort them. */
  entries(): Promise<{ rows: AuditRow[] }>
  /** The path of every record as JSON lines, oldest first, which the page offers as a download; it asks nothing. */
  exportTo(): string
}
