import { describe, expect, it } from 'vitest'
import type { components } from '../api/generated/schema'
import { TREE, TREE_ENTRIES } from '../fixtures/ledger-tree'
import { flatten, marks, type TreeRow } from './tree'

type S = components['schemas']

const KILLED = TREE.roots[0]!.children.at(-1)!.children[1]!.children[3]!.process.exec_id

const pids = (rows: TreeRow[]): (number | string)[] => rows.map((r) => (r.kind === 'process' ? r.process.pid : 'runs'))

function proc(pid: number, over: Partial<S['Process']> = {}): S['Process'] {
  return {
    exec_id: `exec-${String(pid)}`,
    parent_exec_id: '',
    pid,
    uid: 0,
    auid: null,
    binary: '/usr/bin/job',
    args: '--once',
    cwd: '',
    container_id: 'c',
    in_init_tree: true,
    started: `2026-11-25T14:00:${String(pid % 60).padStart(2, '0')}.000Z`,
    exited: `2026-11-25T14:00:${String(pid % 60).padStart(2, '0')}.100Z`,
    exit_signal: '',
    exit_status: 0,
    replaced_by: null,
    ...over,
  }
}

const forest = (...processes: S['Process'][]): S['ProcessTree'] => ({
  roots: [{ process: proc(1, { binary: '/init', args: '', exited: null, exit_status: null }), children: processes.map((p) => ({ process: p, children: [] })) }],
  truncated: false,
})

describe('flatten', () => {
  it('keeps the API order and gives the fixture its depths', () => {
    const rows = flatten(TREE)
    expect(rows.map((r) => r.depth)).toEqual([0, 1, 1, 2, 2, 3, 3, 3, 3])
    expect(pids(rows)).toEqual([1, 'runs', 52699, 52706, 52707, 52709, 52710, 52712, 52714])
  })

  it('puts the selected process and its ancestors on the path', () => {
    const rows = flatten(TREE, KILLED)
    const lit = rows.flatMap((r) => (r.kind === 'process' && r.onPath ? [r.process.pid] : []))
    expect(lit).toEqual([1, 52699, 52707, 52714])
    expect(flatten(TREE).some((r) => r.kind === 'process' && r.onPath)).toBe(false)
  })

  it('collapses the 31 runs into one row', () => {
    const runs = flatten(TREE).filter((r) => r.kind === 'runs')
    expect(runs).toEqual([
      { kind: 'runs', depth: 1, command: '/usr/bin/node /app/healthcheck.js', count: 31, everySeconds: 30, first: '2026-11-25T13:47:00.000Z' },
    ])
  })

  it('keeps two equal siblings as two rows, and three with a child as three', () => {
    expect(pids(flatten(forest(proc(2), proc(3))))).toEqual([1, 2, 3])
    const withChild: S['ProcessTree'] = forest(proc(2), proc(3), proc(4))
    withChild.roots[0]!.children[1]!.children.push({ process: proc(9), children: [] })
    expect(pids(flatten(withChild))).toEqual([1, 2, 3, 9, 4])
  })

  it('collapses three equal siblings, and not one that has not exited', () => {
    expect(pids(flatten(forest(proc(2), proc(3), proc(4))))).toEqual([1, 'runs'])
    expect(pids(flatten(forest(proc(2), proc(3), proc(4, { exited: null }))))).toEqual([1, 2, 3, 4])
  })

  it('does not collapse a run that holds the selected process', () => {
    const rows = flatten(forest(proc(2), proc(3), proc(4)), 'exec-3')
    expect(pids(rows)).toEqual([1, 2, 3, 4])
  })

  it('takes the median gap between the starts, rounded', () => {
    const at = (s: number) => `2026-11-25T14:00:${String(s).padStart(2, '0')}.000Z`
    const rows = flatten(forest(proc(2, { started: at(0) }), proc(3, { started: at(10) }), proc(4, { started: at(40) }), proc(5, { started: at(50) })))
    expect(rows[1]).toMatchObject({ kind: 'runs', count: 4, everySeconds: 10 })
  })
})

describe('marks', () => {
  const found = marks(TREE_ENTRIES)

  it('gives the killed process the critical severity and its two entries oldest first', () => {
    const mark = found.get(KILLED)
    expect(mark?.severity).toBe('critical')
    expect(mark?.entries.map((e) => e.kind)).toEqual(['exec', 'kprobe'])
  })

  it('gives the first process the gap read from procfs', () => {
    expect(found.get(TREE.roots[0]!.process.exec_id)?.gaps).toEqual(['from-procfs'])
  })

  it('takes the highest severity of a process and the union of its gaps', () => {
    expect([52699, 52706, 52707, 52709, 52710, 52712].map((pid) => found.get(TREE_ENTRIES.find((e) => e.process.pid === pid)!.process.exec_id)?.severity)).toEqual([
      'medium',
      'high',
      'medium',
      'low',
      'high',
      'high',
    ])
    const a = { ...TREE_ENTRIES[0]!, gaps: ['truncated' as const], severity: 'low' as const }
    const b = { ...a, id: 'b', gaps: ['truncated' as const, 'parent-missing' as const], severity: 'medium' as const }
    expect(marks([b, a]).get(a.process.exec_id)).toMatchObject({ severity: 'medium', gaps: ['truncated', 'parent-missing'] })
  })

  it('keeps an unknown severity word when nothing outranks it', () => {
    const odd = { ...TREE_ENTRIES[0]!, severity: 'catastrophic' as S['Severity'] }
    expect(marks([odd]).get(odd.process.exec_id)?.severity).toBe('catastrophic')
  })
})

describe('exec replacement folding', () => {
  it('folds linear in-place exec replacements into a single row', () => {
    const base = TREE.roots[0]!.process
    const finalNode: S['TreeNode'] = {
      process: { ...base, exec_id: 'exec-3', parent_exec_id: 'exec-2', binary: '/usr/bin/containerd', replaced_by: null },
      children: [],
    }
    const midNode: S['TreeNode'] = {
      process: { ...base, exec_id: 'exec-2', parent_exec_id: 'exec-1', binary: '/dev/fd/6', replaced_by: 'exec-3' },
      children: [finalNode],
    }
    const firstNode: S['TreeNode'] = {
      process: { ...base, exec_id: 'exec-1', parent_exec_id: '', binary: '/proc/self/exe', replaced_by: 'exec-2' },
      children: [midNode],
    }
    const rows = flatten({ roots: [firstNode], truncated: false }, 'exec-3')
    expect(rows).toHaveLength(1)
    expect(rows[0]).toMatchObject({ kind: 'process', depth: 0, onPath: true, replacedCount: 2 })
    if (rows[0]?.kind === 'process') expect(rows[0].process.exec_id).toBe('exec-3')
  })
})
