import type { components } from '../api/generated/schema'
import { severityRank } from './severity'

type S = components['schemas']

/** One row of the process tree: a process, or many short-lived equal ones drawn as a single line. */
export type TreeRow =
  | { kind: 'process'; depth: number; process: S['Process']; onPath: boolean }
  | { kind: 'runs'; depth: number; command: string; count: number; everySeconds: number; first: string }

/** The least number of equal, finished siblings that read better as "31 runs, one every 30 s". */
const MIN_RUNS = 3

const same = (a: S['Process'], b: S['Process']): boolean => a.binary === b.binary && a.args === b.args

/** A process that only ever ran and ended: no children, an exit and a known start. */
const finished = (node: S['TreeNode']): boolean =>
  node.children.length === 0 && node.process.exited !== null && node.process.started !== null

/** The exec IDs of the selected process and its ancestors; empty when it is not in the tree. */
function pathTo(nodes: S['TreeNode'][], selected: string): Set<string> {
  for (const node of nodes) {
    if (node.process.exec_id === selected) return new Set([selected])
    const below = pathTo(node.children, selected)
    if (below.size > 0) return below.add(node.process.exec_id)
  }
  return new Set()
}

function median(values: number[]): number {
  const sorted = [...values].sort((a, b) => a - b)
  const middle = sorted.length >> 1
  return sorted.length % 2 === 1 ? sorted[middle]! : (sorted[middle - 1]! + sorted[middle]!) / 2
}

function runsRow(depth: number, group: S['TreeNode'][]): TreeRow {
  const starts = group.map((n) => Date.parse(n.process.started ?? ''))
  const gaps = starts.slice(1).map((start, i) => Math.abs(start - starts[i]!) / 1000)
  const first = group[0]!.process
  return {
    kind: 'runs',
    depth,
    command: first.args === '' ? first.binary : `${first.binary} ${first.args}`,
    count: group.length,
    everySeconds: Math.round(median(gaps)),
    first: first.started ?? '',
  }
}

function walk(nodes: S['TreeNode'][], depth: number, lit: Set<string>, rows: TreeRow[]): void {
  let i = 0
  while (i < nodes.length) {
    const node = nodes[i]!
    // The whole stretch of equal, finished siblings that starts here, taken or left as one.
    let end = i + 1
    if (finished(node)) {
      while (end < nodes.length && finished(nodes[end]!) && same(nodes[end]!.process, node.process)) end++
    }
    const group = nodes.slice(i, end)
    if (group.length >= MIN_RUNS && !group.some((n) => lit.has(n.process.exec_id))) {
      rows.push(runsRow(depth, group))
    } else {
      for (const { process, children } of group) {
        rows.push({ kind: 'process', depth, process, onPath: lit.has(process.exec_id) })
        walk(children, depth + 1, lit, rows)
      }
    }
    i = end
  }
}

/**
 * The tree as rows, depth first, in the order the API sent it. The selected process and its
 * ancestors are on the path. Three or more equal siblings that have ended and have no children
 * become one `runs` row, unless the selected process is among them.
 */
export function flatten(tree: S['ProcessTree'], selected?: string): TreeRow[] {
  const rows: TreeRow[] = []
  walk(tree.roots, 0, selected === undefined ? new Set() : pathTo(tree.roots, selected), rows)
  return rows
}

/** What the entries of a container say of one process. */
export interface Mark {
  /** The highest severity of its entries; a word this interface does not know counts as the lowest. */
  severity: string
  /** Every gap any entry reported, in the order first seen. */
  gaps: string[]
  /** Its entries, oldest first. */
  entries: S['Entry'][]
}

/** The marks of the entries, keyed by exec ID. Entries come newest first, as the API sends them. */
export function marks(entries: S['Entry'][]): Map<string, Mark> {
  const found = new Map<string, Mark>()
  // Oldest first; entries of the same instant keep the order the ledger gives them, reversed.
  const oldest = [...entries].reverse().sort((a, b) => Date.parse(a.at) - Date.parse(b.at))
  for (const entry of oldest) {
    const key = entry.process.exec_id
    const mark = found.get(key) ?? { severity: entry.severity, gaps: [], entries: [] }
    if (severityRank(entry.severity) > severityRank(mark.severity)) mark.severity = entry.severity
    for (const gap of entry.gaps) if (!mark.gaps.includes(gap)) mark.gaps.push(gap)
    mark.entries.push(entry)
    found.set(key, mark)
  }
  return found
}

/**
 * The earliest start among the processes whose start was observed (not read from procfs), or
 * undefined when there is none. The tree's sentence says "since" this.
 */
export function earliestObserved(tree: S['ProcessTree'], found: Map<string, Mark>): string | undefined {
  let earliest: string | undefined
  const visit = (nodes: S['TreeNode'][]): void => {
    for (const { process, children } of nodes) {
      const start = process.started
      const observed = found.get(process.exec_id)?.gaps.includes('from-procfs') !== true
      if (observed && start !== null && (earliest === undefined || Date.parse(start) < Date.parse(earliest))) earliest = start
      visit(children)
    }
  }
  visit(tree.roots)
  return earliest
}
