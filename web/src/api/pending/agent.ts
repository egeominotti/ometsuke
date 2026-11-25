// The agent connection shown in the top bar. Fed by the live Tetragon plan.
export interface AgentApi {
  /** The expression Tetragon is filtering with. */
  filter(): Promise<string>
}
