import type { components } from '../api/generated/schema'
import { severityRank } from './severity'
import { commandLine } from './ids'

type S = components['schemas']

/** One row of the process tree: a process, or many short-lived equal ones drawn as a single line. */
export type TreeRow =
  | { kind: 'process'; depth: number; process: S['Process']; onPath: boolean; replacedCount?: number; foldedExecIds?: string[] }
  | { kind: 'runs'; depth: number; command: string; count: number; everySeconds: number; first: string }

/** The least number of equal, finished siblings that read better as "31 runs, one every 30 s". */
const MIN_RUNS = 3

const same = (a: S['Process'], b: S['Process']): boolean => a.binary === b.binary && a.args === b.args

/** A process that only ever ran and ended: no children, an exit and a known start. */
const finished = (node: S['TreeNode']): boolean =>
  node.children.length === 0 && node.process.exited !== null && node.process.started !== null

/** Collects the exec IDs of the selected process and its ancestors into `out`. */
function collectPath(nodes: S['TreeNode'][], selected: string, out: Set<string>): boolean {
  for (const node of nodes) {
    if (node.process.exec_id === selected || collectPath(node.children, selected, out)) {
      out.add(node.process.exec_id)
      return true
    }
  }
  return false
}

/** The exec IDs of the selected process and its ancestors; empty when it is not in the tree. */
function pathTo(nodes: S['TreeNode'][], selected: string): Set<string> {
  const out = new Set<string>()
  collectPath(nodes, selected, out)
  return out
}

function median(values: number[]): number {
  const sorted = [...values].sort((a, b) => a - b)
  const middle = sorted.length >> 1
  return sorted.length % 2 === 1 ? sorted[middle]! : (sorted[middle - 1]! + sorted[middle]!) / 2
}

function runsRow(depth: number, group: S['TreeNode'][]): TreeRow {
  const starts = group.map((n) => Date.parse(n.process.started ?? ''))
  const gaps = starts
    .slice(1)
    .map((start, i) => Math.abs(start - starts[i]!) / 1000)
    .filter((gap) => Number.isFinite(gap))
  const every = gaps.length > 0 ? median(gaps) : 0
  const first = group[0]!.process
  return {
    kind: 'runs',
    depth,
    command: commandLine(first),
    count: group.length,
    everySeconds: Number.isFinite(every) ? Math.round(every) : 0,
    first: first.started ?? '',
  }
}

function walk(nodes: S['TreeNode'][], depth: number, lit: Set<string>, selected: string | undefined, rows: TreeRow[]): void {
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
      for (const item of group) {
        // Fold linear in-place execve image replacements (same OS process) into one step,
        // unless the operator explicitly selected an intermediate replaced image.
        let cur = item
        let onPath = lit.has(cur.process.exec_id)
        let replacedCount = 0
        const foldedExecIds: string[] = [cur.process.exec_id]
        while (
          cur.process.replaced_by !== null &&
          cur.process.exec_id !== selected &&
          cur.children.length === 1 &&
          cur.children[0]!.process.exec_id === cur.process.replaced_by
        ) {
          cur = cur.children[0]!
          replacedCount++
          foldedExecIds.push(cur.process.exec_id)
          if (lit.has(cur.process.exec_id)) onPath = true
        }
        rows.push({
          kind: 'process',
          depth,
          process: cur.process,
          onPath,
          ...(replacedCount > 0 && { replacedCount, foldedExecIds }),
        })
        walk(cur.children, depth + 1, lit, selected, rows)
      }
    }
    i = end
  }
}

/**
 * The tree as rows, depth first, in the order the API sent it. The selected process and its
 * ancestors are on the path. Three or more equal siblings that have ended and have no children
 * become one `runs` row, unless the selected process is among them. Linear in-place `execve`
 * replacements fold into a single process row showing the final image.
 */
export function flatten(tree: S['ProcessTree'], selected?: string): TreeRow[] {
  const rows: TreeRow[] = []
  walk(tree.roots, 0, selected === undefined ? new Set() : pathTo(tree.roots, selected), selected, rows)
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
  // Precompute timestamps once before sorting oldest-first (ties keep reversed ledger order).
  const n = entries.length
  const indexed = new Array<{ entry: S['Entry']; at: number }>(n)
  for (let i = 0; i < n; i++) {
    const entry = entries[n - 1 - i]!
    indexed[i] = { entry, at: Date.parse(entry.at) }
  }
  indexed.sort((a, b) => a.at - b.at)
  for (const { entry } of indexed) {
    const key = entry.process.exec_id
    let mark = found.get(key)
    if (mark === undefined) {
      mark = { severity: entry.severity, gaps: [], entries: [] }
      found.set(key, mark)
    } else if (severityRank(entry.severity) > severityRank(mark.severity)) {
      mark.severity = entry.severity
    }
    for (const gap of entry.gaps) if (!mark.gaps.includes(gap)) mark.gaps.push(gap)
    mark.entries.push(entry)
  }
  return found
}

/** Merges marks across folded execve replacements so predecessor alerts and entries are never dropped. */
export function mergeMarks(found: Map<string, Mark>, execIds: string[] | undefined, fallbackId: string): Mark | undefined {
  if (execIds === undefined || execIds.length <= 1) return found.get(fallbackId)
  let merged: Mark | undefined
  for (const id of execIds) {
    const part = found.get(id)
    if (part === undefined) continue
    if (merged === undefined) {
      merged = { severity: part.severity, gaps: [...part.gaps], entries: [...part.entries] }
      continue
    }
    if (severityRank(part.severity) > severityRank(merged.severity)) merged.severity = part.severity
    for (const gap of part.gaps) if (!merged.gaps.includes(gap)) merged.gaps.push(gap)
    merged.entries.push(...part.entries)
  }
  if (merged !== undefined && merged.entries.length > 1) {
    merged.entries.sort((a, b) => Date.parse(a.at) - Date.parse(b.at))
  }
  return merged
}

/**
 * The earliest start among the processes whose start was observed (not read from procfs), or
 * undefined when there is none. The tree's sentence says "since" this.
 */
export function earliestObserved(tree: S['ProcessTree'], found: Map<string, Mark>): string | undefined {
  let earliest: string | undefined
  let earliestMs = Number.POSITIVE_INFINITY
  const visit = (nodes: S['TreeNode'][]): void => {
    for (const { process, children } of nodes) {
      const start = process.started
      if (start !== null && found.get(process.exec_id)?.gaps.includes('from-procfs') !== true) {
        const ms = Date.parse(start)
        if (Number.isFinite(ms) && (earliest === undefined || ms < earliestMs)) {
          earliest = start
          earliestMs = ms
        }
      }
      visit(children)
    }
  }
  visit(tree.roots)
  return earliest
}
