import type { Sentence, Tone } from '../../domain/sentence'

/**
 * What the desk says of one entry: a title and an explanation from the language model, and where
 * to ask about it or read its case. Each part is absent when there is nothing to say.
 */
export interface EntryInsight {
  title?: string
  explanation?: Sentence
  askTo?: string
  caseTo?: string
}

/** What the desk says of one process of the tree: the case it belongs to and facts about it. */
export interface ProcessInsight {
  /** The case's name as the sentence of the tree prints it, such as `case 0142`. */
  caseLabel?: string
  caseTo?: string
  facts?: { label: string; value: string; tone?: Tone }[]
}

/** One step of a case's route as the overview prints it (Main:68-74). */
export interface DeskHop {
  text: string
  /** A number the step produced, such as the judge's probability. */
  value?: string
  /** The judge was not sure. */
  uncertain?: boolean
  /** The step the route ends in: what Ometsuke proposes to do. */
  action?: boolean
}

/** A case waiting for a seal, as the overview's desk shows it (Main:60-104). */
export interface DeskCase {
  id: string
  /** Where the case is read. */
  to: string
  severity: string
  /** When the entry that opened it happened, ISO. */
  at: string
  /** The container's name as the ledger prints it. */
  container: string
  title: string
  command: string
  hops: DeskHop[]
  /** The case the page is about: the first one is framed and carries the primary action. */
  primary: boolean
}

/** What the overview says of the desk: its clause of the watch's sentence and the cases on it. */
export interface DeskOverview {
  clause: Sentence
  cases: DeskCase[]
}

/** A case waiting for a seal, as the Decisions screen lists it (Decisions:35-54). */
export interface WaitingCase {
  id: string
  /** The case's name: `Case 0142`. */
  label: string
  /** Where the case is read. */
  to: string
  /** When the entry that opened it happened, ISO. */
  at: string
  severity: string
  title: string
  command: string
  /** What the route proposes, in the mockup's words: `Isolate checkout-api`. */
  action: string
  /** The route's confidence, from 0 to 1. */
  confidence: number
  /** The judge was not sure. */
  uncertain: boolean
}

/** A case a person sealed (Decisions:66-76). */
export interface SealedCase {
  id: string
  verdict: 'approved' | 'rejected'
  /** When it was sealed, ISO. */
  at: string
  title: string
  /** The reason the person gave. */
  reason: string
  /** What was done: `Isolated payments-db`, `Nothing done`. */
  action: string
  /** Who sealed it. */
  by: string
}

/** The Decisions screen: its sentence, the cases waiting and the ones sealed lately. */
export interface DecisionsView {
  summary: Sentence
  waiting: WaitingCase[]
  sealed: SealedCase[]
}

/** What every step of a case's route says: its kind, its question and a note on the answer. */
interface StepBase {
  /** The step's kind in the label style: `Read from the event`, `Judged by jev 1.13.0`. */
  kind: string
  question: string
  note: string
}

/**
 * One step of a case's route (DecisionDetail:62-102): a question read from the event has an
 * `answer`, one put to the judge a `probability` and its bounds, and the proposed action, which
 * ends the route, a `target`.
 */
export type CaseStep = StepBase & ({ answer: string } | { probability: number; low: number; high: number } | { target: string })

/** One entry a case rests on (DecisionDetail:115-121); `n` is the number its references use. */
export interface EvidenceRow {
  n: number
  /** When it happened, ISO. */
  at?: string
  kind?: string
  /** The command line or the call, as the ledger prints it. */
  text: string
  pid?: number
  severity?: string
}

/** A question put to the language model about a case, and its answer. */
export interface CaseAnswer {
  question: string
  answer: Sentence
}

/** Where a case stands; the API may add words, which pass through as they came. */
export type CaseStatus = 'waiting' | 'sealed' | (string & {})

/** One case (DecisionDetail:25-158). */
export interface CaseView {
  id: string
  /** The case's name: `Case 0142`. */
  label: string
  /**
   * Where the case stands: `waiting` for a seal or `sealed`. A word this interface does not know
   * is shown as it came, in the neutral tone.
   */
  status: CaseStatus
  severity: string
  /** When the entry that opened it happened, ISO. */
  openedAt: string
  container: string
  host: string
  title: string
  command: string
  /** The language model's reading; its references number the evidence. */
  explanation: Sentence
  explanationNote: string
  confidence: { value: number; note: string }
  /** The graph the route belongs to. */
  graph: { label: string; to: string }
  steps: CaseStep[]
  /** How many of the explanation's claims an entry backs, and how that reads. */
  backing: { text: string; tone: Tone }
  evidence: EvidenceRow[]
  evidenceNote: string
  /** The question field's draft, the answers so far and the note under them. */
  ask: { draft: string; answers: CaseAnswer[]; note: string }
  /** The seal panel's words, the draft reason, the approving action's name and the lineage to read first. */
  seal: { note: string; reasonDraft: string; approveLabel: string; lineageTo: string }
  /**
   * Whether a person may seal the case now. The API decides it (a case waiting for its seal); the
   * interface only follows it, as it follows `canEnforce` on a policy, and offers no seal otherwise.
   */
  canSeal: boolean
  /** The seal a person gave, once the case is sealed. */
  sealed?: RecordedSeal
}

/** A seal as the audit log keeps it: the verdict, who gave it, when (ISO) and why. */
export interface RecordedSeal {
  verdict: 'approved' | 'rejected'
  by: string
  at: string
  reason: string
}

// Cases waiting on the operator. Fed by the decisions plan; the explanations and the
// seals come from the plan after it. Sealing is a person's act: nothing here seals on its own.
export interface DeskApi {
  forEntry(entryId: string): Promise<EntryInsight>
  forProcess(execId: string): Promise<ProcessInsight>
  overview(): Promise<DeskOverview>
  list(): Promise<DecisionsView>
  /** A case that does not exist rejects with a `ProblemError` of status 404. */
  case(id: string): Promise<CaseView>
  seal(id: string, verdict: 'approved' | 'rejected', reason: string): Promise<void>
  ask(id: string, question: string): Promise<CaseAnswer>
}
