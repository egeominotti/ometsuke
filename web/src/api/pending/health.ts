import type { Sentence } from '../../domain/sentence'

// Loss by stage and kernel capabilities. Fed by the live Tetragon plan.
export interface HealthApi {
  /** The health's clause of the overview's sentence: "None were lost." */
  overview(): Promise<{ clause: Sentence }>
}
