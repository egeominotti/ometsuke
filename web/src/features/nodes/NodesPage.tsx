import { useSearchParams } from 'react-router'
import type { components } from '@/api/generated/schema'
import { usePending } from '@/api/hooks/usePending'
import { AppLink } from '@/components/AppLink'
import { ButtonLink } from '@/components/Button'
import { DefinitionList, type DefinitionRow } from '@/components/DefinitionList'
import { PageHeader } from '@/components/PageHeader'
import { Panel } from '@/components/Panel'
import { SectionSeal } from '@/components/SectionSeal'
import { StatePanel } from '@/components/StatePanel'
import { Tag } from '@/components/Tag'
import { count, printable } from '@/domain/ids'
import { daySecond } from '@/domain/time'
import { FleetForensicsPanel } from './FleetForensicsPanel'
import { NodePolicyForm } from './NodePolicyForm'

type S = components['schemas']

const STATUS_TONE = {
  online: 'success',
  degraded: 'warning',
  offline: 'danger',
} as const

function summaryText(nodes: S['FleetNode'][]): string {
  if (nodes.length === 0) return 'No remote node agents have reported to this hub yet.'
  const online = nodes.filter((n) => n.status === 'online').length
  const degraded = nodes.filter((n) => n.status === 'degraded').length
  const offline = nodes.filter((n) => n.status === 'offline').length
  return `${count(nodes.length)} managed ${nodes.length === 1 ? 'node' : 'nodes'}: ${count(online)} online, ${count(degraded)} degraded, ${count(offline)} offline.`
}

function nodeRows(node: S['FleetNode']): DefinitionRow[] {
  const labelEntries = Object.entries(node.labels)
    .sort(([a], [b]) => a.localeCompare(b))
    .map(([k, v]) => `${printable(k)}=${printable(v)}`)
    .join(', ')
  return [
    { label: 'Node ID', value: printable(node.id), mono: true },
    { label: 'Hostname', value: printable(node.hostname), mono: true },
    { label: 'Cluster', value: node.cluster === '' ? 'standalone' : printable(node.cluster), mono: true },
    { label: 'Tetragon', value: node.tetragon_version === '' ? 'unknown' : printable(node.tetragon_version), mono: true },
    { label: 'Kernel', value: node.kernel_version === '' ? 'unknown' : printable(node.kernel_version), mono: true },
    { label: 'Events lost', value: count(node.loss_count), mono: true },
    { label: 'Last heartbeat', value: daySecond(node.last_seen), mono: true },
    ...(node.capabilities.length > 0 ? [{ label: 'Capabilities', value: node.capabilities.map(printable).join(', '), mono: true }] : []),
    ...(labelEntries !== '' ? [{ label: 'Labels', value: labelEntries, mono: true }] : []),
  ]
}

function NodeDetail({ node }: { node: S['FleetNode'] }) {
  const desired = usePending(['fleet', 'policies', node.id], (c) => c.fleet.policies(node.id))
  return (
    <Panel as="aside" ticks aria-label="Selected node" className="flex min-w-0 flex-[2_1_360px] flex-col gap-[16px] p-[20px]">
      <div className="flex flex-wrap items-center gap-[10px]">
        <Tag tone={STATUS_TONE[node.status]} size="head">
          {node.status}
        </Tag>
        <h2 className="m-0 text-subtitle">{printable(node.id)}</h2>
      </div>
      <DefinitionList labelWidth={112} rows={nodeRows(node)} />
      <div className="flex flex-wrap gap-[8px]">
        <ButtonLink variant="primary" href={'/events?node=' + encodeURIComponent(node.id)}>
          View node events
        </ButtonLink>
      </div>
      <div className="flex flex-col gap-[8px] border-t border-border pt-[12px]">
        <h3 className="m-0 text-label text-ink-muted uppercase">Desired policies</h3>
        {desired.status === 'loading' && <span className="text-caption text-ink-muted">Reading desired policies…</span>}
        {desired.status === 'ready' && desired.data.length === 0 && (
          <p className="m-0 text-caption text-ink-muted">No fleet policies assigned to this node.</p>
        )}
        {desired.status === 'ready' &&
          desired.data.map((policy) => (
            <div key={`${policy.node_id}:${policy.name}`} className="flex flex-col gap-[4px] border border-border bg-bg p-[10px]">
              <div className="flex flex-wrap items-center gap-[8px]">
                <span className="font-mono text-code-sm font-medium">{printable(policy.name)}</span>
                <Tag tone={policy.mode === 'enforce' ? 'warning' : 'live'}>{policy.mode}</Tag>
                <span className="text-caption text-ink-muted">
                  {policy.node_id === '' ? 'all nodes' : printable(policy.node_id)} · rev {String(policy.revision)}
                </span>
              </div>
              <span className="text-caption text-ink-muted">
                Sealed by {printable(policy.sealed_by)} · {printable(policy.reason)}
              </span>
            </div>
          ))}
      </div>
    </Panel>
  )
}

