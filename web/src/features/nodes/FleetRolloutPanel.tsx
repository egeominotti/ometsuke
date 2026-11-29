import { type FormEvent, useState } from 'react'
import { type RolloutResult, governanceApi } from '@/api/governance'
import { Button } from '@/components/Button'
import { Field, Select, TextInput } from '@/components/Field'
import { Panel } from '@/components/Panel'
import { Tag } from '@/components/Tag'
import { printable } from '@/domain/ids'

const PACKS = [
  ['ai-agent-runtime-guard', 'AI-Agent & LLM Runtime Guard (8 policies)'],
  ['kernel-hardening-baseline', 'Kernel Hardening Baseline (6 policies)'],
  ['container-escape-defense', 'Container Escape Defense (6 policies)'],
  ['cloud-secrets-guard', 'Cloud & Credentials Guard (6 policies)'],
  ['c2-reverse-shell-watch', 'C2 & Reverse Shell Watch (6 policies)'],
  ['fileless-ransomware-watch', 'Fileless & Runtime Drift Watch (6 policies)'],
  ['host-persistence-fim', 'Host Persistence & FIM (6 policies)'],
] as const

export function FleetRolloutPanel({ clusters }: { clusters: string[] }) {
  const [packId, setPackId] = useState<string>('ai-agent-runtime-guard')
  const [cluster, setCluster] = useState('')
  const [canary, setCanary] = useState('50')
  const [reason, setReason] = useState('')
  const [busy, setBusy] = useState(false)
  const [err, setErr] = useState('')
  const [result, setResult] = useState<RolloutResult | null>(null)

  async function onSubmit(e: FormEvent) {
    e.preventDefault()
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
    } catch (ex) {
      setErr(ex instanceof Error ? ex.message : String(ex))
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

      <form onSubmit={(e) => void onSubmit(e)} className="grid grid-cols-1 gap-[10px] md:grid-cols-4">
        <Field htmlFor="rollout-pack" label="Starter pack">
          <Select id="rollout-pack" value={packId} onChange={(e) => setPackId(e.currentTarget.value)}>
            {PACKS.map(([id, label]) => (
              <option key={id} value={id}>
                {label}
              </option>
            ))}
          </Select>
        </Field>
        <Field htmlFor="rollout-cluster" label="Cluster scope">
          <Select id="rollout-cluster" value={cluster} onChange={(e) => setCluster(e.currentTarget.value)}>
            <option value="">All clusters</option>
            {clusters.map((c) => (
              <option key={c} value={c}>
                {printable(c)}
              </option>
            ))}
          </Select>
        </Field>
        <Field htmlFor="rollout-canary" label="Canary percentage (1–100%)">
          <TextInput id="rollout-canary" mono type="number" min={1} max={100} value={canary} onChange={(e) => setCanary(e.currentTarget.value)} />
        </Field>
        <Field htmlFor="rollout-reason" label="Audit reason">
          <TextInput id="rollout-reason" value={reason} placeholder="Stage AI guard canary…" onChange={(e) => setReason(e.currentTarget.value)} required />
        </Field>
        <div className="md:col-span-4 flex flex-wrap items-center gap-[10px]">
          <Button type="submit" variant="primary" size={28} disabled={busy}>
            Stage monitor canary rollout
          </Button>
          {err !== '' && <span className="text-caption text-danger">{err}</span>}
          {result && (
            <span className="font-mono text-caption text-success">
              {`Staged ${String(result.assignments)} assignments across ${String(result.targeted_nodes)}/${String(result.eligible_nodes)} nodes (${String(result.canary_percent)}% canary, mode=${result.mode})`}
            </span>
          )}
        </div>
      </form>
    </Panel>
  )
}
