import { useQuery, useQueryClient } from '@tanstack/react-query'
import { type FormEvent, useState } from 'react'
import { useSearchParams } from 'react-router'
import { isPermanentError } from '@/api/enterprise'
import { governanceApi } from '@/api/governance'
import { messageOf } from '@/api/hooks/loadable'
import { useAuthIdentity } from '@/api/hooks/useAuthIdentity'
import { useOperatorAccess } from '@/api/hooks/useOperatorAccess'
import { useActiveNode } from '@/api/nodeScope'
import { Button } from '@/components/Button'
import { Field, Select, TextInput } from '@/components/Field'
import { Notice } from '@/components/Notice'
import { Panel } from '@/components/Panel'
import { StatePanel } from '@/components/StatePanel'
import { printable } from '@/domain/ids'
import { FourEyesApprovalCard } from './FourEyesApprovalCard'
import { signChallengeP256 } from './webcrypto'

const KNOWN_KINDS = new Set(['policy-enforce', 'action-execute', 'egress-enforce', 'ssh-deploy'])

function subjectHint(kind: string): { label: string; placeholder: string } {
  if (kind === 'action-execute') return { label: 'Subject (kind:target)', placeholder: 'freeze-process:4242 or isolate-container:<id>' }
  if (kind === 'egress-enforce') return { label: 'Subject (workload ID)', placeholder: 'workload-id' }
  if (kind === 'ssh-deploy') return { label: 'Subject (ssh-deploy)', placeholder: 'ssh-deploy' }
  return { label: 'Subject (policy name)', placeholder: 'ometsuke-ai-agent-credential-read' }
}

function defaultSubjectFor(kind: string): string {
  if (kind === 'action-execute') return 'freeze-process:'
  if (kind === 'egress-enforce') return ''
  if (kind === 'ssh-deploy') return 'ssh-deploy'
  return 'ometsuke-ai-agent-credential-read'
}

