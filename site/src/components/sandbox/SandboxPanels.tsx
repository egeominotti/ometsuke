import { useMemo, useState } from 'react'
import { CopyButton, cx, Tag } from '@/components/Primitives'
import { KERNEL_BRIDGES, type SandboxEvent } from './sandboxData'

const SEV_TONE = {
  critical: 'critical',
  high: 'danger',
  medium: 'warning',
  low: 'info',
} as const

export function EventsLedgerView({
  events,
  nodeFilter,
  onClearNodeFilter,
}: {
  events: SandboxEvent[]
  nodeFilter: string
  onClearNodeFilter: () => void
}) {
  const [query, setQuery] = useState('')
  const [sev, setSev] = useState<string>('all')
  const [selectedId, setSelectedId] = useState(events[0]?.id ?? '')

  const filtered = useMemo(() => {
    const q = query.trim().toLowerCase()
    return events.filter((e) => {
      if (nodeFilter && e.node !== nodeFilter) return false
      if (sev !== 'all' && e.severity !== sev) return false
      if (!q) return true
      return (
        e.process.toLowerCase().includes(q) ||
        e.detail.toLowerCase().includes(q) ||
        e.node.toLowerCase().includes(q) ||
        e.hook.toLowerCase().includes(q)
      )
    })
  }, [events, nodeFilter, sev, query])

  const selected = filtered.find((e) => e.id === selectedId) ?? filtered[0]

  return (
    <div className="space-y-[10px]">
      <div className="flex flex-wrap items-center justify-between gap-[8px]">
        <div className="flex flex-wrap items-center gap-[8px]">
          <input
            type="search"
            value={query}
            onChange={(e) => setQuery(e.currentTarget.value)}
            aria-label="Filter sandbox events"
            placeholder="Filter hook, binary, node or detail…"
            className="h-[30px] w-[240px] border border-border-strong bg-surface-sunken px-[10px] font-mono text-code-sm text-ink rounded-sm"
          />
          {(['all', 'critical', 'high', 'medium', 'low'] as const).map((level) => (
            <button
              key={level}
              type="button"
              onClick={() => setSev(level)}
              className={cx(
                'h-[28px] border px-[8px] text-label uppercase tracking-[0.06em] rounded-sm',
                sev === level
                  ? 'border-live bg-surface-raised text-ink'
                  : 'border-border bg-surface text-ink-muted hover:text-ink',
              )}
            >
              {level}
            </button>
          ))}
          {nodeFilter && (
            <button
              type="button"
              onClick={onClearNodeFilter}
              className="h-[28px] border border-live bg-surface-raised px-[8px] font-mono text-code-sm text-live rounded-sm"
            >
              node={nodeFilter} ×
            </button>
          )}
        </div>
        <span className="font-mono text-code-sm text-ink-muted">{filtered.length} entries · printable() safe</span>
      </div>

      <div className="grid grid-cols-1 gap-[12px] lg:grid-cols-12">
        <div className="overflow-x-auto border border-border bg-surface lg:col-span-7">
          <table className="w-full border-collapse text-left font-mono text-code-sm">
            <thead>
              <tr className="border-b border-border bg-surface-sunken text-label uppercase text-ink-muted">
                <th className="px-[10px] py-[7px]">Time</th>
                <th className="px-[10px] py-[7px]">Node</th>
                <th className="px-[10px] py-[7px]">Severity</th>
                <th className="px-[10px] py-[7px]">Hook / Binary</th>
              </tr>
            </thead>
            <tbody>
              {filtered.map((ev) => {
                const active = selected?.id === ev.id
                return (
                  <tr
                    key={ev.id}
                    className={cx(
                      'border-b border-border last:border-b-0',
                      active ? 'bg-surface-raised shadow-[inset_2px_0_0_var(--live)]' : 'hover:bg-surface-sunken',
                    )}
                  >
                    <td className="px-[10px] py-[7px] text-ink-muted">{ev.at}</td>
                    <td className="px-[10px] py-[7px] text-ink">{ev.node}</td>
                    <td className="px-[10px] py-[7px]">
                      <Tag tone={SEV_TONE[ev.severity]}>{ev.severity}</Tag>
                    </td>
                    <td className="px-[10px] py-[7px]">
                      <button
                        type="button"
                        onClick={() => setSelectedId(ev.id)}
                        className="border-0 bg-transparent p-0 text-left font-mono text-code-sm text-link underline"
                      >
                        {ev.hook} · {ev.process}
                      </button>
                    </td>
                  </tr>
                )
              })}
            </tbody>
          </table>
        </div>

        {selected && (
          <div className="corner-ticks space-y-[10px] border border-border bg-surface p-[14px] lg:col-span-5">
            <div className="flex flex-wrap items-center justify-between gap-[6px]">
              <div className="flex items-center gap-[6px]">
                <Tag tone={SEV_TONE[selected.severity]}>{selected.severity}</Tag>
                <Tag tone="live">{selected.mitre}</Tag>
              </div>
              <span className="font-mono text-code-sm text-ink-muted">{selected.id}</span>
            </div>
            <div className="space-y-[4px]">
              <div className="text-label uppercase text-ink-muted">Process lineage (folded Ring 3)</div>
              <div className="border border-border bg-surface-sunken px-[10px] py-[6px] font-mono text-code-sm text-ink">
                {selected.lineage}
              </div>
            </div>
            <p className="m-0 text-body text-ink">{selected.detail}</p>
            <div className="border border-border bg-surface-sunken">
              <div className="flex items-center justify-between border-b border-border bg-surface px-[10px] py-[5px]">
                <span className="text-label uppercase text-ink-muted">Monitor-first TracingPolicy draft</span>
                <CopyButton text={selected.policyDraft} label="Copy YAML" />
              </div>
              <pre className="m-0 max-h-[150px] overflow-auto px-[10px] py-[8px] font-mono text-code-sm text-ink">
                <code>{selected.policyDraft}</code>
              </pre>
            </div>
          </div>
        )}
      </div>
    </div>
  )
}

