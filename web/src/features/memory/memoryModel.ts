import type { components } from '@/api/generated/schema'
import type { Tone } from '@/domain/sentence'

type S = components['schemas']

export type HostMemoryOverview = S['HostMemoryOverview']
export type ProcessMemorySummary = S['ProcessMemorySummary']
export type ProcessMemoryReport = S['ProcessMemoryReport']
export type MemoryRegion = S['MemoryRegion']
export type MemoryFinding = S['MemoryFinding']
export type MemoryEventRef = S['MemoryEventRef']

export function formatMemKB(kb: number): string {
  if (kb <= 0) return '0 KiB'
  if (kb >= 1024 * 1024) return `${(kb / (1024 * 1024)).toFixed(2)} GiB`
  if (kb >= 1024) return `${(kb / 1024).toFixed(1)} MiB`
  return `${String(kb)} KiB`
}

export function severityTone(sev: string): { tone: Tone; filled: boolean; fillClass: string; strokeClass: string } {
  switch (sev) {
    case 'critical':
      return { tone: 'danger', filled: true, fillClass: 'fill-danger', strokeClass: 'stroke-danger' }
    case 'high':
      return { tone: 'danger', filled: false, fillClass: 'fill-danger', strokeClass: 'stroke-danger' }
    case 'medium':
      return { tone: 'warning', filled: false, fillClass: 'fill-warning', strokeClass: 'stroke-warning' }
    case 'low':
      return { tone: 'live', filled: false, fillClass: 'fill-live', strokeClass: 'stroke-live' }
    default:
      return { tone: 'info', filled: false, fillClass: 'fill-live', strokeClass: 'stroke-border-strong' }
  }
}

export function seccompMeta(mode: number): { label: string; tone: Tone } {
  switch (mode) {
    case 2:
      return { label: 'seccomp: filter', tone: 'success' }
    case 1:
      return { label: 'seccomp: strict', tone: 'success' }
    default:
      return { label: 'seccomp: off', tone: 'warning' }
  }
}

export function flagMeta(flag: string): { label: string; tone: Tone; filled: boolean } {
  switch (flag) {
    case 'memfd-exec':
      return { label: 'memfd exec', tone: 'danger', filled: true }
    case 'heap-exec':
      return { label: 'heap exec', tone: 'danger', filled: true }
    case 'stack-exec':
      return { label: 'stack exec', tone: 'danger', filled: true }
    case 'rwx':
      return { label: 'RWX W^X', tone: 'danger', filled: false }
    case 'anon-exec':
      return { label: 'anon exec', tone: 'warning', filled: false }
    case 'deleted-exec':
      return { label: 'deleted', tone: 'warning', filled: false }
    case 'tmp-lib':
      return { label: 'tmp .so', tone: 'warning', filled: false }
    default:
      return { label: flag, tone: 'info', filled: false }
  }
}

export function regionKindTone(kind: MemoryRegion['kind']): Tone {
  switch (kind) {
    case 'memfd':
      return 'danger'
    case 'anon':
      return 'warning'
    case 'binary':
      return 'live'
    case 'heap':
    case 'stack':
      return 'success'
    default:
      return 'info'
  }
}
