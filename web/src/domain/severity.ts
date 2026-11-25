import type { Tone } from './sentence'

export interface SeverityLook {
  tone: Extract<Tone, 'danger' | 'warning' | 'info'>
  filled: boolean
}

/** How a severity is drawn. Critical is the only filled one; a word this interface does not know reads as info. */
export function severityLook(s: string): SeverityLook {
  switch (s) {
    case 'critical':
      return { tone: 'danger', filled: true }
    case 'high':
      return { tone: 'danger', filled: false }
    case 'medium':
      return { tone: 'warning', filled: false }
    default:
      return { tone: 'info', filled: false }
  }
}

/**
 * The order the contract documents, low 1 to critical 4; an unknown word is 0. Known debt: this
 * copies the ordering of the server's severity so the process tree can join marks in the browser
 * (decision 10); the later read-performance plan moves that aggregate server-side.
 */
export function severityRank(s: string): number {
  return ['low', 'medium', 'high', 'critical'].indexOf(s) + 1
}