export function KernelLiveView() {
  const [activeId, setActiveId] = useState(KERNEL_BRIDGES[0].id)
  const active = KERNEL_BRIDGES.find((b) => b.id === activeId) ?? KERNEL_BRIDGES[0]

  return (
    <div className="space-y-[12px]">
      <div className="grid grid-cols-1 gap-[12px] md:grid-cols-3">
        <div className="border border-border bg-surface p-[12px]">
          <div className="mb-[8px] font-mono text-label uppercase text-live">User Space · Ring 3</div>
          <div className="space-y-[6px]">
            {KERNEL_BRIDGES.map((b) => (
              <button
                key={b.id}
                type="button"
                aria-pressed={b.id === active.id}
                onClick={() => setActiveId(b.id)}
                className={cx(
                  'flex w-full items-center justify-between border px-[10px] py-[7px] text-left font-mono text-code-sm',
                  b.id === active.id ? 'border-live bg-surface-raised text-ink' : 'border-border bg-surface-sunken text-ink-muted',
                )}
              >
                <span className="truncate">{b.process}</span>
                <Tag tone={b.risk === 'critical' ? 'critical' : b.risk === 'warning' ? 'warning' : 'success'}>
                  PID {b.pid}
                </Tag>
              </button>
            ))}
          </div>
        </div>

        <div className="dot-grid flex flex-col justify-center gap-[8px] border border-border bg-surface-sunken p-[14px]">
          <div className="font-mono text-label uppercase text-warning">Syscall / eBPF Boundary · Tetragon</div>
          <div className="border border-live bg-surface p-[12px]">
            <div className="font-mono text-code-sm font-semibold text-ink">{active.hook}</div>
            <div className="mt-[4px] text-caption text-ink-muted">
              Cannot be prompt-injected from Ring 3 · {active.hits} observed transitions
            </div>
          </div>
          <div className="font-mono text-code-sm text-ink-muted">
            Ring 3 PID {active.pid} → eBPF verifier → {active.subsystem}
          </div>
        </div>

        <div className="corner-ticks border border-border bg-surface p-[14px]">
          <div className="mb-[8px] font-mono text-label uppercase text-success">Kernel Space · Ring 0 &amp; VMA Check</div>
          <div className="space-y-[8px]">
            <div className="font-mono text-subtitle text-ink">{active.subsystem}</div>
            <div className="text-caption text-ink-muted">{active.role}</div>
            <div className="border border-border bg-surface-sunken p-[10px] font-mono text-code-sm text-ink">
              {active.vmaNote}
            </div>
            <div className="text-caption text-ink-muted">
              Read-only /proc/&lt;pid&gt;/maps inspection — Ometsuke never opens /proc/&lt;pid&gt;/mem.
            </div>
          </div>
        </div>
      </div>
    </div>
  )
}
