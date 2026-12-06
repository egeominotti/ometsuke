import { useActiveNode } from '@/api/nodeScope'
import { AppLink } from '@/components/AppLink'
import { ButtonLink } from '@/components/Button'
import { DefinitionList } from '@/components/DefinitionList'
import { Panel } from '@/components/Panel'
import { Tag } from '@/components/Tag'
import { printable } from '@/domain/ids'
import { daySecond } from '@/domain/time'
import {
  destClassMeta,
  type FirewallFlowEdge,
  type FirewallWorkloadGate,
  formatEndpoint,
  gateModeTone,
  verdictMeta,
} from './firewallModel'

export interface FirewallFlowInspectorProps {
  flow: FirewallFlowEdge | undefined
  workloads: FirewallWorkloadGate[]
}

/** Sticky corner-ticked inspector for a selected live firewall flow edge. */
export function FirewallFlowInspector({ flow, workloads }: FirewallFlowInspectorProps) {
  const activeNode = useActiveNode()
  if (flow === undefined) {
    return (
      <Panel as="aside" aria-label="Selected firewall flow inspector" className="p-[20px]">
        <p className="m-0 text-caption text-ink-muted">
          Select any outbound connection or topology verdict diamond to inspect its workload gate, eBPF hook, destination class and rule links.
        </p>
      </Panel>
    )
  }

  const v = verdictMeta(flow.verdict)
  const cls = destClassMeta(flow.dest_class)
  const gate = workloads.find((w) => w.name === flow.workload)
  const endpoint = formatEndpoint(flow.dest_addr, flow.dest_port)

  const rows = [
    { label: 'Destination', value: `${printable(endpoint)} (${printable(flow.protocol.toUpperCase())})`, mono: true },
    { label: 'Risk class', value: cls.label },
    { label: 'Workload', value: `${printable(flow.workload)} · ${printable(flow.workload_kind)}`, mono: true },
    { label: 'Process / PID', value: `${printable(flow.binary)} (${String(flow.pid)})`, mono: true },
    ...(flow.container_id !== '' ? [{ label: 'Container ID', value: printable(flow.container_id), mono: true }] : []),
    { label: 'eBPF hook', value: printable(flow.hook), mono: true },
    { label: 'Policy / gate', value: printable(flow.policy || 'base network observer'), mono: true },
    { label: 'Observed hits', value: `${String(flow.hits)} connection(s)`, mono: true },
    { label: 'Last seen', value: daySecond(flow.last_at), mono: true },
  ]

  const egressHref = gate ? `/protection/egress?target=${encodeURIComponent(gate.key)}` : '/protection/egress'
  const nodeQs = activeNode ? `&node=${encodeURIComponent(activeNode)}` : ''

  return (
    <Panel
      as="aside"
      ticks
      aria-label={`Inspecting flow to ${printable(endpoint)}`}
      className="flex min-w-0 flex-col gap-[14px] p-[20px] lg:sticky lg:top-[20px]"
    >
      <div className="flex flex-col gap-[6px]">
        <div className="flex flex-wrap items-center gap-[8px]">
          <h2 className="m-0 font-mono text-subtitle">{printable(endpoint)}</h2>
          <Tag tone={v.tone} filled={v.filled}>
            {v.label}
          </Tag>
          <Tag tone={cls.tone}>{cls.label}</Tag>
        </div>
        <p className="m-0 text-caption text-ink-muted">
          {`${printable(flow.workload)} (${printable(flow.binary)}, PID ${String(flow.pid)}) crossing ${printable(flow.hook)}.`}
        </p>
      </div>

      <DefinitionList labelWidth={112} rows={rows} />

      {gate !== undefined && (
        <div className="flex flex-col gap-[8px] border-t border-border pt-[12px]">
          <span className="text-label text-ink-muted uppercase">Workload cgroup gate</span>
          <div className="flex flex-wrap items-center justify-between gap-[8px] border border-border bg-surface-sunken px-[12px] py-[8px]">
            <div className="flex min-w-0 flex-col gap-[2px]">
              <span className="truncate font-mono text-code-sm font-semibold text-ink">{printable(gate.key)}</span>
              <span className="font-mono text-code-sm text-ink-muted">
                {`${String(gate.rule_count)} allowlist rule(s) · ${String(gate.flows)} flow(s) · ${String(gate.flagged)} flagged · ${String(gate.blocked)} blocked`}
              </span>
            </div>
            <Tag tone={gateModeTone(gate.mode)}>{printable(gate.mode)}</Tag>
          </div>
        </div>
      )}

      <div className="flex flex-wrap items-center gap-[10px] border-t border-border pt-[12px]">
        {activeNode === null && (
          <AppLink href={egressHref} className="text-caption font-semibold">
            Configure egress allowlist
          </AppLink>
        )}
        {flow.pid >= 2 && (
          <>
            <AppLink href={`/memory/${String(flow.pid)}`} className="text-caption">
              Memory forensics
            </AppLink>
            <ButtonLink variant="outline" size={28} href={`/actions/execute?kind=freeze-process&pid=${String(flow.pid)}${nodeQs}`}>
              Freeze PID
            </ButtonLink>
          </>
        )}
        {flow.container_id !== '' && (
          <AppLink href={`/tree/${encodeURIComponent(flow.container_id)}`} className="text-caption">
            Open process tree
          </AppLink>
        )}
        <AppLink href="/policies/load?catalog=1" className="text-caption">
          Network policies catalog
        </AppLink>
      </div>
    </Panel>
  )
}
