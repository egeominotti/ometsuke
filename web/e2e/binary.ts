/* The binary as a fixture, modelled on `e2e/process_test.go`: each test starts its own process on
   a free loopback port and a fresh data directory, waits until the API answers, and stops it with
   SIGINT at the end. The page's base URL is that process, so `page.goto('/events')` opens the
   embedded console exactly as an operator would. */
import { type ChildProcess, spawn } from 'node:child_process'
import { copyFile, mkdtemp, rm, writeFile } from 'node:fs/promises'
import { createServer, type AddressInfo } from 'node:net'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { test as base } from '@playwright/test'
import { type Guard, guardPage } from './guard.ts'
import { CHECKOUT, LAB, METRICS_CAPTURE, REPO } from './paths.ts'

export { expect } from '@playwright/test'

/** What the binary replays: a recording (the checkout story by default) and `-replay-speed`. */
export interface Replay {
  /** Synthetic overrides for this child process only. */
  env?: Record<string, string>
  firstRun?: boolean
  file?: string
  speed?: number
  /** A recording written for the test, one event per line, in place of `file`. */
  lines?: string[]
  /** The `.containers.json` sidecar to copy beside the written recording. */
  sidecar?: string
  /** The sidecar's content, written beside the recording in place of `sidecar`: the containers by ID. */
  containers?: Record<string, { name: string; image: string }>
  /**
   * Read a live agent instead: the fake Tetragon sends `file` (the lab recording by default) on
   * every stream and serves the lab's metrics, and the binary gets `-tetragon` and `-tetragon-metrics`.
   */
  live?: boolean
}

/** The running console. */
export interface Console {
  /** Available to tests that connect from the first-run form. */
  socket?: string
  /** Its origin, `http://127.0.0.1:<port>`. */
  base: string
  /** Stops the process with SIGINT, as an operator's Ctrl-C would. */
  stop(): Promise<void>
  /** Starts it again on the same port and data directory, and waits until the API answers. */
  start(): Promise<void>
  /** The one-time link the running process printed to standard error: `<base>/#k=<token>`. */
  link(): string
}

const READY_WITHIN = 5_000
const STOP_WITHIN = 5_000
const ATTEMPTS = 3

/** A loopback port that was free a moment ago: listen on port 0, read it, close. */
async function freePort(): Promise<number> {
  const server = createServer()
  await new Promise<void>((resolve, reject) => {
    server.once('error', reject)
    server.listen(0, '127.0.0.1', resolve)
  })
  const { port } = server.address() as AddressInfo
  await new Promise<void>((resolve) => server.close(() => resolve()))
  return port
}

function testEnvironment(extra: Record<string, string>): NodeJS.ProcessEnv {
  const inherited = Object.entries(process.env).filter(([key]) => !/^(OMETSUKE_|ANTHROPIC_|OPENAI_|GOOGLE_|GEMINI_|OLLAMA_|TYPESAFE_|LIQUID_)/.test(key))
  return { ...Object.fromEntries(inherited), ...extra }
}

/** One run of the binary. */
class Run {
  readonly child: ChildProcess
  readonly exited: Promise<void>
  stderr = ''

  constructor(bin: string, args: string[], env: NodeJS.ProcessEnv) {
    this.child = spawn(bin, args, { env, stdio: ['ignore', 'ignore', 'pipe'] })
    this.child.stderr?.setEncoding('utf8').on('data', (chunk: string) => (this.stderr += chunk))
    this.exited = new Promise((resolve) => this.child.once('exit', () => resolve()))
  }

  get running(): boolean {
    return this.child.exitCode === null && this.child.signalCode === null
  }

  /** Whether this run said it listens on `address` (`127.0.0.1:7070`): the port is its own. */
  listensOn(address: string): boolean {
    return this.stderr.includes(`msg=listening addr=${address}`)
  }

