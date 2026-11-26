import { execFile } from 'node:child_process'
import { randomUUID } from 'node:crypto'
import { copyFile, mkdtemp, readFile, rm, writeFile } from 'node:fs/promises'
import { createServer } from 'node:http'
import { type AddressInfo } from 'node:net'
import { join } from 'node:path'
import { promisify } from 'node:util'
import { expect } from '@playwright/test'

const exec = promisify(execFile)

interface Policy {
  name: string; mode: string; state: string
  stats?: { action_counters?: { monitor_override?: string; override?: string }; actionCounters?: { monitorOverride?: string; override?: string } }
}

async function policies() {
  const { stdout } = await exec('sudo', ['-n', 'tetra', 'tracingpolicy', 'list', '-o', 'json'])
  return (JSON.parse(stdout) as { policies?: Policy[] }).policies ?? []
}

export async function livePolicy(name: string) {
  const policy = (await policies()).find((p) => p.name === name)
  if (!policy) return undefined
  const snake = policy.stats?.action_counters
  const camel = policy.stats?.actionCounters
  return { mode: policy.mode, state: policy.state, withheld: Number(snake?.monitor_override ?? camel?.monitorOverride ?? 0), enforced: Number(snake?.override ?? camel?.override ?? 0) }
}

export async function isolatedHost(run: (host: {
  target: string; watcher: string; base: string; operatorToken: string; own: (name: string) => Promise<void>; connect: (matching: boolean) => Promise<void>
}) => Promise<void>) {
  const bin = process.env.OMETSUKE_BIN
  if (!bin) throw new Error('The binary project must build Ometsuke before the live test.')
  const dir = await mkdtemp('/var/tmp/ometsuke-browser-')
  const target = join(dir, 'client')
  const suffix = randomUUID().slice(0, 12)
  const unit = 'ometsuke-browser-' + suffix
  const watcher = 'browser-connect-' + suffix
  const log = join(dir, 'private.log')
  const owned = new Set<string>()
  const listener = createServer((_request, response) => { response.writeHead(204).end() })
  const reserve = createServer()
  const failures: unknown[] = []
  let started = false
  try {
    await copyFile('/usr/bin/python3', target)
    await writeFile(log, '', { mode: 0o600 })
    await new Promise<void>((done) => listener.listen(0, '127.0.0.1', done))
    const port = (listener.address() as AddressInfo).port
    await new Promise<void>((done) => reserve.listen(0, '127.0.0.1', done))
    const consolePort = (reserve.address() as AddressInfo).port
    await new Promise<void>((done) => reserve.close(() => done()))
    const base = 'http://127.0.0.1:' + String(consolePort)
    const filter = ['process_exec', 'process_kprobe'].map((kind) => '(' + kind + ' != null && ' + kind + '.process.binary == ' + JSON.stringify(target) + ')').join(' || ')
    await exec('sudo', ['-n', 'systemd-run', '--quiet', '--unit=' + unit, '--property=RuntimeMaxSec=240', '--property=NoNewPrivileges=yes',
      '--property=UMask=0077', '--property=RuntimeDirectory=' + unit, '--property=StandardOutput=null', '--property=StandardError=append:' + log,
      '/usr/bin/env', '-i', 'PATH=/usr/local/bin:/usr/bin:/bin', bin, '-config', process.env.OMETSUKE_LAB_MODEL_CONFIG ?? '/run/ometsuke-dashboard-preview/model.env',
      '-data', '/run/' + unit + '/ledger', '-listen', '127.0.0.1:' + String(consolePort), '-docker', 'off',
      '-operator', 'Browser lab operator', '-tetragon', 'unix:///var/run/tetragon/tetragon.sock', '-tetragon-filter', filter])
    started = true
    let token = ''
    await expect.poll(async () => {
      const content = await readFile(log, 'utf8')
      token = /#k=([A-Za-z0-9_-]+)/u.exec(content)?.[1] ?? ''
      if (!token) return false
      try { return (await fetch(base + '/api/v1/agent')).ok } catch { return false }
    }, { message: 'isolated console started', timeout: 12_000 }).toBe(true)
    await run({ target, watcher, base, operatorToken: token,
      own: async (name) => {
        if (!/^(?:protect-connect-[0-9a-f]{16}|browser-connect-[0-9a-f-]{12})$/u.test(name) || await livePolicy(name)) throw new Error('The test policy name is unavailable.')
        owned.add(name)
      },
      connect: async (matching) => {
        const result = await exec(matching ? target : '/usr/bin/python3', ['-c',
          'import sys,urllib.request; print(urllib.request.build_opener(urllib.request.ProxyHandler({})).open(sys.argv[1],timeout=3).status)',
          'http://127.0.0.1:' + String(port)])
        expect(result.stdout.trim()).toBe('204')
      },
    })
  } catch (err) { failures.push(err) } finally {
    if (started) await exec('sudo', ['-n', 'systemctl', 'stop', unit]).catch((err: unknown) => failures.push(err))
    for (const name of owned) {
      try {
        if (await livePolicy(name)) await exec('sudo', ['-n', 'tetra', 'tracingpolicy', 'delete', name])
        expect(await livePolicy(name)).toBeUndefined()
      } catch (err) { failures.push(err) }
    }
    listener.close()
    reserve.close()
    await rm(dir, { recursive: true, force: true })
  }
  if (failures.length === 1) throw failures[0]
  if (failures.length) throw new AggregateError(failures, 'The isolated live test or cleanup failed.')
}