export function FourEyesPanel() {
  const qc = useQueryClient()
  const [params] = useSearchParams()
  const access = useOperatorAccess()
  const auth = useAuthIdentity()
  const activeNode = useActiveNode()
  const canOperate = access.data === true && auth.canOperate
  const [statusFilter, setStatusFilter] = useState('')
  const q = useQuery({
    queryKey: ['governance', 'four-eyes', statusFilter],
    queryFn: ({ signal }) => governanceApi.listFourEyes(statusFilter || undefined, signal),
    refetchInterval: (query) => (isPermanentError(query.state.error) ? false : 10_000),
    retry: false,
  })

  const paramKind = params.get('kind')?.trim() ?? ''
  const paramSubject = params.get('subject')?.trim() ?? ''
  const paramNode = params.get('node')?.trim()

  const [kind, setKind] = useState(() => (KNOWN_KINDS.has(paramKind) ? paramKind : 'policy-enforce'))
  const [subject, setSubject] = useState(() =>
    paramSubject !== '' ? paramSubject : defaultSubjectFor(KNOWN_KINDS.has(paramKind) ? paramKind : 'policy-enforce'),
  )
  const [nodeOverride, setNodeOverride] = useState<string | undefined>(() => (paramNode && paramNode !== '' ? paramNode : undefined))
  const nodeId = nodeOverride ?? activeNode ?? ''
  const [ttlMinutes, setTtlMinutes] = useState('30')
  const [actor, setActor] = useState('')
  const [reason, setReason] = useState('')
  const [cosigner, setCosigner] = useState('')
  const [cosignReason, setCosignReason] = useState('')
  const [confirmRejectId, setConfirmRejectId] = useState<string | null>(null)
  const [err, setErr] = useState('')
  const [busy, setBusy] = useState(false)

  const oidcActor = auth.authenticated ? auth.identity.email || auth.identity.name || auth.identity.subject : ''
  const currentActor = (auth.authenticated ? oidcActor : cosigner).trim()
  const hint = subjectHint(kind)

  async function onCreate(e: FormEvent) {
    e.preventDefault()
    if (!canOperate || busy) return
    setErr('')
    setBusy(true)
    try {
      await governanceApi.createFourEyes({
        kind,
        subject: subject.trim(),
        node_id: nodeId.trim() || undefined,
        ttl_minutes: Number.parseInt(ttlMinutes, 10) || 30,
        reason: reason.trim(),
        actor: auth.authenticated ? undefined : actor.trim() || undefined,
      })
      setReason('')
      await qc.invalidateQueries({ queryKey: ['governance', 'four-eyes'] })
    } catch (ex) {
      setErr(printable(messageOf(ex)))
    } finally {
      setBusy(false)
    }
  }

  async function onCosign(id: string, challengeHex?: string) {
    if (!canOperate || busy) return
    setErr('')
    const effectiveCosigner = auth.authenticated ? oidcActor : cosigner.trim()
    if (effectiveCosigner === '' || cosignReason.trim() === '') {
      setErr('Enter a distinct second operator name and cosign reason before approving.')
      return
    }
    setBusy(true)
    try {
      let cryptoProof: { signature_alg: string; public_key_hex: string; signature_hex: string } | undefined
      if (challengeHex) {
        const signed = await signChallengeP256(challengeHex)
        cryptoProof = {
          signature_alg: signed.signature_alg,
          public_key_hex: signed.public_key_hex,
          signature_hex: signed.signature_hex,
        }
      }
      await governanceApi.cosignFourEyes(id, {
        actor: effectiveCosigner,
        reason: cosignReason.trim(),
        ...cryptoProof,
      })
      await qc.invalidateQueries({ queryKey: ['governance', 'four-eyes'] })
    } catch (ex) {
      setErr(printable(messageOf(ex)))
    } finally {
      setBusy(false)
    }
  }

  async function onReject(id: string) {
    if (!canOperate || busy) return
    setErr('')
    setBusy(true)
    try {
      await governanceApi.rejectFourEyes(id, {
        actor: (auth.authenticated ? oidcActor : cosigner.trim()) || 'reviewer',
        reason: cosignReason.trim() || 'Rejected during Four-Eyes review',
      })
      setConfirmRejectId(null)
      await qc.invalidateQueries({ queryKey: ['governance', 'four-eyes'] })
    } catch (ex) {
      setErr(printable(messageOf(ex)))
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="flex flex-col gap-[16px]">
      <Notice title="Two-Person (Four-Eyes) cryptographic approval invariant">
        A single operator can never self-cosign a Four-Eyes seal. Browser WebCrypto ECDSA P-256 or Ed25519 signatures are verified over each
        approval&apos;s SHA-256 challenge and atomically consumed once (single-use CAS).
        {q.data?.require_four_eyes ? ' Strict -require-four-eyes enforcement gate is ACTIVE on this hub.' : ''}
      </Notice>

      {!canOperate && (
        <p className="m-0 text-caption text-ink-muted">
          Creating, cosigning, or rejecting Four-Eyes approvals requires operator or admin access.
        </p>
      )}

      <Panel className="p-[16px]">
        <form onSubmit={(e) => void onCreate(e)} className="grid grid-cols-1 gap-[12px] md:grid-cols-6">
          <Field htmlFor="fe-kind" label="Action kind">
            <Select
              id="fe-kind"
              value={kind}
              disabled={!canOperate || busy}
              onChange={(e) => {
                const next = e.currentTarget.value
                setKind(next)
                setSubject(defaultSubjectFor(next))
              }}
            >
              <option value="policy-enforce">policy-enforce</option>
              <option value="action-execute">action-execute</option>
              <option value="egress-enforce">egress-enforce</option>
              <option value="ssh-deploy">ssh-deploy</option>
            </Select>
          </Field>
          <Field htmlFor="fe-subject" label={hint.label} className="md:col-span-2">
            <TextInput id="fe-subject" mono value={subject} disabled={!canOperate || busy} placeholder={hint.placeholder} onChange={(e) => setSubject(e.currentTarget.value)} required />
          </Field>
          <Field htmlFor="fe-node" label="Target node (optional)">
            <TextInput id="fe-node" mono value={nodeId} disabled={!canOperate || busy} placeholder="prod-eu-1" onChange={(e) => setNodeOverride(e.currentTarget.value)} />
          </Field>
          <Field htmlFor="fe-ttl" label="TTL (minutes)">
            <Select id="fe-ttl" value={ttlMinutes} disabled={!canOperate || busy} onChange={(e) => setTtlMinutes(e.currentTarget.value)}>
              <option value="15">15 min</option>
              <option value="30">30 min</option>
              <option value="60">60 min</option>
              <option value="240">4 hours</option>
            </Select>
          </Field>
          <Field htmlFor="fe-actor" label={auth.authenticated ? 'Authenticated requester' : 'First operator (optional)'}>
            <TextInput id="fe-actor" value={auth.authenticated ? oidcActor : actor} disabled={auth.authenticated || !canOperate || busy} placeholder="alice@acme.io" onChange={(e) => setActor(e.currentTarget.value)} />
          </Field>
          <Field htmlFor="fe-reason" label="Audit reason" className="md:col-span-4">
            <TextInput id="fe-reason" value={reason} disabled={!canOperate || busy} placeholder="Verified monitor telemetry…" onChange={(e) => setReason(e.currentTarget.value)} required />
          </Field>
          <div className="flex items-end md:col-span-2">
            <Button type="submit" variant="primary" disabled={!canOperate || busy}>
              Request Four-Eyes seal
            </Button>
          </div>
          {err !== '' && (
            <span role="alert" className="text-caption text-danger md:col-span-6">
              {printable(err)}
            </span>
          )}
        </form>
      </Panel>

      <Panel className="flex flex-wrap items-end justify-between gap-[10px] p-[14px]">
        <div className="flex flex-wrap items-end gap-[10px]">
          <Field htmlFor="fe-cosigner" label={auth.authenticated ? 'Cosigning identity (OIDC)' : 'Second operator (must differ from requester)'}>
            <TextInput
              id="fe-cosigner"
              value={auth.authenticated ? oidcActor : cosigner}
              disabled={auth.authenticated || !canOperate || busy}
              placeholder="bob@acme.io"
              onChange={(e) => setCosigner(e.currentTarget.value)}
            />
          </Field>
          <Field htmlFor="fe-cosign-reason" label="Cosign / reject reason">
            <TextInput
              id="fe-cosign-reason"
              value={cosignReason}
              disabled={!canOperate || busy}
              placeholder="Independent review passed"
              onChange={(e) => setCosignReason(e.currentTarget.value)}
            />
          </Field>
        </div>
        <Select aria-label="Filter Four-Eyes approvals by status" value={statusFilter} onChange={(e) => setStatusFilter(e.currentTarget.value)} className="h-[28px] w-auto">
          <option value="">All statuses</option>
          <option value="pending_second_seal">Pending second seal</option>
          <option value="sealed">Sealed (ready)</option>
          <option value="consumed">Consumed</option>
          <option value="rejected">Rejected</option>
          <option value="expired">Expired</option>
        </Select>
      </Panel>

      {q.isLoading && <StatePanel state="loading">Loading Four-Eyes seal queue</StatePanel>}
      {q.isError && (
        <StatePanel state="error" onRetry={() => void q.refetch()}>
          {printable(messageOf(q.error))}
        </StatePanel>
      )}
      {q.data && q.data.approvals.length === 0 && <StatePanel state="empty">No Four-Eyes seal approvals match the selected filter.</StatePanel>}
      {q.data && q.data.approvals.length > 0 && (
        <div className="flex flex-col gap-[10px]">
          {q.data.approvals.map((item) => (
            <FourEyesApprovalCard
              key={item.id}
              item={item}
              canOperate={canOperate}
              busy={busy}
              currentActor={currentActor}
              confirmRejectId={confirmRejectId}
              onCosign={(id, hex) => void onCosign(id, hex)}
              onReject={(id) => void onReject(id)}
              onRequestReject={setConfirmRejectId}
            />
          ))}
        </div>
      )}
    </div>
  )
}
