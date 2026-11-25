/** The areas that can answer that their source is not configured. */
export type Area = 'decisions' | 'graphs' | 'policies' | 'health' | 'audit' | 'settings' | 'agent'

/** Why an area has nothing to show, in the server's words: the heading and what to set. Event-free, but printed through `printable()`. */
export interface Why {
  heading: string
  text: string
}

/** Every colour role a tag, a mark or a sentence may take; one vocabulary for all of them. */
export type Tone = 'danger' | 'warning' | 'info' | 'live' | 'success'

/** A tone, or the quiet grey of what is not in use: a status word and the share bar's `no` take it. */
export type ToneOrMuted = Tone | 'muted'

export type Part =
  | string
  | { strong: string }
  | { code: string }
  | { tone: Tone; text: string }
  /**
   * A phrase that names a time: `text` with `{at}` where the time goes, `at` an ISO time the
   * interface prints as hours and minutes in UTC (`13:41`), in `tone` when it has one. One part,
   * so the phrase stays one piece of text: `{ at, text: '3 events were lost at {at}', tone: 'warning' }`.
   */
  | { at: string; text: string; tone?: Tone }
  | { link: string; to: string; code?: boolean }
  | { ref: number }

/** A sentence a view model carries; a screen renders it with `RichText`. It never carries a colour. */
export type Sentence = Part[]
