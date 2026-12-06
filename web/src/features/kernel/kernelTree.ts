import type { components } from '@/api/generated/schema'
import type { Tone } from '@/domain/sentence'

export type KernelProcessNode = components['schemas']['KernelProcessNode']
export type KernelHookBridge = components['schemas']['KernelHookBridge']
export type KernelModuleInfo = components['schemas']['KernelModuleInfo']
export type KernelLiveSnapshot = components['schemas']['KernelLiveSnapshot']

export interface TreeRow {
  node: KernelProcessNode
  depth: number
  childCount: number
}

/** Builds a deterministic depth-first parent-child process tree preserving PPID -> PID lineage. */
export function buildProcessTree(nodes: KernelProcessNode[]): TreeRow[] {
  const byPid = new Map<number, KernelProcessNode>()
  const children = new Map<number, KernelProcessNode[]>()
  for (const n of nodes) {
    byPid.set(n.pid, n)
  }
  const roots: KernelProcessNode[] = []
  for (const n of nodes) {
    if (n.ppid !== n.pid && byPid.has(n.ppid)) {
      const list = children.get(n.ppid) ?? []
      list.push(n)
      children.set(n.ppid, list)
    } else {
      roots.push(n)
    }
  }
  const sortNodes = (list: KernelProcessNode[]) =>
    list.sort((a, b) => {
      if (b.recent_events !== a.recent_events) return b.recent_events - a.recent_events
      return a.pid - b.pid
    })
  sortNodes(roots)
  for (const list of children.values()) sortNodes(list)

  const out: TreeRow[] = []
  const visited = new Set<number>()
  function walk(node: KernelProcessNode, depth: number) {
    if (visited.has(node.pid)) return
    visited.add(node.pid)
    const kids = children.get(node.pid) ?? []
    out.push({ node, depth: Math.min(depth, 6), childCount: kids.length })
    for (const k of kids) walk(k, depth + 1)
  }
  for (const r of roots) walk(r, 0)
  // Preserve cyclic PPID subtrees (no root in cycle) deterministically without dropping nodes.
  const remaining = sortNodes(nodes.filter((n) => !visited.has(n.pid)))
  for (const n of remaining) {
    if (!visited.has(n.pid)) walk(n, 0)
  }
  return out
}

export function formatRSS(rssKb: number, space?: string): string {
  if (rssKb <= 0) return space === 'kernel' ? '0 B (kernel)' : '0 B'
  if (rssKb >= 1024) return `${(rssKb / 1024).toFixed(1)} MiB`
  return `${String(rssKb)} KiB`
}

export function formatBytes(bytes: number): string {
  if (bytes >= 1024 * 1024) return `${(bytes / (1024 * 1024)).toFixed(1)} MiB`
  if (bytes >= 1024) return `${(bytes / 1024).toFixed(0)} KiB`
  return `${String(bytes)} B`
}

export function stateLabel(state: string): { text: string; tone: Tone } {
  switch (state) {
    case 'R':
      return { text: 'running', tone: 'success' }
    case 'D':
      return { text: 'disk wait', tone: 'warning' }
    case 'Z':
      return { text: 'zombie', tone: 'danger' }
    case 'T':
      return { text: 'stopped', tone: 'warning' }
    case 'I':
      return { text: 'idle', tone: 'info' }
    default:
      return { text: 'sleeping', tone: 'info' }
  }
}

export function depthIndentClass(depth: number): string {
  switch (depth) {
    case 0:
      return 'pl-0'
    case 1:
      return 'pl-[16px]'
    case 2:
      return 'pl-[32px]'
    case 3:
      return 'pl-[48px]'
    case 4:
      return 'pl-[64px]'
    default:
      return 'pl-[80px]'
  }
}
