import type { HealthApi, HealthView, KernelProbe } from '../api/pending/health'
import type { Tone } from '../domain/sentence'

/** The minute the kernel buffer filled (Health:30, 90). */
const LOST_AT = '2026-11-25T13:41:00Z'
const NONE = { count: 0, at: null }

const probe = (name: string, note: string, state: string, tone: Tone): KernelProbe => ({ name, note, state, tone })

/** The Health screen (Health:30, 52, 65-75, 90-102), word for word. */
export const HEALTH: HealthView = {
  summary: [
    'Tetragon is connected and keeping up. ',
    { at: LOST_AT, text: '3 events were lost at {at}', tone: 'warning' },
    ', when the kernel buffer filled for a moment. What you see for that minute is incomplete.',
  ],
  stages: [
    {
      stage: 'Kernel ring buffer',
      what: 'Programs in the kernel write here. When it is full the event is dropped.',
      load: '64 KiB per CPU, 4 CPUs',
      lost: { count: 3, at: LOST_AT },
      tone: 'warning',
    },
    { stage: 'Agent queue', what: 'Tetragon reads the buffer into its own queue.', load: '65,535 slots', lost: NONE, tone: 'success' },
    {
      stage: 'Missing process data',
      what: 'An event waits briefly for the details of its process, then goes out without them.',
      load: '12 sent incomplete',
      lost: NONE,
      tone: 'success',
    },
    {
      stage: 'Stream to Ometsuke',
      what: 'Each listener has a queue. A slow listener loses events without slowing the kernel.',
      load: '10,000 slots, 2% used',
      lost: NONE,
      tone: 'success',
    },
    { stage: 'Ometsuke ledger', what: 'Written to the local database.', load: '6,180 in 15 minutes', lost: NONE, tone: 'success' },
  ],
  kernel: {
    line: 'Linux 6.8.0, arm64, BTF present',
    probes: [
      probe('Kill a process', 'signal helper', 'available', 'success'),
      probe('Refuse a security hook', 'fmod_ret on security_ functions', 'available', 'success'),
      probe('Refuse a system call', 'override helper', 'missing', 'danger'),
      probe('LSM programs', 'add bpf to lsm= at boot to enable', 'off', 'warning'),
      probe('Many hooks at once', 'kprobe multi', 'available', 'success'),
      probe('Large programs', 'needed for most filters', 'available', 'success'),
    ],
  },
  agent: {
    version: 'Tetragon 1.8.0',
    socket: 'unix:///var/run/tetragon/tetragon.sock',
    connectedSince: '2026-11-25T06:12:40Z',
    rows: [
      { label: 'Process cache', value: '4,212 of 65,536, no evictions', mono: true },
      { label: 'Parents not found', value: '12 today', mono: true },
      { label: 'Ancestors', value: 'On for exec and policy events', mono: false },
      { label: 'Policies kept by', value: 'Ometsuke, reloaded after a restart', mono: false },
    ],
    notice: {
      title: 'Anyone who can open this socket can change kernel policy',
      text: 'Tetragon does not ask who is calling. Ometsuke listens on 127.0.0.1 only for the same reason.',
    },
  },
}

/** The health's clause of the Overview mockup (Main:32), and the Health screen. */
export const fixtureHealth: HealthApi = {
  overview: () => Promise.resolve({ clause: [{ tone: 'success', text: 'None were lost.' }] }),
  report: () => Promise.resolve(HEALTH),
}
