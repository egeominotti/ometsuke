import { useQueryClient } from '@tanstack/react-query'
import { useState } from 'react'
import { useNavigate } from 'react-router'
import { type FleetNodePQ, fleetAdminApi } from '@/api/fleetAdmin'
import { messageOf } from '@/api/hooks/loadable'
import { useAuthIdentity } from '@/api/hooks/useAuthIdentity'
import { useOperatorAccess } from '@/api/hooks/useOperatorAccess'
import { usePending } from '@/api/hooks/usePending'
import { setActiveNode, useActiveNode } from '@/api/nodeScope'
import { Button, ButtonLink } from '@/components/Button'
import { DefinitionList, type DefinitionRow } from '@/components/DefinitionList'
import { Panel } from '@/components/Panel'
import { Tag } from '@/components/Tag'
import { useCopy } from '@/components/useCopy'
import { count, printable } from '@/domain/ids'
import { daySecond } from '@/domain/time'

const STATUS_TONE = {
  online: 'success',
  degraded: 'warning',
  offline: 'danger',
} as const

function nodeRows(node: FleetNodePQ): DefinitionRow[] {
  const labels = node.labels ?? {}
  const labelEntries = Object.entries(labels)
    .sort(([a], [b]) => a.localeCompare(b))
    .map(([k, v]) => `${printable(k)}=${printable(v)}`)
    .join(', ')
  const capabilities = node.capabilities ?? []
  return [
    { label: 'Node ID', value: printable(node.id), mono: true },
    { label: 'Hostname', value: printable(node.hostname), mono: true },
    { label: 'Cluster', value: !node.cluster ? 'standalone' : printable(node.cluster), mono: true },
    { label: 'Tetragon', value: !node.tetragon_version ? 'unknown' : printable(node.tetragon_version), mono: true },
    { label: 'Kernel', value: !node.kernel_version ? 'unknown' : printable(node.kernel_version), mono: true },
    { label: 'Events lost', value: count(node.loss_count), mono: true },
    { label: 'Last heartbeat', value: daySecond(node.last_seen), mono: true },
    ...(node.crypto_suite ? [{ label: 'PQ suite', value: printable(node.crypto_suite), mono: true }] : []),
    ...(node.tls_kex ? [{ label: 'TLS KEX', value: printable(node.tls_kex), mono: true }] : []),
    ...(node.tunnel_live !== undefined ? [{ label: 'Reverse tunnel', value: node.tunnel_live ? 'live' : 'disconnected', mono: true }] : []),
    ...(node.allow_remote_actions !== undefined
      ? [{ label: 'Remote actions', value: node.allow_remote_actions ? 'enabled (sealed)' : 'disabled (read-only)', mono: true }]
      : []),
    ...(node.dfir_risk_score !== undefined ? [{ label: 'DFIR risk', value: `${String(node.dfir_risk_score)}/100`, mono: true }] : []),
    ...(node.hardening_score !== undefined && node.hardening_score > 0
      ? [{ label: 'Hardening', value: `${String(node.hardening_score)}%`, mono: true }]
      : []),
    ...(capabilities.length > 0 ? [{ label: 'Capabilities', value: capabilities.map(printable).join(', '), mono: true }] : []),
    ...(labelEntries !== '' ? [{ label: 'Labels', value: labelEntries, mono: true }] : []),
  ]
}

export interface NodeDetailAsideProps {
  node: FleetNodePQ
  onRevoked?: () => void
}

