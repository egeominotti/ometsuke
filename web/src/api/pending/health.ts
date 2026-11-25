import type { Sentence, Tone } from '../../domain/sentence'

// Loss by stage and kernel capabilities. Fed by the live Tetragon plan. Every word is the agent's
// or the kernel's as the server phrased it: a screen prints it through printable().

/** One stage an event passes on its way to the ledger (Health:37-43), in the order events pass them. */
export interface HealthStage {
  stage: string
  /** What happens to an event at this stage. */
  what: string
  /** How full the stage is, or how much passed it: `64 KiB per CPU, 4 CPUs`. */
  load: string
  /** What it lost: `0`, or `3 at 13:41`. */
  lost: string
  tone: Tone
}

/** One thing the kernel can or cannot do for a policy (Health:54-58). */
export interface KernelProbe {
  name: string
  /** The helper or program type behind it, or how to turn it on. */
  note: string
  /** `available`, `missing`, `off`. */
  state: string
  tone: Tone
}

/** One row of what is known about the agent (Health:64-72); `mono` for a value the agent sent as it is. */
export interface AgentRow {
  label: string
  value: string
  mono: boolean
}

/** The Health screen (Health:30-77). */
export interface HealthView {
  summary: Sentence
  stages: HealthStage[]
  /** The kernel: its line (`Linux 6.8.0, arm64, BTF present`) and its probes. */
  kernel: { line: string; probes: KernelProbe[] }
  agent: { rows: AgentRow[]; notice: { title: string; text: string } }
}

export interface HealthApi {
  /** The health's clause of the overview's sentence: "None were lost." */
  overview(): Promise<{ clause: Sentence }>
  /** The Health screen. */
  report(): Promise<HealthView>
}
