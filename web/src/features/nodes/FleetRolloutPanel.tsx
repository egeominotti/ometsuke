import { useQueryClient } from '@tanstack/react-query'
import { type FormEvent, useState } from 'react'
import { type RolloutResult, governanceApi } from '@/api/governance'
import { messageOf } from '@/api/hooks/loadable'
import { useAuthIdentity } from '@/api/hooks/useAuthIdentity'
import { useOperatorAccess } from '@/api/hooks/useOperatorAccess'
import { usePending } from '@/api/hooks/usePending'
import { Button } from '@/components/Button'
import { Field, Select, TextInput } from '@/components/Field'
import { Panel } from '@/components/Panel'
import { Tag } from '@/components/Tag'
import { printable } from '@/domain/ids'

const FALLBACK_PACKS = [
  { id: 'ai-agent-runtime-guard', title: 'AI-Agent & LLM Runtime Guard', policy_ids: Array(8).fill('') },
  { id: 'kernel-hardening-baseline', title: 'Kernel Hardening Baseline', policy_ids: Array(6).fill('') },
  { id: 'container-escape-defense', title: 'Container Escape Defense', policy_ids: Array(6).fill('') },
  { id: 'cloud-secrets-guard', title: 'Cloud & Credentials Guard', policy_ids: Array(6).fill('') },
  { id: 'c2-reverse-shell-watch', title: 'C2 & Reverse Shell Watch', policy_ids: Array(6).fill('') },
  { id: 'fileless-ransomware-watch', title: 'Fileless & Runtime Drift Watch', policy_ids: Array(6).fill('') },
  { id: 'host-persistence-fim', title: 'Host Persistence & FIM', policy_ids: Array(6).fill('') },
]

export function FleetRolloutPanel({ clusters }: { clusters: string[] }) {
  const cache = useQueryClient()
  const access = useOperatorAccess()
  const auth = useAuthIdentity()
  const packsView = usePending(['catalog', 'packs'], (c) => c.catalog.packs())
  const packs = packsView.status === 'ready' && packsView.data.length > 0 ? packsView.data : FALLBACK_PACKS
  const canAdmin = access.data === true && auth.canAdmin

  const [packId, setPackId] = useState<string>('ai-agent-runtime-guard')
  const [cluster, setCluster] = useState('')
  const [canary, setCanary] = useState('50')
  const [reason, setReason] = useState('')
  const [busy, setBusy] = useState(false)
  const [err, setErr] = useState('')
  const [result, setResult] = useState<RolloutResult | null>(null)

  async function onSubmit(e: FormEvent) {
    e.preventDefault()
    if (!canAdmin || busy) return
    setErr('')
    setResult(null)
    if (reason.trim() === '') {
      setErr('Enter a written audit reason before staging a fleet rollout.')
      return
    }
    setBusy(true)
    try {
      const res = await governanceApi.rolloutMonitorPack({
        pack_id: packId,
        cluster: cluster || undefined,
        canary_percent: Math.min(100, Math.max(1, Number(canary) || 100)),
        reason: reason.trim(),
      })
      setResult(res)
      setReason('')
      void cache.invalidateQueries({ queryKey: ['pending', 'fleet'] })
      void cache.invalidateQueries({ queryKey: ['fleet', 'page'] })
      void cache.invalidateQueries({ queryKey: ['pending', 'audit'] })
    } catch (ex) {
      setErr(printable(messageOf(ex)))
    } finally {
      setBusy(false)
    }
  }

  return (
    <Panel as="section" aria-label="Fleet monitor canary rollout" className="flex flex-col gap-[12px] p-[16px]">
      <div className="flex flex-wrap items-center justify-between gap-[8px]">
        <div className="flex flex-wrap items-center gap-[8px]">
          <h2 className="m-0 font-display text-subtitle font-medium text-ink">Fleet Canary Policy Rollout</h2>
          <Tag tone="success">Monitor-only (Zero auto-enforce)</Tag>
        </div>
        <span className="font-mono text-caption text-ink-muted">Stages verified watch policies over PQ hub sync</span>
      </div>

      {!canAdmin && (
        <p className="m-0 text-caption text-ink-muted">Staging fleet canary rollouts requires admin operator access.</p>
      )}
      <form onSubmit={(e) => void onSubmit(e)} className="grid grid-cols-1 gap-[10px] md:grid-cols-4">
        <Field htmlFor="rollout-pack" label="Starter pack">
          <Select id="rollout-pack" value={packId} disabled={!canAdmin || busy} onChange={(e) => setPackId(e.currentTarget.value)}>
            {packs.map((pack) => (
              <option key={pack.id} value={pack.id}>
                {`${printable(pack.title)} (${String(pack.policy_ids.length)} policies)`}
              </option>
            ))}
          </Select>
        </Field>
        <Field htmlFor="rollout-cluster" label="Cluster scope">
          <Select id="rollout-cluster" value={cluster} disabled={!canAdmin || busy} onChange={(e) => setCluster(e.currentTarget.value)}>
            <option value="">All clusters</option>
            {clusters.map((c) => (
              <option key={c} value={c}>
                {printable(c)}
              </option>
            ))}
          </Select>
        </Field>
        <Field htmlFor="rollout-canary" label="Canary percentage (1–100%)">
          <TextInput
            id="rollout-canary"
            mono
            type="number"
            min={1}
            max={100}
            value={canary}
            disabled={!canAdmin || busy}
            onChange={(e) => setCanary(e.currentTarget.value)}
          />
        </Field>
        <Field htmlFor="rollout-reason" label="Audit reason">
          <TextInput
            id="rollout-reason"
            value={reason}
            disabled={!canAdmin || busy}
            placeholder="Stage AI guard canary…"
            onChange={(e) => setReason(e.currentTarget.value)}
            required
          />
        </Field>
        <div className="md:col-span-4 flex flex-wrap items-center gap-[10px]">
          <Button type="submit" variant="primary" size={28} disabled={!canAdmin || busy}>
            Stage monitor canary rollout
          </Button>
          {err !== '' && (
            <span role="alert" className="text-caption text-danger">
              {printable(err)}
            </span>
          )}
          {result && (
            <span className="font-mono text-caption text-success">
              {(() => {
                const targeted = (result.nodes ?? []).filter((n) => n.canary_selected)
                const list = targeted.map((n) => printable(n.node_id)).join(', ')
                return `Staged ${String(result.assignments)} assignments across ${String(result.targeted_nodes)}/${String(result.eligible_nodes)} nodes (${String(result.canary_percent)}% canary, mode=${printable(result.mode)})${list ? `: ${list}` : ''}`
              })()}
            </span>
          )}
        </div>
      </form>
    </Panel>
  )
}
