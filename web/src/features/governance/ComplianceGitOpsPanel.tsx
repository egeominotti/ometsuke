import { useQuery } from '@tanstack/react-query'
import { useState } from 'react'
import { governanceApi } from '@/api/governance'
import { Button } from '@/components/Button'
import { Field, Select, TextInput } from '@/components/Field'
import { Panel } from '@/components/Panel'
import { StatePanel } from '@/components/StatePanel'
import { Tag } from '@/components/Tag'
import { printable } from '@/domain/ids'

export function CompliancePanel() {
  const [framework, setFramework] = useState('all')
  const q = useQuery({
    queryKey: ['governance', 'compliance', framework],
    queryFn: () => governanceApi.compliancePosture(framework),
    retry: false,
  })

  if (q.isLoading) return <StatePanel state="loading">Evaluating NIS2, DORA, EU AI Act, SOC 2 and ISO 27001 controls</StatePanel>
  if (q.isError)
    return (
      <StatePanel state="error" onRetry={() => void q.refetch()}>
        {q.error.message}
      </StatePanel>
    )
  const data = q.data
  if (!data) return null

  return (
    <div className="flex flex-col gap-[16px]">
      <Panel ticks className="flex flex-wrap items-center justify-between gap-[12px] p-[16px]">
        <div className="flex flex-col gap-[4px]">
          <div className="flex flex-wrap items-center gap-[8px]">
            <Tag tone={data.overall_score >= 85 ? 'success' : 'warning'}>{`Readiness ${String(data.overall_score)} / 100`}</Tag>
            <span className="font-mono text-caption text-ink-muted">{printable(data.hostname)}</span>
          </div>
          <p className="m-0 text-caption text-ink-muted">
            Live control evidence mapped from Tetragon policies, SHA-256 audit chain, CIS/KSPP hardening, PQ fleet and Four-Eyes seals.
          </p>
        </div>
        <div className="flex flex-wrap items-center gap-[8px]">
          <Select
            aria-label="Filter regulatory framework"
            value={framework}
            onChange={(e) => setFramework(e.currentTarget.value)}
            className="h-[28px] w-auto"
          >
            <option value="all">All 5 frameworks</option>
            <option value="nis2">EU NIS2</option>
            <option value="dora">EU DORA</option>
            <option value="eu-ai-act">EU AI Act</option>
            <option value="soc2">SOC 2 Type II</option>
            <option value="iso27001">ISO/IEC 27001</option>
          </Select>
          <a
            href={`/api/v1/compliance/export?framework=${encodeURIComponent(framework)}&format=markdown`}
            className="inline-flex h-[28px] items-center border border-border-strong bg-surface px-[10px] font-mono text-code-sm text-ink hover:bg-surface-raised"
          >
            Export signed Markdown
          </a>
          <a
            href={`/api/v1/compliance/export?framework=${encodeURIComponent(framework)}&format=json`}
            className="inline-flex h-[28px] items-center border border-live bg-surface-raised px-[10px] font-mono text-code-sm text-ink"
          >
            Export signed JSON
          </a>
        </div>
      </Panel>

      <div className="grid grid-cols-1 gap-[10px] md:grid-cols-3 xl:grid-cols-5">
        {data.frameworks.map((fw) => (
          <Panel key={fw.id} className="flex flex-col gap-[4px] p-[12px]">
            <span className="text-label uppercase text-ink-muted">{printable(fw.name)}</span>
            <span className="font-mono text-[22px] font-semibold text-ink">{`${String(fw.score)}%`}</span>
            <span className="font-mono text-caption text-ink-muted">
              {`${String(fw.passed)} pass · ${String(fw.warned)} warn · ${String(fw.failed)} fail`}
            </span>
          </Panel>
        ))}
      </div>

      <div className="flex flex-col gap-[8px]">
        {data.controls.map((c) => (
          <Panel key={c.id} className="flex flex-col gap-[4px] p-[12px]">
            <div className="flex flex-wrap items-center justify-between gap-[8px]">
              <div className="flex flex-wrap items-center gap-[8px]">
                <Tag tone={c.status === 'pass' ? 'success' : c.status === 'warn' ? 'warning' : 'danger'}>{c.status}</Tag>
                <span className="font-mono text-code-sm text-live">{`${c.framework.toUpperCase()} ${c.article}`}</span>
                <span className="text-body-strong text-ink">{printable(c.title)}</span>
              </div>
            </div>
            <p className="m-0 text-caption text-ink-muted">{printable(c.evidence)}</p>
            {c.remediation && <p className="m-0 text-caption text-warning">Remediation: {printable(c.remediation)}</p>}
          </Panel>
        ))}
      </div>
    </div>
  )
}

