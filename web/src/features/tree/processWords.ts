import type { components } from '@/api/generated/schema'
import { printable } from '@/domain/ids'
import { clock } from '@/domain/time'

type S = components['schemas']

/** "2 ms", "1.5 s" from a second, "2.5 min" from a minute. */
function span(ms: number): string {
  const n = Math.max(0, ms)
  if (n < 1000) return `${String(Math.round(n))} ms`
  if (n < 60_000) return `${(n / 1000).toFixed(1)} s`
  return `${(n / 60_000).toFixed(1)} min`
}

/** The head's words for how long a process lived (ProcessTree:61). */
export function livedWords(p: S['Process']): string {
  const pid = `pid ${String(p.pid)}`
  if (p.exited === null) return `${pid}, still running`
  if (p.started === null) return `${pid}, ended`
  return `${pid}, lived ${span(Date.parse(p.exited) - Date.parse(p.started))}`
}

/** The Depth row (ProcessTree:68), counted from the container's first process. */
export function depthWords(depth: number): string {
  if (depth === 0) return "The container's first process"
  return `${depth === 1 ? '1 step' : `${String(depth)} steps`} below the container's first process`
}

/** The Ended row: the time and the signal that ended it, when there was one. */
export function endedWords(p: S['Process']): string | undefined {
  if (p.exited === null) return undefined
  return p.exit_signal === '' ? clock(p.exited) : `${clock(p.exited)}, ${printable(p.exit_signal)}`
}

export interface DidLine {
  at: string
  text: string
  danger?: boolean
}

/** What a process did (ProcessTree:72-79): one line per entry, oldest first, and a line for a kill. Event text is `printable`. */
export function didLines(entries: S['Entry'][]): DidLine[] {
  return entries.flatMap((entry) => {
    let text: string
    if (entry.kind === 'exec') text = 'exec'
    else if (entry.kind === 'exit') text = entry.exit_signal === '' ? 'exit' : `exit, ${printable(entry.exit_signal)}`
    else text = printable([entry.hook === '' ? entry.kind : entry.hook, ...entry.args].join(' '))
    const lines: DidLine[] = [{ at: clock(entry.at), text }]
    if (entry.action === 'sigkill') {
      lines.push({ at: clock(entry.at), text: entry.policy === '' ? 'killed' : `killed by ${printable(entry.policy)}`, danger: true })
    }
    return lines
  })
}