  /**
   * Polls `GET /api/v1/entries` until it answers 200 from this run; false if the process exited
   * first or time ran out. A 200 counts only while this process is alive and has said it listens
   * on the port: a port free a moment ago may be another test's binary by now.
   */
  async ready(origin: string): Promise<boolean> {
    const deadline = Date.now() + READY_WITHIN
    const address = new URL(origin).host
    while (Date.now() < deadline && this.running) {
      try {
        const response = await fetch(`${origin}/api/v1/entries`, { signal: AbortSignal.timeout(1_000) })
        await response.body?.cancel()
        if (response.status === 200 && this.running && this.listensOn(address)) return true
      } catch {
        // Not listening yet.
      }
      await new Promise((resolve) => setTimeout(resolve, 25))
    }
    return false
  }

  /** SIGINT, then SIGKILL after five seconds. False when it had to be killed. */
  async stop(): Promise<boolean> {
    if (!this.running) return true
    this.child.kill('SIGINT')
    const late = new Promise<'late'>((resolve) => setTimeout(() => resolve('late'), STOP_WITHIN))
    if ((await Promise.race([this.exited, late])) !== 'late') return true
    this.child.kill('SIGKILL')
    await this.exited
    return false
  }
}

/** The fake Tetragon of a live test: its socket, its metrics, and how to stop it. */
interface FakeTetragon {
  socket: string
  metrics: string
  stop(): Promise<void>
}

/** Starts the fake Tetragon on a socket in `dir` (kept short: a socket path has a small limit). */
async function startFakeTetragon(dir: string, recording: string): Promise<FakeTetragon> {
  const bin = process.env.OMETSUKE_FAKE_TETRAGON
  if (bin === undefined) throw new Error('OMETSUKE_FAKE_TETRAGON is not set: run the binary project, whose global setup builds it')
  const child = spawn(bin, ['-socket', join(dir, 't.sock'), '-recording', recording, '-metrics', METRICS_CAPTURE], {
    cwd: REPO,
    stdio: ['pipe', 'pipe', 'inherit'],
  })
  const exited = new Promise<void>((resolve) => child.once('exit', () => resolve()))
  const line = await new Promise<string>((resolve, reject) => {
    let out = ''
    child.stdout.setEncoding('utf8').on('data', (chunk: string) => {
      out += chunk
      if (out.includes('\n')) resolve(out.split('\n')[0] ?? '')
    })
    child.once('exit', () => reject(new Error('the fake Tetragon exited before it answered')))
  })
  const { socket, metrics } = JSON.parse(line) as { socket: string; metrics: string }
  return {
    socket,
    metrics,
    stop: async () => {
      child.kill('SIGINT')
      await exited
    },
  }
}

/** The binary of one test: its port, its data directory, and every run's standard error. */
class Binary {
  port = 0
  run: Run | undefined
  log = ''
  late = false

  private readonly bin: string
  /** Every flag but `-listen`: the data directory, the recording and its speed. */
  private readonly args: string[]

  private readonly env: NodeJS.ProcessEnv

  constructor(bin: string, args: string[], env: Record<string, string>) {
    this.env = testEnvironment(env)
    this.bin = bin
    this.args = args
  }

  get base(): string {
    return `http://127.0.0.1:${String(this.port)}`
  }

  /** Starts on `port`; true once the API answers, false (stopped) when it did not. */
  private async launch(port: number): Promise<boolean> {
    const run = new Run(this.bin, ['-listen', `127.0.0.1:${String(port)}`, ...this.args], this.env)
    this.port = port
    this.run = run
    const ok = await run.ready(this.base)
    if (!ok) await this.stop()
    return ok
  }

  /** The first start: a port free a moment ago can be taken before the binary binds it, so another is tried. */
  async first(): Promise<void> {
    for (let attempt = 1; attempt <= ATTEMPTS; attempt++) {
      if (await this.launch(await freePort())) return
      if (!this.log.includes('address already in use')) break
    }
    throw new Error(`ometsuke did not answer within ${String(READY_WITHIN)} ms`)
  }

