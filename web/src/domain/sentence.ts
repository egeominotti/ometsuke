/** The areas whose backend does not exist yet. */
export type Area = 'decisions' | 'graphs' | 'policies' | 'health' | 'audit' | 'settings' | 'agent'

/** Every colour role a tag, a mark or a sentence may take; one vocabulary for all of them. */
export type Tone = 'danger' | 'warning' | 'info' | 'live' | 'success'

export type Part =
  | string
  | { strong: string }
  | { code: string }
  | { tone: Tone; text: string }
  | { link: string; to: string; code?: boolean }
  | { ref: number }

/** A sentence a view model carries; a screen renders it with `RichText`. It never carries a colour. */
export type Sentence = Part[]
