import { ProblemError } from '../api/client'
import type { EnforceView, PoliciesApi, PoliciesView, PolicyMode, PolicyOverviewRow, PolicyRow, PolicyView } from '../api/pending/policies'
import type { Tone } from '../domain/sentence'

const overviewRow = (name: string, mode: PolicyMode, note: string): PolicyOverviewRow => ({ name, to: `/policies/${name}`, mode, note })

/** The policy every screen of the mockups is about. */
export const SHADOW_WRITE_GUARD = 'shadow-write-guard'

const row = (
  name: string,
  standing: PolicyRow['standing'],
  what: string,
  [hooks, hookNote, hookTone]: [string, string, Tone],
  did: string,
  memory: string,
  next: string,
): PolicyRow => ({ name, standing, what, hooks, hookNote, hookTone, did, memory, next: { label: next, to: `/policies/${name}` } })

/** The Policies screen (Policies:31, 93-98), word for word. */
export const POLICIES: PoliciesView = {
  summary: [
    'Six policies are known to this host. ',
    { strong: 'One enforces' },
    ', two watch, one is only partly attached, one failed to load, and one has never been loaded.',
  ],
  rows: [
    row(
      'tmp-binary-connect',
      'enforcing',
      'Kills a process started from /tmp or /dev/shm that connects to port 4444 or 1337.',
      ['1 of 1', 'tcp_connect', 'success'],
      'Killed 2 processes today',
      '212 kB',
      'Return it to watching',
    ),
    row(
      SHADOW_WRITE_GUARD,
      'watching',
      'Refuses writes to /etc/shadow from anything but passwd and usermod.',
      ['5 of 5', 'all attached', 'success'],
      'Would have refused 3 writes',
      '1.1 MB',
      'Review it for enforce',
    ),
    row(
      'container-exec-watch',
      'watching',
      'Records every program started inside a container. It has no actions to enforce.',
      ['1 of 1', 'sched_process_exec', 'success'],
      '1,284 entries, no actions',
      '96 kB',
      'Open',
    ),
    row(
      'etc-file-integrity',
      'partly attached',
      'Records changes under /etc.',
      ['4 of 5', 'security_file_truncate is not in this kernel', 'warning'],
      '61 entries',
      '840 kB',
      'See what is not covered',
    ),
    row(
      'dns-allowlist',
      'not loaded',
      'Would refuse DNS queries to servers outside the list.',
      ['0 of 2', 'load failed: function not found', 'danger'],
      'Nothing, it never ran',
      '0',
      'Read the error',
    ),
    row(
      'ssh-key-read-guard',
      'unproven',
      'Drafted from case 0139. Checked against the schema only.',
      ['not loaded yet', 'never ran on a kernel', 'warning'],
      'Nothing yet',
      '0',
      'Load it in watch mode',
    ),
  ],
}

/** The text of the policy as the mockup prints it (PolicyDetail:44-72). */
const SHADOW_TEXT = [
  'apiVersion: cilium.io/v1alpha1',
  'kind: TracingPolicy',
  'metadata:',
  '  name: shadow-write-guard',
  'spec:',
  '  options:',
  '  - name: policy-mode',
  '    value: monitor',
  '  - name: disable-kprobe-multi',
  '    value: "1"',
  '  kprobes:',
  '  - call: security_file_permission',
  '    syscall: false',
  '    args:',
  '    - { index: 0, type: file }',
  '    - { index: 1, type: int }',
  '    selectors:',
  '    - matchBinaries:',
  '      - operator: In',
  '        values: [/usr/bin/passwd, /usr/sbin/usermod]',
  '      matchActions:',
  '      - action: NoPost',
  '    - matchArgs:',
  '      - { index: 0, operator: Equal, values: [/etc/shadow] }',
  '      - { index: 1, operator: Equal, values: ["2"] }',
  '      matchActions:',
  '      - action: Override',
  '        argError: -1',
  '  # 4 more hooks: mmap, two truncate paths, rename',
].join('\n')

const done = (step: string, note: string) => ({ step, note, done: true })
const hook = (name: string, covers: string) => ({ name, covers, attached: true, tone: 'success' as const })