  /** The link the current run printed; it is printed before the run says it listens. */
  link(): string {
    const links = [...(this.run?.stderr ?? '').matchAll(/^Open the console: (http:\/\/\S+)$/gm)].map((m) => m[1])
    if (links.length !== 1 || links[0]?.startsWith(`${this.base}/#k=`) !== true) {
      throw new Error(`want one console link for ${this.base} on standard error, got ${String(links.length)}`)
    }
    return links[0]
  }

  async again(): Promise<void> {
    if (!(await this.launch(this.port))) throw new Error(`ometsuke did not answer again within ${String(READY_WITHIN)} ms`)
  }

  async stop(): Promise<void> {
    const run = this.run
    if (run === undefined) return
    if (!(await run.stop())) this.late = true
    this.log += `--- run on port ${String(this.port)}\n${run.stderr}`
    this.run = undefined
  }
}

export const test = base.extend<{ replay: Replay; console: Console; guard: Guard }>({
  replay: [{}, { option: true }],

  // The second argument is Playwright's `use`, named so the React hooks rule leaves it alone.
  console: async ({ replay }, provide, info) => {
    const bin = process.env.OMETSUKE_BIN
    if (bin === undefined) throw new Error('OMETSUKE_BIN is not set: run the binary project, whose global setup builds it')
    const dir = await mkdtemp(join(tmpdir(), 'ometsuke-e2e-'))
    let recording = replay.file ?? CHECKOUT
    if (replay.lines !== undefined) {
      recording = join(dir, 'recording.jsonl')
      await writeFile(recording, replay.lines.map((line) => `${line}\n`).join(''))
      if (replay.containers !== undefined) await writeFile(`${recording}.containers.json`, JSON.stringify(replay.containers))
      else if (replay.sidecar !== undefined) await copyFile(replay.sidecar, `${recording}.containers.json`)
    }
    let fake: FakeTetragon | undefined
    let fakeDir: string | undefined
    const args = ['-data', join(dir, 'data')]
    if (replay.live === true) {
      fakeDir = await mkdtemp('/tmp/omft-')
      fake = await startFakeTetragon(fakeDir, replay.file ?? LAB)
      if (!replay.firstRun) args.push('-tetragon', fake.socket)
      args.push('-tetragon-metrics', fake.metrics, '-docker', 'off')
    } else if (!replay.firstRun) {
      args.push('-replay', recording)
      if (replay.speed !== undefined) args.push('-replay-speed', String(replay.speed))
    }
    const binary = new Binary(bin, args, replay.env ?? {})
    try {
      await binary.first()
      await provide({ ...(fake && { socket: fake.socket }), base: binary.base, stop: () => binary.stop(), start: () => binary.again(), link: () => binary.link() })
    } finally {
      await binary.stop()
      await fake?.stop()
      if (fakeDir !== undefined) await rm(fakeDir, { recursive: true, force: true })
      if (info.status !== info.expectedStatus || binary.late) {
        await info.attach('ometsuke stderr', { body: binary.log.replace(/#k=[A-Za-z0-9_-]+/g, '#k=[redacted]'), contentType: 'text/plain' })
      }
      await rm(dir, { recursive: true, force: true })
    }
    if (binary.late) throw new Error(`ometsuke did not exit within ${String(STOP_WITHIN)} ms of SIGINT`)
  },

  // Every page opens the test's own process.
  baseURL: async ({ console }, provide) => {
    await provide(console.base)
  },

  // Every test fails on a console error, an uncaught exception, a CSP violation or a request to
  // another origin, unless it names the error it expects.
  guard: [
    async ({ page, console }, provide) => {
      const guard = await guardPage(page, console.base)
      await provide(guard)
      await guard.check()
    },
    { auto: true },
  ],
})
