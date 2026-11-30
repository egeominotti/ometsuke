import type { Sentence, Tone } from '../../domain/sentence'

/** How a policy stands in the kernel, in the words of the overview (Main:169-174). */
export type PolicyMode = 'enforcing' | 'watching' | 'partial' | 'not loaded'

/** One policy of the overview's list (Main:114-121). */
export interface PolicyOverviewRow {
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
  rows: PolicyOverviewRow[]
}

/**
 * How a policy stands, in the words of the Policies screen (Policies:84-90). A policy is
 * `unproven` until it has loaded (AGENTS.md hard rule 4). A standing a newer server sends and this
 * interface does not know is printed as it came.
 */
export type Standing = 'enforcing' | 'watching' | 'partly attached' | 'not loaded' | 'unproven'

/** One row of the Policies table (Policies:44-60). */
export interface PolicyRow {
  name: string
  standing: Standing | (string & {})
  /** What the policy does, in a sentence. */
  what: string
  /** How many of its hooks are in the kernel: `5 of 5`, or `not loaded yet`. */
  hooks: string
  hookNote: string
  hookTone: Tone
  /** What it did lately. */
  did: string
  memory: string
  /** The next thing to do with it, and where that is done. */
  next: { label: string; to: string }
}

/** The Policies screen: its summary sentence and the table, in the API's order (Policies:31-63). */
export interface PoliciesView {
  summary: Sentence
  rows: PolicyRow[]
}

/** One step of the proof a policy owes before it may enforce (PolicyDetail:76-87). */
export interface ProofStep {
  step: string
  note: string
  done: boolean
}

/** One hook of a policy and what it covers (PolicyDetail:89-101). */
export interface PolicyHook {
  name: string
  covers: string
  /** Whether the hook is in the kernel; the tone draws it, this word says it. */
  attached: boolean
  tone: Tone
}

/** What a watching policy would have stopped, with the time of each (PolicyDetail:103-112). */
export interface WouldHave {
  title: string
  rows: { at: string; command: string }[]
  warning?: string
}

/** One policy (PolicyDetail:25-113). */
export interface PolicyView {
  name: string
  standing: Standing | (string & {})
  description: string
  /** What the text is: its kind, hooks and length. */
  meta: string
  /** The policy as it was loaded, line by line as the API sent it. */
  text: string
  proof: ProofStep[]
  memory: string
  hooks: PolicyHook[]
  would: WouldHave
  /**
   * Whether a person may seal the switch to enforce now. The API decides it, from the standing and
   * the proof without its last step (the seal itself); the interface only follows it.
   */
  canEnforce: boolean
  /** Why it may not, when `canEnforce` is false. */
  whyNot?: string
}

/** What switching a policy to enforce will do, for the person who seals it (ConfirmEnforce:23-74). */
export interface EnforceView {
  canWatch: boolean
  name: string
  /** What the kernel does from the moment of the seal. */
  effect: string
  /** Legitimate programs that will start to fail, when the policy watched any. */
  warning?: { title: string; rows: { command: string; seen: string }[]; advice: string }
  facts: { label: string; value: string }[]
  /** Who the seal is recorded as. */
  sealedAs: string
  /** Whether a person may seal the switch now; the API decides it, as for `PolicyView`. */
  canEnforce: boolean
  /** Why it may not, when `canEnforce` is false: then it is the page's sentence and nothing is sealed. */
  whyNot?: string
  /** Whether the hub requires a single-use cosigned Four-Eyes approval ID (-require-four-eyes). */
  requireFourEyes?: boolean
}

// Tracing policies and their state in the kernel. Fed by the policies plan.
export interface PoliciesApi {
  overview(): Promise<PoliciesOverview>
  list(): Promise<PoliciesView>
  policy(name: string): Promise<PolicyView>
  enforcePreview(name: string, protectionRevision?: string): Promise<EnforceView>
  /**
   * Switches a watching policy to enforce. Only a person's seal calls it, with the reason the
   * audit log keeps (AGENTS.md hard rule 3); nothing in the interface calls it on its own.
   */
  validate(text: string): Promise<PolicyValidation>
  load(text: string, reason: string): Promise<{ name: string }>
  returnToWatching(name: string, reason: string): Promise<void>
  switchToEnforce(name: string, reason: string, protectionRevision?: string, fourEyesApprovalId?: string): Promise<void>
}

export interface PolicyValidation {
  schemaVersion: string
  name: string
  problems: { path: string; message: string }[]
  sealedAs: string
}
