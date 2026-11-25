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

// Cases waiting on the operator. Fed by the decisions plan; the explanations and the
// seals come from the plan after it.
export interface DeskApi {
  forEntry(entryId: string): Promise<EntryInsight>
  forProcess(execId: string): Promise<ProcessInsight>
}