export function NodeDetailAside({ node, onRevoked }: NodeDetailAsideProps) {
  const cache = useQueryClient()
  const navigate = useNavigate()
  const activeNode = useActiveNode()
  const access = useOperatorAccess()
  const auth = useAuthIdentity()
  const copyId = useCopy()
  const desired = usePending(['fleet', 'policies', node.id], (c) => c.fleet.policies(node.id))

  const [confirmRevoke, setConfirmRevoke] = useState(false)
  const [revoking, setRevoking] = useState(false)
  const [revokeError, setRevokeError] = useState('')

  const isScoped = activeNode === node.id
  const canAdmin = access.data === true && auth.canAdmin

  function toggleInspect() {
    setActiveNode(isScoped ? null : node.id)
    void cache.invalidateQueries({ queryKey: ['fleet'] })
    void cache.invalidateQueries({ queryKey: ['pending', 'fleet'] })
  }

  function openScoped(path: string) {
    if (!isScoped) {
      setActiveNode(node.id)
      void cache.invalidateQueries({ queryKey: ['fleet'] })
      void cache.invalidateQueries({ queryKey: ['pending', 'fleet'] })
    }
    void navigate(path)
  }

  async function doRevoke() {
    setRevoking(true)
    setRevokeError('')
    try {
      await fleetAdminApi.deleteNode(node.id)
      if (isScoped) setActiveNode(null)
      void cache.invalidateQueries({ queryKey: ['pending', 'fleet'] })
      void cache.invalidateQueries({ queryKey: ['fleet', 'page'] })
      setConfirmRevoke(false)
      onRevoked?.()
    } catch (failure) {
      setRevokeError(printable(messageOf(failure)))
    } finally {
      setRevoking(false)
    }
  }

  return (
    <Panel as="aside" ticks aria-label="Selected node" className="flex min-w-0 flex-[2_1_360px] flex-col gap-[16px] p-[20px]">
      <div className="flex flex-wrap items-center gap-[8px]">
        <Tag tone={STATUS_TONE[node.status]} size="head">
          {node.status}
        </Tag>
        {node.crypto_suite && <Tag tone="live">PQ-HYBRID</Tag>}
        {node.tunnel_live && (
          <Tag tone="live" filled>
            TUNNEL LIVE
          </Tag>
        )}
        <h2 className="m-0 text-subtitle">{printable(node.id)}</h2>
      </div>

      <DefinitionList labelWidth={112} rows={nodeRows(node)} />

      <div className="flex flex-wrap items-center gap-[8px]">
        <Button variant={isScoped ? 'outline' : 'primary'} onClick={toggleInspect}>
          {isScoped ? 'Exit live scope' : 'Inspect live'}
        </Button>
        <ButtonLink variant="outline" href={'/events?node=' + encodeURIComponent(node.id)}>
          View node events
        </ButtonLink>
        <Button variant="outline" size={28} onClick={() => copyId.copy(node.id)}>
          {copyId.said || 'Copy node ID'}
        </Button>
        {canAdmin && !confirmRevoke && (
          <Button variant="outline" size={28} onClick={() => setConfirmRevoke(true)}>
            Revoke node
          </Button>
        )}
      </div>

      <div className="flex flex-wrap gap-[6px] border-t border-border pt-[10px]">
        <Button variant="outline" size={28} onClick={() => openScoped('/kernel-live')}>
          Kernel live
        </Button>
        <Button variant="outline" size={28} onClick={() => openScoped('/memory')}>
          Memory
        </Button>
        <Button variant="outline" size={28} onClick={() => openScoped('/forensics')}>
          DFIR sweep
        </Button>
        <Button variant="outline" size={28} onClick={() => openScoped('/protection/egress/live')}>
          Firewall live
        </Button>
        <Button variant="outline" size={28} onClick={() => openScoped('/policies/hardening')}>
          Hardening
        </Button>
        {node.allow_remote_actions && (
          <ButtonLink variant="outline" size={28} href={'/actions/execute?node=' + encodeURIComponent(node.id)}>
            Remote action
          </ButtonLink>
        )}
      </div>

      {confirmRevoke && (
        <div className="flex flex-col gap-[8px] border border-danger bg-danger-soft p-[10px]">
          <span className="text-caption text-ink">
            Revoking closes the node&apos;s PQ tunnel immediately and rejects all future credentials while preserving
            historical ledger entries.
          </span>
          <div className="flex items-center gap-[8px]">
            <Button variant="primary" size={28} disabled={revoking} onClick={() => void doRevoke()}>
              {revoking ? 'Revoking…' : 'Confirm revoke'}
            </Button>
            <Button variant="outline" size={28} disabled={revoking} onClick={() => setConfirmRevoke(false)}>
              Cancel
            </Button>
          </div>
          {revokeError && (
            <span role="alert" className="text-caption text-danger">
              {revokeError}
            </span>
          )}
        </div>
      )}

      <div className="flex flex-col gap-[8px] border-t border-border pt-[12px]">
        <h3 className="m-0 text-label text-ink-muted uppercase">Desired policies</h3>
        {desired.status === 'loading' && <span className="text-caption text-ink-muted">Reading desired policies…</span>}
        {desired.status === 'error' && (
          <div className="flex flex-wrap items-center gap-[8px]">
            <span role="alert" className="text-caption text-danger">
              {printable(desired.message)}
            </span>
            <Button variant="outline" size={28} onClick={() => desired.retry()}>
              Retry
            </Button>
          </div>
        )}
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
