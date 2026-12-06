import type { components } from '../generated/schema'

type Entry = components['schemas']['Entry']

export interface FreshNode {
  readonly head: Entry
  readonly tail: FreshNode | null
}

export interface Fresh {
  key: string
  head: FreshNode | null
  length: number
}

export interface FreshBuffer extends Fresh {
  ids: Set<string>
}

export function emptyBuffer(key: string): FreshBuffer {
  return { key, head: null, length: 0, ids: new Set() }
}

/** Each `id` once, the first occurrence kept; `newer` is an immutable newest-first list. */
export function mergeUnique(newer: FreshNode | null, pages: Entry[]): Entry[] {
  const seen = new Set<string>()
  const rows: Entry[] = []
  for (let cur = newer; cur !== null; cur = cur.tail) {
    const entry = cur.head
    if (!seen.has(entry.id)) {
      seen.add(entry.id)
      rows.push(entry)
    }
  }
  for (const entry of pages) {
    if (!seen.has(entry.id)) {
      seen.add(entry.id)
      rows.push(entry)
    }
  }
  return rows
}

/** Keeps the newest `keep` nodes (excluding `drop`) in newest-first order. */
export function rebuildBuffer(key: string, head: FreshNode | null, keep: number, drop?: Set<string>): FreshBuffer {
  const kept: Entry[] = []
  for (let cur = head; cur !== null && kept.length < keep; cur = cur.tail) {
    if (!drop?.has(cur.head.id)) kept.push(cur.head)
  }
  let next: FreshNode | null = null
  const ids = new Set<string>()
  for (let i = kept.length - 1; i >= 0; i--) {
    const entry = kept[i]!
    ids.add(entry.id)
    next = { head: entry, tail: next }
  }
  return { key, head: next, length: kept.length, ids }
}
