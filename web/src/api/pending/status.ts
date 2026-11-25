import type { Tone } from '../../domain/sentence'

/** A reading of the top bar: the words as printed, and the tone of the colour that carries them. */
export interface Reading {
  text: string
  tone: Tone
}

/**
 * What the top bar shows. A field without a source is absent and the bar says "not available".
 * Over HTTP none is set; the top bar takes the host from the newest entry, and the readings follow
 * with the live Tetragon plan.
 */
export interface Instruments {
  host?: string
  tetragon?: Reading
  lost?: Reading
  enforcing?: string
  budget?: string
  /** Cases waiting for a seal: the badge of Decisions in the sidebar. */
  waiting?: number
}

export interface StatusApi {
  instruments(signal?: AbortSignal): Promise<Instruments>
}
