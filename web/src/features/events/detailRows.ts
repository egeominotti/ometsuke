import type { components } from '@/api/generated/schema'
import type { EntryInsight } from '@/api/pending/desk'
import { commandLine, printable, shortContainerId, shortExecId } from '@/domain/ids'
import type { Part, Sentence } from '@/domain/sentence'
import { clock } from '@/domain/time'
import { actionTone, actionWords, exitStatusWords, gapWords, headline, hookArgsLabel, lineageWords } from '@/domain/words'

type S = components['schemas']

/** One row of the aside's list (Events:100-111); the component draws each kind its own way. */
export type DetailRow =
  | { label: string; kind: 'mono' | 'text'; text: string }
  | { label: string; kind: 'execId'; text: string; full: string }
  | { label: string; kind: 'container'; name: string; id: string }
  | { label: string; kind: 'policy'; text: string; to: string }
  | { label: string; kind: 'action'; text: string; danger: boolean }

/** Everything the aside shows of an entry, in the words the mockup prints. */
export interface EntryView {
  severity: string
  /** "14:02:11.482Z, kprobe on tcp_connect" (Events:93). Event text in the view is `printable`. */
  head: string
  title: string
  /** The gaps in words, empty when nothing was missing. */
  gaps: string
  /** The command line as it came; the well shows it `printable` and copies it whole. */
  command: string
  rows: DetailRow[]
  explanation?: Sentence
  askTo?: string
  caseTo?: string
  /** The process tree at this process; absent for a process outside a container. */
  lineageTo?: string
}

function containerRow(process: S['Process'], container: S['Container']): DetailRow {
  if (process.container_id === '') return { label: 'Container', kind: 'text', text: 'host' }
  const id = printable(shortContainerId(process.container_id))
  if (container.name === '') return { label: 'Container', kind: 'mono', text: id }
  return { label: 'Container', kind: 'container', name: printable(container.name), id }
}

/** A sentence with every word it carries made printable; links keep their targets. */
function printableSentence(sentence: Sentence): Sentence {
  return sentence.map((part): Part => {
    if (typeof part === 'string') return printable(part)
    if ('link' in part) return { ...part, link: printable(part.link) }
    if ('strong' in part) return { strong: printable(part.strong) }
    if ('code' in part) return { code: printable(part.code) }
    if ('at' in part || 'tone' in part) return { ...part, text: printable(part.text) }
    return part
  })
}

/**
 * The aside of the selected entry, from its detail and what the desk says of it, if anything.
 * Every word that comes from the event or the desk is `printable`; the targets of links and the
 * copied values stay raw.
 */
export function detailRows(detail: S['EntryDetail'], insight?: EntryInsight): EntryView {
  const { entry, process, container, lineage } = detail
  const parent = lineage[0]
  const inContainer = process.container_id !== ''
  const rows: DetailRow[] = [
    { label: 'PID', kind: 'mono', text: String(process.pid) },
    { label: 'Exec ID', kind: 'execId', text: printable(shortExecId(process.exec_id)), full: process.exec_id },
    { label: 'Parent', kind: 'mono', text: parent === undefined ? 'unknown' : `${printable(parent.binary)}, pid ${String(parent.pid)}` },
    { label: 'User', kind: 'mono', text: `uid ${String(process.uid)}` },
  ]
  // Left out when the API has no value: the working directory, the exit code of a process that exited.
  if (process.cwd !== '') rows.push({ label: 'Working directory', kind: 'mono', text: printable(process.cwd) })
  const status = exitStatusWords(process)
  if (status !== undefined) rows.push({ label: 'Exit status', kind: 'mono', text: status })
  rows.push(containerRow(process, container))
  if (container.image !== '') rows.push({ label: 'Image', kind: 'mono', text: printable(container.image) })
  if (inContainer) rows.push({ label: 'Lineage', kind: 'text', text: lineageWords(process.in_init_tree) })
  if (entry.args.length > 0) rows.push({ label: hookArgsLabel(entry.hook), kind: 'mono', text: printable(entry.args.join(', ')) })
  if (entry.policy !== '') {
    rows.push({ label: 'Policy', kind: 'policy', text: printable(entry.policy), to: `/policies/${encodeURIComponent(entry.policy)}` })
    rows.push({
      label: 'What the kernel did',
      kind: 'action',
      text: printable(actionWords(entry.action)),
      danger: actionTone(entry.action) === 'danger',
    })
  }
  const kind = printable(entry.kind)
  const hook = printable(entry.hook)
  const at = printable(clock(entry.at))
  return {
    severity: entry.severity,
    head: hook === '' ? `${at}, ${kind}` : `${at}, ${kind} on ${hook}`,
    title: insight?.title === undefined ? headline(kind, hook) : printable(insight.title),
    gaps: printable(gapWords(entry.gaps)),
    command: commandLine(process),
    rows,
    explanation: insight?.explanation === undefined ? undefined : printableSentence(insight.explanation),
    askTo: insight?.askTo,
    caseTo: insight?.caseTo,
    lineageTo: inContainer
      ? `/tree/${encodeURIComponent(process.container_id)}?process=${encodeURIComponent(process.exec_id)}`
      : undefined,
  }
}