export function GitOpsWormPanel() {
  const [pack, setPack] = useState('ai-agent-runtime-guard')
  const [cluster, setCluster] = useState('prod-k8s')
  const [namespace, setNamespace] = useState('tetragon')
  const [pushMsg, setPushMsg] = useState('')
  const [pushBusy, setPushBusy] = useState(false)

  const q = useQuery({
    queryKey: ['governance', 'gitops', pack, cluster, namespace],
    queryFn: () => governanceApi.gitopsExport(pack, cluster, namespace),
    retry: false,
  })
  const wormQ = useQuery({
    queryKey: ['governance', 'worm-status'],
    queryFn: () => governanceApi.wormStatus(),
    retry: false,
  })

  async function onPushWorm() {
    setPushMsg('')
    setPushBusy(true)
    try {
      const res = await governanceApi.wormPush()
      setPushMsg(`Uploaded ${res.object_key} (${String(res.bytes)} B, ${res.lock_mode}, retain until ${res.retain_until})`)
      await wormQ.refetch()
    } catch (ex) {
      setPushMsg(ex instanceof Error ? ex.message : String(ex))
    } finally {
      setPushBusy(false)
    }
  }

  return (
    <div className="flex flex-col gap-[16px]">
      <Panel ticks className="flex flex-col gap-[10px] p-[16px]">
        <div className="flex flex-wrap items-center justify-between gap-[12px]">
          <div className="flex flex-col gap-[4px]">
            <div className="flex flex-wrap items-center gap-[8px]">
              <Tag tone="success">Ed25519-Signed WORM Audit Archive</Tag>
              {wormQ.data?.configured ? (
                <Tag tone="live">{`S3 Object Lock: ${printable(wormQ.data.bucket ?? '')} (${wormQ.data.lock_mode ?? 'COMPLIANCE'})`}</Tag>
              ) : (
                <Tag tone="info">S3 Object Lock push not configured</Tag>
              )}
            </div>
            <p className="m-0 text-caption text-ink-muted">
              Export or push an immutable .tar.gz archive containing audit-records.jsonl, chain-proof.json, S3 Object Lock COMPLIANCE
              manifest and Ed25519 signature.
            </p>
          </div>
          <div className="flex flex-wrap items-center gap-[8px]">
            {wormQ.data?.configured && (
              <Button variant="outline" disabled={pushBusy} onClick={() => void onPushWorm()}>
                {pushBusy ? 'Uploading…' : 'Push WORM to S3 now'}
              </Button>
            )}
            <a
              href="/api/v1/audit/worm-archive"
              className="inline-flex h-[32px] items-center bg-accent px-[14px] font-mono text-code-sm font-semibold text-on-accent"
            >
              Download signed WORM .tar.gz
            </a>
          </div>
        </div>
        {wormQ.data?.last_object_key && (
          <span className="font-mono text-caption text-ink-muted">
            {`Last S3 Object Lock upload (#${String(wormQ.data.push_count ?? 0)}): ${printable(wormQ.data.last_object_key)} · ETag ${printable(wormQ.data.last_etag ?? '')}`}
          </span>
        )}
        {pushMsg !== '' && <span className="font-mono text-caption text-live">{printable(pushMsg)}</span>}
      </Panel>

      <Panel className="flex flex-col gap-[12px] p-[16px]">
        <div className="grid grid-cols-1 gap-[10px] md:grid-cols-4">
          <Field htmlFor="gitops-pack" label="Starter pack">
            <Select id="gitops-pack" value={pack} onChange={(e) => setPack(e.currentTarget.value)}>
              <option value="ai-agent-runtime-guard">ai-agent-runtime-guard (8)</option>
              <option value="kernel-hardening-baseline">kernel-hardening-baseline (6)</option>
              <option value="container-escape-defense">container-escape-defense (6)</option>
              <option value="cloud-secrets-guard">cloud-secrets-guard (6)</option>
              <option value="c2-reverse-shell-watch">c2-reverse-shell-watch (6)</option>
              <option value="fileless-ransomware-watch">fileless-ransomware-watch (6)</option>
              <option value="host-persistence-fim">host-persistence-fim (6)</option>
            </Select>
          </Field>
          <Field htmlFor="gitops-cluster" label="Kubernetes cluster">
            <TextInput id="gitops-cluster" mono value={cluster} onChange={(e) => setCluster(e.currentTarget.value)} />
          </Field>
          <Field htmlFor="gitops-ns" label="Namespace">
            <TextInput id="gitops-ns" mono value={namespace} onChange={(e) => setNamespace(e.currentTarget.value)} />
          </Field>
          <div className="flex items-end">
            <Button variant="outline" onClick={() => void q.refetch()}>
              Refresh manifests
            </Button>
          </div>
        </div>

        {q.isError && <p className="m-0 text-caption text-danger">{q.error.message}</p>}
        {q.data && (
          <div className="flex flex-col gap-[10px]">
            <span className="font-mono text-caption text-ink-muted">
              {`Generated ${String(q.data.files.length)} deterministic GitOps files (Kustomize + ArgoCD + Flux + ${String(q.data.policy_count)} monitor-first TracingPolicies)`}
            </span>
            {q.data.files.slice(0, 4).map((f) => (
              <div key={f.path} className="border border-border bg-surface-sunken">
                <div className="flex items-center justify-between border-b border-border bg-surface px-[10px] py-[5px] font-mono text-code-sm">
                  <span className="text-ink">{printable(f.path)}</span>
                  <span className="text-ink-muted">{`sha256:${f.sha256.slice(0, 14)}…`}</span>
                </div>
                <pre className="m-0 whitespace-pre-wrap break-words px-[10px] py-[8px] font-mono text-code-sm text-ink">
                  <code>{f.body}</code>
                </pre>
              </div>
            ))}
          </div>
        )}
      </Panel>
    </div>
  )
}
