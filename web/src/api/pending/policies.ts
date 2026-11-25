import type { Sentence } from '../../domain/sentence'

/** How a policy stands in the kernel, in the words of the overview (Main:169-174). */
export type PolicyMode = 'enforcing' | 'watching' | 'partial' | 'not loaded'

/** One policy of the overview's list (Main:114-121). */
export interface PolicyRow {
  name: string
  /** Where the policy is read. */
  to: string
  /** A standing a newer server sends and this interface does not know is printed as it came. */
  mode: PolicyMode | (string & {})
  /** What it did lately, or why it is not loaded. */
  note: string
}

/** What the overview says of the policies: its clause of the watch's sentence and the list. */
export interface PoliciesOverview {
  clause: Sentence
  rows: PolicyRow[]
}

// Tracing policies and their state in the kernel. Fed by the policies plan.
export interface PoliciesApi {
  overview(): Promise<PoliciesOverview>
}