export function NodesPage() {
  const [params, setParams] = useSearchParams()
  const nodes = usePending(['fleet', 'nodes'], (c) => c.fleet.listNodes(), true, 10_000)
  const selectedId = params.get('node') ?? undefined
  const selected =
    nodes.status === 'ready' ? (nodes.data.find((n) => n.id === selectedId) ?? nodes.data[0]) : undefined

  return (
    <>
      <PageHeader seal={<SectionSeal icon="settings" size={32} />} title="Nodes">
        <AppLink href="/policies">Local policies</AppLink>
      </PageHeader>
      {nodes.status === 'loading' && <StatePanel state="loading">Reading fleet nodes</StatePanel>}
      {nodes.status === 'unavailable' && <StatePanel state="empty">{nodes.why.text}</StatePanel>}
      {nodes.status === 'error' && (
        <StatePanel state="error" onRetry={() => nodes.retry()}>
          {nodes.message}
        </StatePanel>
      )}
      {nodes.status === 'ready' && (
        <>
          <p className="m-0 max-w-[78ch] text-[15px] leading-[22px]">{summaryText(nodes.data)}</p>
          {nodes.data.length === 0 ? (
            <Panel className="flex flex-col items-start gap-[10px] p-[20px]">
              <p className="m-0">Start an agent on any Linux host or Kubernetes node to report into this hub.</p>
              <code className="font-mono text-code-sm text-ink-muted">
                ometsuke agent -hub https://hub.example.test -node-id worker-01
              </code>
            </Panel>
          ) : (
            <div className="flex flex-wrap items-start gap-[16px]">
              <Panel as="section" aria-label="Managed nodes" className="min-w-0 flex-[3_1_520px] overflow-x-auto">
                <table className="w-full border-collapse text-left text-body">
                  <thead>
                    <tr className="border-b border-border text-label text-ink-muted uppercase">
                      <th className="px-[16px] py-[10px] font-semibold">Node</th>
                      <th className="px-[12px] py-[10px] font-semibold">Cluster</th>
                      <th className="px-[12px] py-[10px] font-semibold">Status</th>
                      <th className="px-[12px] py-[10px] font-semibold">Tetragon</th>
                      <th className="px-[12px] py-[10px] font-semibold">Lost</th>
                      <th className="px-[16px] py-[10px] font-semibold">Last seen</th>
                    </tr>
                  </thead>
                  <tbody>
                    {nodes.data.map((node) => {
                      const active = selected?.id === node.id
                      return (
                        <tr
                          key={node.id}
                          className={
                            active
                              ? 'border-b border-border bg-(--figure-selected) shadow-[inset_2px_0_0_var(--live)]'
                              : 'border-b border-border last:border-b-0'
                          }
                        >
                          <td className="px-[16px] py-[10px] font-mono text-code-sm">
                            <button
                              type="button"
                              aria-pressed={active}
                              onClick={() => setParams({ node: node.id }, { replace: true })}
                              className="cursor-pointer border-0 bg-transparent p-0 font-mono text-code-sm text-link underline [font-family:inherit]"
                            >
                              {printable(node.id)}
                            </button>
                          </td>
                          <td className="px-[12px] py-[10px] font-mono text-code-sm text-ink-muted">
                            {node.cluster === '' ? 'standalone' : printable(node.cluster)}
                          </td>
                          <td className="px-[12px] py-[10px]">
                            <Tag tone={STATUS_TONE[node.status]}>{node.status}</Tag>
                          </td>
                          <td className="px-[12px] py-[10px] font-mono text-code-sm">{printable(node.tetragon_version || 'unknown')}</td>
                          <td className="px-[12px] py-[10px] font-mono text-code-sm">{count(node.loss_count)}</td>
                          <td className="px-[16px] py-[10px] font-mono text-code-sm text-ink-muted">{daySecond(node.last_seen)}</td>
                        </tr>
                      )
                    })}
                  </tbody>
                </table>
              </Panel>
              {selected !== undefined && <NodeDetail key={selected.id} node={selected} />}
            </div>
          )}
          <NodePolicyForm key={selected?.id ?? 'all'} selectedNodeId={selected?.id} />
          <FleetForensicsPanel />
        </>
      )}
    </>
  )
}