/** The policy shadow-write-guard (PolicyDetail:25-146), word for word. */
export const SHADOW_POLICY: PolicyView = {
  name: SHADOW_WRITE_GUARD,
  standing: 'watching',
  description:
    'Refuses writes to /etc/shadow from anything but passwd and usermod. While it watches, nothing is refused: the kernel only counts what it would have stopped.',
  meta: 'TracingPolicy, 5 hooks, 132 lines',
  text: SHADOW_TEXT,
  proof: [
    done('The text matches the Tetragon 1.8.0 schema', 'Checked on 18 November.'),
    done('It loaded in watch mode', 'State enabled, no error.'),
    done('Every hook attached', '5 of 5. A missing hook would be a gap in coverage.'),
    done('Cases that must match, matched', '4 of 4: write, truncate, mmap, rename.'),
    done('Cases that must not match, did not', '3 of 3: read, passwd, usermod.'),
    { step: 'A person sealed the switch to enforce', note: 'Not yet.', done: false },
  ],
  memory: '1.1 MB',
  hooks: [
    hook('security_file_permission', 'write'),
    hook('security_mmap_file', 'shared writable map'),
    hook('security_path_truncate', 'truncate'),
    hook('security_file_truncate', 'ftruncate, O_TRUNC'),
    hook('security_inode_rename', 'replace by rename'),
  ],
  would: {
    title: 'In 7 days of watching it would have refused 3 writes',
    rows: [
      { at: '2026-11-22T09:14:37.215Z', command: '/usr/sbin/useradd -m deploy2' },
      { at: '2026-11-20T16:40:02.901Z', command: '/usr/sbin/chpasswd' },
      { at: '2026-11-19T02:07:48.330Z', command: '/usr/bin/python3 /opt/backup/restore.py' },
    ],
    warning: 'useradd and chpasswd are legitimate here. In enforce they would start to fail.',
  },
  canEnforce: true,
}

/** What sealing shadow-write-guard to enforce does (ConfirmEnforce:26-72), word for word. */
export const SHADOW_ENFORCE: EnforceView = {
  name: SHADOW_WRITE_GUARD,
  effect:
    'From the moment you seal this, the kernel on lab-vm-01 refuses writes to /etc/shadow from anything but passwd and usermod. The write fails; the process is not killed.',
  warning: {
    title: 'Two legitimate programs will start to fail',
    rows: [
      { command: '/usr/sbin/useradd', seen: 'seen once in 7 days' },
      { command: '/usr/sbin/chpasswd', seen: 'seen once in 7 days' },
    ],
    advice: 'Add them to the allowed binaries first, or accept that creating users will fail on this host.',
  },
  facts: [
    { label: 'Watched for', value: '7 days, 5 of 5 hooks attached' },
    { label: 'Would have refused', value: '3 writes, 1 of them unexplained' },
    { label: 'To undo', value: 'Return it to watching, at any time' },
  ],
  sealedAs: 'Operator',
  canWatch: false,
  canEnforce: true,
}

const notFound = () => Promise.reject(new ProblemError({ title: 'Not found', status: 404 }))

/**
 * The policies of the mockups. Only shadow-write-guard is drawn in detail; any other name is not
 * found. Switching answers at once and changes nothing.
 */
export const fixturePolicies: PoliciesApi = {
  // The Overview mockup (Main:32, 180-184).
  overview: () =>
    Promise.resolve({
      clause: [' through 5 policies'],
      rows: [
        overviewRow('tmp-binary-connect', 'enforcing', '2 processes killed today'),
        overviewRow(SHADOW_WRITE_GUARD, 'watching', 'would have blocked 3 writes'),
        overviewRow('container-exec-watch', 'watching', '1,284 entries, no actions'),
        overviewRow('etc-file-integrity', 'partial', '4 of 5 hooks attached'),
        overviewRow('dns-allowlist', 'not loaded', 'function not found in this kernel'),
      ],
    }),
  list: () => Promise.resolve(POLICIES),
  policy: (name) => (name === SHADOW_WRITE_GUARD ? Promise.resolve(SHADOW_POLICY) : notFound()),
  enforcePreview: (name) => (name === SHADOW_WRITE_GUARD ? Promise.resolve(SHADOW_ENFORCE) : notFound()),
  validate: () => Promise.resolve({ name: SHADOW_WRITE_GUARD, problems: [], sealedAs: 'Operator', schemaVersion: '1.8.0' }),
  load: () => Promise.resolve({ name: SHADOW_WRITE_GUARD }),
  returnToWatching: (name) => (name === SHADOW_WRITE_GUARD ? Promise.resolve() : notFound()),
  switchToEnforce: (name) => (name === SHADOW_WRITE_GUARD ? Promise.resolve() : notFound()),
}
