// The agent connection: the top bar's filter and the first run's socket. Fed by the live Tetragon plan.
export interface AgentApi {
  /** The expression Tetragon is filtering with. */
  filter(): Promise<string>
  /** Connects to the Tetragon agent at `socket`, such as `unix:///var/run/tetragon/tetragon.sock`. */
  connect(socket: string): Promise<void>
}
