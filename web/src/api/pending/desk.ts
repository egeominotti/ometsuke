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

// Cases waiting on the operator. Fed by the decisions plan; the explanations and the
// seals come from the plan after it.
export interface DeskApi {
  forEntry(entryId: string): Promise<EntryInsight>
  forProcess(execId: string): Promise<ProcessInsight>
  overview(): Promise<DeskOverview>
}
