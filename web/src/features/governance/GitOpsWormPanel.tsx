import { useQuery } from '@tanstack/react-query'
import { useEffect, useState } from 'react'
import { governanceApi } from '@/api/governance'
import { messageOf } from '@/api/hooks/loadable'
import { useAuthIdentity } from '@/api/hooks/useAuthIdentity'
import { useOperatorAccess } from '@/api/hooks/useOperatorAccess'
import { usePending } from '@/api/hooks/usePending'
import { Button, ButtonDownload } from '@/components/Button'
import { Field, Select, TextInput } from '@/components/Field'
import { Panel } from '@/components/Panel'
import { StatePanel } from '@/components/StatePanel'
import { Tag } from '@/components/Tag'
import { useCopy } from '@/components/useCopy'
import { printable } from '@/domain/ids'

const FALLBACK_PACKS = [
  { id: 'ai-agent-runtime-guard', title: 'ai-agent-runtime-guard', count: 8 },
  { id: 'kernel-hardening-baseline', title: 'kernel-hardening-baseline', count: 6 },
  { id: 'container-escape-defense', title: 'container-escape-defense', count: 6 },
  { id: 'cloud-secrets-guard', title: 'cloud-secrets-guard', count: 6 },
  { id: 'c2-reverse-shell-watch', title: 'c2-reverse-shell-watch', count: 6 },
  { id: 'fileless-ransomware-watch', title: 'fileless-ransomware-watch', count: 6 },
  { id: 'host-persistence-fim', title: 'host-persistence-fim', count: 6 },
]

