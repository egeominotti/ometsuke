import type { Sentence } from '../../domain/sentence'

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

// Cases waiting on the operator. Fed by the decisions plan; the explanations and the
// seals come from the plan after it.
export interface DeskApi {
  forEntry(entryId: string): Promise<EntryInsight>
}
