import { printable } from './ids.ts'

export type Activity = 'files' | 'connections'
export type Scope = 'exact' | 'directory'

export interface WatchSettings {
  name: string
  activity: Activity
  scope: Scope
  path: string
}

function selectorPath(path: string, scope: Scope): string {
  return scope === 'directory' ? path.replace(/\/+$/u, '') + '/' : path
}

// Tetragon v1.8.0 pkg/selectors: writePrefix, ParseMatchBinary and
// ArgStringSelectorValue (5.11+ kernels) count bytes in the selector value.
export function watchPathProblem(path: string, activity: Activity, scope: Scope): string | undefined {
  if (!path.startsWith('/')) return 'Enter an absolute path starting with /.'
  if (path.includes(String.fromCharCode(0))) return 'A Linux path cannot contain a NUL character.'
  if (/\p{Cs}/u.test(path)) return 'The path contains an incomplete Unicode character.'
  const limit = scope === 'directory' ? 256 : activity === 'connections' ? 255 : 4096
  if (new TextEncoder().encode(selectorPath(path, scope)).length > limit) {
    return scope === 'directory'
      ? 'Use a directory prefix of at most 256 UTF-8 bytes, including the final slash.'
      : 'Use a path of at most ' + String(limit) + ' UTF-8 bytes for this activity.'
  }
  return undefined
}

// YAML folds literal NEL inside a double-quoted scalar. Escape it and other
// invisible code points so the reviewed spelling preserves the selected name.
function quoted(value: string): string {
  return JSON.stringify(value).replace(/[^ -~]/gu, (c) => {
    if (printable(c) === c) return c
    const n = c.codePointAt(0) ?? 0
    return n <= 0xffff ? '\\u' + n.toString(16).padStart(4, '0') : '\\U' + n.toString(16).padStart(8, '0')
  })
}

/** Serialize each setting as a single YAML scalar. Both presets post observations. */
export function watchPolicy(s: WatchSettings): string {
  const problem = watchPathProblem(s.path, s.activity, s.scope)
  if (problem) throw new Error(problem)
  const name = quoted(s.name)
  const file = s.activity === 'files'
  const directory = s.scope === 'directory'
  const path = quoted(selectorPath(s.path, s.scope))
  const operator = directory ? 'Prefix' : file ? 'Equal' : 'In'
  return [
    'apiVersion: cilium.io/v1alpha1',
    'kind: TracingPolicy',
    'metadata:',
    '  name: ' + name,
    'spec:',
    '  options:',
    '    - {name: policy-mode, value: monitor}',
    '  kprobes:',
    '    - call: ' + (file ? 'security_file_open' : 'tcp_connect'),
    '      syscall: false',
    '      args:',
    '        - {index: 0, type: ' + (file ? 'file' : 'sock') + '}',
    '      selectors:',
    '        - ' + (file ? 'matchArgs:' : 'matchBinaries:'),
    '            - {' + (file ? 'index: 0, ' : '') + 'operator: ' + operator + ', values: [' + path + ']}',
    '          matchActions:',
    '            - {action: Post}',
    '',
  ].join('\n')
}
