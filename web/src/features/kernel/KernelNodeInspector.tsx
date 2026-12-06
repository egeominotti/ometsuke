import { useActiveNode } from '@/api/nodeScope'
import { AppLink } from '@/components/AppLink'
import { Button, ButtonLink } from '@/components/Button'
import { DefinitionList } from '@/components/DefinitionList'
import { Panel } from '@/components/Panel'
import { Tag } from '@/components/Tag'
import { useCopy } from '@/components/useCopy'
import { printable } from '@/domain/ids'
import { type KernelHookBridge, type KernelProcessNode, formatRSS, stateLabel } from './kernelTree'

export interface KernelNodeInspectorProps {
  node: KernelProcessNode | undefined
  allNodes: KernelProcessNode[]
  bridges: KernelHookBridge[]
  onSelectPid: (pid: number) => void
}

/** Sticky corner-ticked inspector for a selected kernel-space thread or user-space process. */
export function KernelNodeInspector({ node, allNodes, bridges, onSelectPid }: KernelNodeInspectorProps) {
  const activeNode = useActiveNode()
  const copyProc = useCopy()
  if (node === undefined) {
    return (
      <Panel as="aside" aria-label="Selected process inspector" className="p-[20px]">
        <p className="m-0 text-caption text-ink-muted">
          Select any kernel thread (Ring 0) or user-space process (Ring 3) to inspect its parent-child lineage and active eBPF hooks.
        </p>
      </Panel>
    )
  }

  const parent = allNodes.find((n) => n.pid === node.ppid)
  const children = allNodes.filter((n) => n.ppid === node.pid && n.pid !== node.pid)
  const nodeBridges = bridges.filter((b) => b.pid === node.pid)
  const st = stateLabel(node.state)
  const nodeQs = activeNode ? `&node=${encodeURIComponent(activeNode)}` : ''

  const rows = [
    { label: 'PID / PPID', value: `${String(node.pid)} / ${String(node.ppid)}`, mono: true },
    { label: 'Execution ring', value: node.space === 'kernel' ? 'Kernel space (Ring 0)' : 'User space (Ring 3)' },
    { label: 'Subsystem / role', value: printable(node.subsystem), mono: true },
    { label: 'UID / threads', value: `uid=${String(node.uid)} · ${String(node.threads)} thread(s)`, mono: true },
    { label: 'Memory (RSS)', value: formatRSS(node.rss_kb, node.space), mono: true },
    { label: 'Binary', value: printable(node.binary), mono: true },
    ...(node.cmdline !== '' && node.cmdline !== node.binary ? [{ label: 'Command', value: printable(node.cmdline), mono: true }] : []),
    ...(node.container_id !== '' ? [{ label: 'Container', value: printable(node.container || node.container_id), mono: true }] : []),
    { label: 'Recent Tetragon', value: `${String(node.recent_events)} recorded event(s)`, mono: true },
  ]

  return (
    <Panel as="aside" ticks aria-label={`Inspecting PID ${String(node.pid)}`} className="flex min-w-0 flex-col gap-[14px] p-[20px] lg:sticky lg:top-[20px]">
      <div className="flex flex-col gap-[6px]">
        <div className="flex flex-wrap items-center gap-[8px]">
          <h2 className="m-0 font-mono text-subtitle">{`${printable(node.name)} (${String(node.pid)})`}</h2>
          <Tag tone={node.space === 'kernel' ? 'warning' : 'live'}>{node.space === 'kernel' ? 'Ring 0 · Kernel' : 'Ring 3 · User'}</Tag>
          <Tag tone={st.tone}>{st.text}</Tag>
        </div>
        <div className="flex flex-wrap items-center gap-[10px]">
          {node.space === 'user' && (
            <AppLink href={`/memory/${String(node.pid)}`} className="text-caption font-semibold">
              Inspect process memory &amp; VMAs
            </AppLink>
          )}
          {node.space === 'user' && node.pid >= 2 && (
            <ButtonLink variant="outline" size={28} href={`/actions/execute?kind=freeze-process&pid=${String(node.pid)}${nodeQs}`}>
              Freeze (SIGSTOP)
            </ButtonLink>
          )}
          <Button
            variant="outline"
            size={28}
            onClick={() => copyProc.copy(node.cmdline ? `PID ${String(node.pid)}: ${node.cmdline}` : `PID ${String(node.pid)}: ${node.binary}`)}
          >
            {copyProc.said || 'Copy PID / cmd'}
          </Button>
          {node.container_id !== '' && (
            <AppLink href={'/tree/' + encodeURIComponent(node.container_id)} className="text-caption">
              {`Open container process tree (${printable(node.container || node.container_id)})`}
            </AppLink>
          )}
        </div>
      </div>

      <DefinitionList labelWidth={112} rows={rows} />

      <div className="flex flex-col gap-[8px] border-t border-border pt-[12px]">
        <span className="text-label text-ink-muted uppercase">Process relationships</span>
        <div className="flex flex-wrap items-center gap-[6px]">
          <span className="text-caption text-ink-muted">Parent:</span>
          {parent ? (
            <Button variant="outline" size={28} onClick={() => onSelectPid(parent.pid)}>
              {`${printable(parent.name)} (${String(parent.pid)})`}
            </Button>
          ) : (
            <span className="font-mono text-code-sm text-ink-muted">{`PID ${String(node.ppid)} (root)`}</span>
          )}
        </div>
        <div className="flex flex-col gap-[6px]">
          <span className="text-caption text-ink-muted">{`Direct children (${String(children.length)}):`}</span>
          {children.length === 0 ? (
            <span className="text-caption text-ink-muted">No active child processes.</span>
          ) : (
            <div className="flex flex-wrap gap-[6px]">
              {children.slice(0, 12).map((kid) => (
                <Button key={kid.pid} variant="outline" size={28} onClick={() => onSelectPid(kid.pid)}>
                  {`${printable(kid.name)} (${String(kid.pid)})`}
                </Button>
              ))}
              {children.length > 12 && (
                <span className="self-center font-mono text-code-sm text-ink-muted">{`+${String(children.length - 12)} more`}</span>
              )}
            </div>
          )}
        </div>
      </div>

      <div className="flex flex-col gap-[8px] border-t border-border pt-[12px]">
        <span className="text-label text-ink-muted uppercase">Active eBPF / Syscall bridges</span>
        {nodeBridges.length === 0 ? (
          <span className="text-caption text-ink-muted">No recent Tetragon hooks fired by this PID.</span>
        ) : (
          <div className="flex flex-col gap-[6px]">
            {nodeBridges.map((br) => (
              <div key={`${String(br.pid)}-${br.hook}`} className="flex items-center justify-between gap-[8px] border border-border bg-surface-sunken px-[10px] py-[6px]">
                <div className="flex min-w-0 flex-col">
                  <span className="font-mono text-code-sm font-medium text-ink">{printable(br.hook)}</span>
                  <span className="font-mono text-code-sm text-ink-muted">
                    {`→ kernel:${printable(br.kernel_subsystem)}${br.policy !== '' ? ` · ${printable(br.policy)}` : ''}`}
                  </span>
                </div>
                <Tag tone="warning">{`${String(br.hits)}x`}</Tag>
              </div>
            ))}
          </div>
        )}
      </div>
    </Panel>
  )
}
