import { describe, expect, it } from 'vitest'
import { buildProcessTree, type KernelProcessNode } from './kernelTree'

function mkProc(pid: number, ppid: number): KernelProcessNode {
  return {
    pid,
    ppid,
    name: `proc-${String(pid)}`,
    binary: `/usr/bin/proc-${String(pid)}`,
    cmdline: `/usr/bin/proc-${String(pid)}`,
    space: 'user',
    subsystem: 'general',
    state: 'S',
    uid: 0,
    threads: 1,
    rss_kb: 128,
    container: '',
    container_id: '',
    recent_events: 0,
    active_hooks: [],
  }
}

describe('buildProcessTree', () => {
  it('preserves cyclic PPID subtrees without dropping nodes or recursing infinitely', () => {
    const nodes = [mkProc(1, 0), mkProc(10, 11), mkProc(11, 10), mkProc(12, 11)]
    const rows = buildProcessTree(nodes)
    expect(rows.map((r) => r.node.pid)).toEqual([1, 10, 11, 12])
  })
})
