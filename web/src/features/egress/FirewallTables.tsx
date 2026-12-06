import { useActiveNode } from '@/api/nodeScope'
import { AppLink } from '@/components/AppLink'
import { Panel } from '@/components/Panel'
import { Tag } from '@/components/Tag'
import { printable } from '@/domain/ids'
import {
  type FirewallSocketInfo,
  type FirewallWorkloadGate,
  formatEndpoint,
  gateModeTone,
} from './firewallModel'

export function FirewallListenersTable({ listeners, needle }: { listeners: FirewallSocketInfo[]; needle: string }) {
  const rows = listeners.filter((l) => {
    if (needle === '') return true
    const ep = formatEndpoint(l.local_addr, l.local_port).toLowerCase()
    return ep.includes(needle) || l.protocol.toLowerCase().includes(needle) || l.scope.toLowerCase().includes(needle)
  })
  return (
    <Panel as="section" scroll label="Live host listening sockets">
      <div role="table" aria-label="Live host listening sockets" className="min-w-[680px]">
        <div
          role="row"
          className="grid grid-cols-[90px_minmax(0,1fr)_120px_110px_110px] bg-surface-sunken px-[16px] py-[8px] text-label text-ink-muted uppercase"
        >
          <div role="columnheader">Proto</div>
          <div role="columnheader">Bind address</div>
          <div role="columnheader">Port</div>
          <div role="columnheader">State</div>
          <div role="columnheader">Exposure</div>
        </div>
        {rows.length === 0 ? (
          <p className="m-0 px-[16px] py-[14px] text-caption text-ink-muted">No matching listening sockets on this host.</p>
        ) : (
          rows.map((l, idx) => (
            <div
              key={`${l.protocol}-${l.local_addr}-${String(l.local_port)}-${String(idx)}`}
              role="row"
              className="grid grid-cols-[90px_minmax(0,1fr)_120px_110px_110px] items-center border-t border-border px-[16px] py-[9px] font-mono text-code-sm"
            >
              <div role="cell" className="uppercase text-ink-muted">
                {printable(l.protocol)}
              </div>
              <div role="cell" className="font-semibold text-ink">
                {printable(formatEndpoint(l.local_addr, l.local_port))}
              </div>
              <div role="cell" className="text-ink-muted">
                {String(l.local_port)}
              </div>
              <div role="cell" className="text-ink-muted">
                {printable(l.state)}
              </div>
              <div role="cell">
                <Tag tone={l.scope === 'exposed' ? 'warning' : 'success'}>{printable(l.scope)}</Tag>
              </div>
            </div>
          ))
        )}
      </div>
    </Panel>
  )
}

export function FirewallWorkloadsTable({ workloads, needle }: { workloads: FirewallWorkloadGate[]; needle: string }) {
  const activeNode = useActiveNode()
  const rows = workloads.filter((w) => {
    if (needle === '') return true
    return (
      w.name.toLowerCase().includes(needle) ||
      w.key.toLowerCase().includes(needle) ||
      w.kind.toLowerCase().includes(needle) ||
      w.mode.toLowerCase().includes(needle)
    )
  })
  return (
    <Panel as="section" scroll label="Firewall workload cgroup gates">
      <div role="table" aria-label="Firewall workload cgroup gates" className="min-w-[760px]">
        <div
          role="row"
          className="grid grid-cols-[minmax(0,1fr)_100px_110px_90px_90px_90px_110px] bg-surface-sunken px-[16px] py-[8px] text-label text-ink-muted uppercase"
        >
          <div role="columnheader">Workload</div>
          <div role="columnheader">Kind</div>
          <div role="columnheader">Gate mode</div>
          <div role="columnheader" className="text-right">
            Rules
          </div>
          <div role="columnheader" className="text-right">
            Flows
          </div>
          <div role="columnheader" className="text-right">
            Flag / Blk
          </div>
          <div role="columnheader" className="text-right">
            Allowlist
          </div>
        </div>
        {rows.length === 0 ? (
          <p className="m-0 px-[16px] py-[14px] text-caption text-ink-muted">No workloads discovered yet.</p>
        ) : (
          rows.map((w) => (
            <div
              key={w.key}
              role="row"
              className="grid grid-cols-[minmax(0,1fr)_100px_110px_90px_90px_90px_110px] items-center border-t border-border px-[16px] py-[10px] font-mono text-code-sm"
            >
              <div role="cell" className="flex min-w-0 flex-col">
                <span className="truncate font-semibold text-ink">{printable(w.name)}</span>
                <span className="truncate text-caption text-ink-muted">{printable(w.key)}</span>
              </div>
              <div role="cell" className="text-ink-muted">
                {printable(w.kind)}
              </div>
              <div role="cell">
                <Tag tone={gateModeTone(w.mode)}>{printable(w.mode)}</Tag>
              </div>
              <div role="cell" className="text-right text-ink-muted">
                {String(w.rule_count)}
              </div>
              <div role="cell" className="text-right text-ink">
                {String(w.flows)}
              </div>
              <div role="cell" className="text-right">
                <span className={w.blocked > 0 ? 'font-semibold text-danger' : w.flagged > 0 ? 'font-semibold text-warning' : 'text-ink-muted'}>
                  {`${String(w.flagged)} / ${String(w.blocked)}`}
                </span>
              </div>
              <div role="cell" className="text-right">
                {activeNode === null ? (
                  <AppLink href={`/protection/egress?target=${encodeURIComponent(w.key)}`}>Review</AppLink>
                ) : (
                  <span className="text-ink-muted">Hub-local</span>
                )}
              </div>
            </div>
          ))
        )}
      </div>
    </Panel>
  )
}
