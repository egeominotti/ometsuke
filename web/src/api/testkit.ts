import type { Why } from './client'
import type { components } from './generated/schema'

type S = components['schemas']

/** One entry for tests; any field may be overridden. */
export function makeEntry(id: string, over: Partial<S['Entry']> = {}): S['Entry'] {
  return {
    id,
    at: '2026-11-25T14:02:11.48Z',
    node: 'node-1',
    kind: 'exec',
    severity: 'low',
    process: {
      exec_id: `exec-${id}`,
      parent_exec_id: '',
      pid: 100,
      uid: 0,
      auid: null,
      binary: '/usr/bin/true',
      args: '',
      cwd: '',
      container_id: '',
      in_init_tree: false,
      started: null,
      exited: null,
      exit_signal: '',
      exit_status: null,
      replaced_by: null,
    },
    hook: '',
    args: [],
    policy: '',
    tags: [],
    action: '',
    gaps: [],
    exit_signal: '',
    exit_status: null,
    ...over,
  }
}

type Listener = (event: { data?: string }) => void

/** A stand-in for `EventSource` that tests drive by hand. */
export class FakeEventSource {
  static instances: FakeEventSource[] = []
  readonly url: string
  readyState = 0
  closed = false
  private readonly listeners = new Map<string, Listener[]>()

  constructor(url: string) {
    this.url = url
    FakeEventSource.instances.push(this)
  }

  static reset(): void {
    FakeEventSource.instances = []
  }

  static open = (url: string): EventSource => new FakeEventSource(url) as unknown as EventSource

  addEventListener(type: string, listener: Listener): void {
    this.listeners.set(type, [...(this.listeners.get(type) ?? []), listener])
  }

  close(): void {
    this.readyState = 2
    this.closed = true
  }

  emit(type: string, data?: string): void {
    for (const listener of this.listeners.get(type) ?? []) listener({ data })
  }

  /** The connection is established. */
  opens(): void {
    this.readyState = 1
    this.emit('open')
  }

  /** A connection error; `gone` means the browser gave up and closed the source. */
  fails(gone: boolean): void {
    this.readyState = gone ? 2 : 0
    this.emit('error')
  }

  entry(e: S['Entry']): void {
    this.emit('entry', JSON.stringify(e))
  }
}

/** The words of an area that is not configured, as the server sends them (contract section 2), for tests. */
export const NOT_CONNECTED: Why = {
  heading: 'Not connected to Tetragon',
  text: 'Start Ometsuke with -tetragon unix:///var/run/tetragon/tetragon.sock, or connect from the first run screen. Nothing is enforced from here until then.',
}
