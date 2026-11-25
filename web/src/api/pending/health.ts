import type { Sentence, Tone } from '../../domain/sentence'

// Loss by stage and kernel capabilities. Fed by the live Tetragon plan. Counts are numbers and
// times ISO strings, which the screen formats; every word is the agent's or the kernel's as the
// server phrased it, and a screen prints it through printable().

/** One stage an event passes on its way to the ledger (Health:37-43), in the order events pass them. */
export interface HealthStage {
  stage: string
  /** What happens to an event at this stage. */
  what: string
  /** How full the stage is, or how much passed it: `64 KiB per CPU, 4 CPUs`. */
  load: string
  /** How many events it lost, and when it last lost one (an ISO time; null when it lost none). */
  lost: { count: number; at: string | null }
  tone: Tone
}

/** One thing the kernel can or cannot do for a policy (Health:54-58). */
export interface KernelProbe {
  name: string
  /** The helper or program type behind it, or how to turn it on. */
  note: string
  /** `available`, `missing` or `unknown`; the fixture also draws the mockup's `off`. */
  state: string
  tone: Tone
}

/** One more row of what is known about the agent (Health:68-72); `mono` for a value the agent sent as it is. */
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
  agent: AgentView
}

/** The agent (Health:62-77): its version, its socket, since when it is connected, and what else it reports. */
export interface AgentView {
  /** `Tetragon 1.8.0`. */
  version: string
  /** `unix:///var/run/tetragon/tetragon.sock`. */
  socket: string
  /** An ISO time; absent before the first connection. */
  connectedSince?: string
  rows: AgentRow[]
  notice: { title: string; text: string }
}

export interface HealthApi {
  /** The health's clause of the overview's sentence: "None were lost." */
  overview(): Promise<{ clause: Sentence }>
  /** The Health screen. */
  report(): Promise<HealthView>
}
