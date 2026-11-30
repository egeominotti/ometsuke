import type { components } from '@/api/generated/schema'
import type { Tone } from '@/domain/sentence'

export type CatalogPolicy = components['schemas']['CatalogPolicy']
export type PolicyCategory = 'all' | components['schemas']['CatalogPolicyCategory']
export type HookFamily = 'all' | 'syscall' | 'file' | 'network' | 'exec'

export interface CategoryMeta {
  id: PolicyCategory
  label: string
  tone: Tone
}

export const CATEGORIES: CategoryMeta[] = [
  { id: 'all', label: 'All', tone: 'live' },
  { id: 'kernel-hardening', label: 'Kernel hardening', tone: 'warning' },
  { id: 'network', label: 'Network', tone: 'live' },
  { id: 'credentials', label: 'Credentials', tone: 'warning' },
  { id: 'escape', label: 'Escape', tone: 'danger' },
  { id: 'execution', label: 'Execution', tone: 'info' },
  { id: 'persistence', label: 'Persistence', tone: 'danger' },
  { id: 'integrity', label: 'Integrity', tone: 'info' },
  { id: 'ai-agents', label: 'AI Agents', tone: 'live' },
]

export const HOOK_FAMILIES: { id: HookFamily; label: string }[] = [
  { id: 'all', label: 'All hooks' },
  { id: 'syscall', label: 'Syscalls' },
  { id: 'file', label: 'File hooks' },
  { id: 'network', label: 'Network' },
  { id: 'exec', label: 'Exec / Bprm' },
]

export function categoryTone(category: CatalogPolicy['category']): Tone {
  const found = CATEGORIES.find((c) => c.id === category)
  return found ? found.tone : 'info'
}

export function categoryLabel(category: CatalogPolicy['category']): string {
  const found = CATEGORIES.find((c) => c.id === category)
  return found ? found.label : category
}

export interface ParsedPolicyMeta {
  hooks: string[]
  isSyscall: boolean
  targets: string[]
  family: Exclude<HookFamily, 'all'>
}

/** Extracts kernel hook names, syscall flag and selector targets from curated YAML for fast scanning. */
export function parsePolicyMeta(yaml: string): ParsedPolicyMeta {
  const hooks: string[] = []
  const targets: string[] = []
  let isSyscall = false
  let inValues = false

  for (const raw of yaml.split('\n')) {
    const trimmed = raw.trim()
    if (trimmed.startsWith('- call:') || trimmed.startsWith('call:')) {
      const hook = trimmed.replace(/^-?\s*call:\s*/, '').replace(/^["']|["']$/g, '')
      if (hook !== '' && !hooks.includes(hook)) hooks.push(hook)
      inValues = false
      continue
    }
    if (trimmed === 'syscall: true') {
      isSyscall = true
      continue
    }
    if (trimmed === 'values:') {
      inValues = true
      continue
    }
    if (inValues) {
      if (trimmed.startsWith('- ')) {
        const val = trimmed
          .slice(2)
          .trim()
          .replace(/^["']|["']$/g, '')
        if (val !== '' && !targets.includes(val)) targets.push(val)
      } else if (trimmed !== '') {
        inValues = false
      }
    }
  }

  let family: Exclude<HookFamily, 'all'> = 'file'
  if (isSyscall || hooks.some((h) => h.startsWith('sys_'))) {
    family = 'syscall'
  } else if (hooks.some((h) => h.includes('tcp_') || h.includes('socket'))) {
    family = 'network'
  } else if (hooks.some((h) => h.includes('bprm') || h.includes('ptrace'))) {
    family = 'exec'
  }
  return { hooks, isSyscall, targets, family }
}