export function GitOpsWormPanel() {
  const access = useOperatorAccess()
  const auth = useAuthIdentity()
  const canAdmin = access.data === true && auth.canAdmin
  const packsView = usePending(['catalog', 'packs'], (c) => c.catalog.packs())
  const packs =
    packsView.status === 'ready' && packsView.data.length > 0
      ? packsView.data.map((p) => ({ id: p.id, title: p.id, count: p.policy_ids.length }))
      : FALLBACK_PACKS

  const [pack, setPack] = useState('ai-agent-runtime-guard')
  const [clusterInput, setClusterInput] = useState('prod-k8s')
  const [namespaceInput, setNamespaceInput] = useState('tetragon')
  const [repoInput, setRepoInput] = useState('')
  const [debounced, setDebounced] = useState({ cluster: 'prod-k8s', namespace: 'tetragon', repo: '' })
  const [selectedPath, setSelectedPath] = useState('')
  const [pushResult, setPushResult] = useState<{ ok: boolean; text: string } | null>(null)
  const [pushBusy, setPushBusy] = useState(false)
  const copyFile = useCopy()

  useEffect(() => {
    const t = window.setTimeout(
      () =>
        setDebounced({
          cluster: clusterInput.trim() || 'prod-k8s',
          namespace: namespaceInput.trim() || 'tetragon',
          repo: repoInput.trim(),
        }),
      250,
    )
    return () => window.clearTimeout(t)
  }, [clusterInput, namespaceInput, repoInput])

  const q = useQuery({
    queryKey: ['governance', 'gitops', pack, debounced.cluster, debounced.namespace, debounced.repo],
    queryFn: ({ signal }) =>
      governanceApi.gitopsExport(pack, debounced.cluster, debounced.namespace, debounced.repo || undefined, signal),
    retry: false,
  })
  const wormQ = useQuery({
    queryKey: ['governance', 'worm-status'],
    queryFn: ({ signal }) => governanceApi.wormStatus(signal),
    retry: false,
  })

  async function onPushWorm() {
    if (!canAdmin || pushBusy) return
    setPushResult(null)
    setPushBusy(true)
    try {
      const res = await governanceApi.wormPush()
      setPushResult({
        ok: true,
        text: `Uploaded ${res.object_key} (${String(res.bytes)} B, ${res.lock_mode}, retain until ${res.retain_until})`,
      })
      await wormQ.refetch()
    } catch (ex) {
      setPushResult({ ok: false, text: messageOf(ex) })
    } finally {
      setPushBusy(false)
    }
  }

  const files = q.data?.files ?? []
  const activeFile = files.find((f) => f.path === selectedPath) ?? files[0]

  return (
    <div className="flex flex-col gap-[16px]">
      <Panel ticks className="flex flex-col gap-[10px] p-[16px]">
        <div className="flex flex-wrap items-center justify-between gap-[12px]">
          <div className="flex flex-col gap-[4px]">
            <div className="flex flex-wrap items-center gap-[8px]">
              <Tag tone="success">Ed25519-Signed WORM Audit Archive</Tag>
              {wormQ.isLoading ? (
                <Tag tone="info">Checking S3 Object Lock…</Tag>
              ) : wormQ.isError ? (
                <Tag tone="danger">S3 Object Lock status unavailable</Tag>
              ) : wormQ.data?.configured ? (
                <Tag tone="live">{`S3 Object Lock: ${printable(wormQ.data.bucket ?? '')} (${printable(wormQ.data.lock_mode ?? 'COMPLIANCE')})`}</Tag>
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
              <Button variant="outline" disabled={!canAdmin || pushBusy} onClick={() => void onPushWorm()}>
                {pushBusy ? 'Uploading…' : 'Push WORM to S3 now'}
              </Button>
            )}
            <ButtonDownload variant="primary" href="/api/v1/audit/worm-archive">
              Download signed WORM .tar.gz
            </ButtonDownload>
          </div>
        </div>
        {wormQ.data?.configured && !canAdmin && (
          <span className="text-caption text-ink-muted">Pushing WORM archives to S3 requires admin operator access.</span>
        )}
        {wormQ.isError && (
          <span role="alert" className="font-mono text-caption text-danger">
            {`Could not load S3 Object Lock status: ${printable(messageOf(wormQ.error))}`}
          </span>
        )}
        {wormQ.data?.last_object_key && (
          <span className="font-mono text-caption text-ink-muted">
            {`Last S3 Object Lock upload (#${String(wormQ.data.push_count ?? 0)}): ${printable(wormQ.data.last_object_key)} · ETag ${printable(wormQ.data.last_etag ?? '')}`}
          </span>
        )}
        {wormQ.data?.last_error && (
          <span role="alert" className="font-mono text-caption text-danger">
            {`Last S3 Object Lock error: ${printable(wormQ.data.last_error)}`}
          </span>
        )}
        {pushResult && (
          <span role={pushResult.ok ? 'status' : 'alert'} className={`font-mono text-caption ${pushResult.ok ? 'text-success' : 'text-danger'}`}>
            {printable(pushResult.text)}
          </span>
        )}
      </Panel>

      <Panel className="flex flex-col gap-[12px] p-[16px]">
        <div className="grid grid-cols-1 gap-[10px] md:grid-cols-5">
          <Field htmlFor="gitops-pack" label="Starter pack">
            <Select id="gitops-pack" value={pack} onChange={(e) => setPack(e.currentTarget.value)}>
              {packs.map((p) => (
                <option key={p.id} value={p.id}>
                  {`${p.title} (${String(p.count)})`}
                </option>
              ))}
            </Select>
          </Field>
          <Field htmlFor="gitops-cluster" label="Kubernetes cluster">
            <TextInput id="gitops-cluster" mono value={clusterInput} onChange={(e) => setClusterInput(e.currentTarget.value)} />
          </Field>
          <Field htmlFor="gitops-ns" label="Namespace">
            <TextInput id="gitops-ns" mono value={namespaceInput} onChange={(e) => setNamespaceInput(e.currentTarget.value)} />
          </Field>
          <Field htmlFor="gitops-repo" label="Git repo URL (optional)">
            <TextInput
              id="gitops-repo"
              mono
              value={repoInput}
              placeholder="https://git.internal/sec/tetragon.git"
              onChange={(e) => setRepoInput(e.currentTarget.value)}
            />
          </Field>
          <div className="flex items-end">
            <Button variant="outline" onClick={() => void q.refetch()}>
              Refresh manifests
            </Button>
          </div>
        </div>

        {q.isLoading && <StatePanel state="loading">Generating deterministic GitOps manifests</StatePanel>}
        {q.isError && (
          <p role="alert" className="m-0 text-caption text-danger">
            {printable(messageOf(q.error))}
          </p>
        )}
        {q.data && (
          <div className="flex flex-col gap-[10px]">
            <div className="flex flex-wrap items-center justify-between gap-[8px]">
              <span className="font-mono text-caption text-ink-muted">
                {`Generated ${String(files.length)} deterministic GitOps files (Kustomize + ArgoCD + Flux + ${String(q.data.policy_count)} monitor-first TracingPolicies)`}
              </span>
              {activeFile && (
                <Button variant="outline" size={28} onClick={() => copyFile.copy(activeFile.body)}>
                  {copyFile.said || 'Copy manifest'}
                </Button>
              )}
            </div>
            <div className="flex flex-wrap gap-[6px]">
              {files.map((f) => {
                const selected = activeFile?.path === f.path
                return (
                  <Button
                    key={f.path}
                    variant={selected ? 'primary' : 'outline'}
                    size={28}
                    aria-pressed={selected}
                    onClick={() => setSelectedPath(f.path)}
                  >
                    {printable(f.path)}
                  </Button>
                )
              })}
            </div>
            {activeFile && (
              <div className="border border-border bg-surface-sunken">
                <div className="flex flex-wrap items-center justify-between gap-[8px] border-b border-border bg-surface px-[10px] py-[5px] font-mono text-code-sm">
                  <span className="text-ink">{printable(activeFile.path)}</span>
                  <span className="text-ink-muted">{`sha256:${activeFile.sha256.slice(0, 18)}…`}</span>
                </div>
                <pre className="m-0 max-h-[460px] overflow-y-auto whitespace-pre-wrap break-words px-[10px] py-[8px] font-mono text-code-sm text-ink">
                  <code>{activeFile.body}</code>
                </pre>
              </div>
            )}
          </div>
        )}
      </Panel>
    </div>
  )
}
