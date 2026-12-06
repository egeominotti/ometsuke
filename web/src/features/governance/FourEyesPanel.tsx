import { useQuery, useQueryClient } from '@tanstack/react-query'
import { type FormEvent, useState } from 'react'
import { governanceApi } from '@/api/governance'
import { useAuthIdentity } from '@/api/hooks/useAuthIdentity'
import { useActiveNode } from '@/api/nodeScope'
import { Button } from '@/components/Button'
import { Field, Select, TextInput } from '@/components/Field'
import { Notice } from '@/components/Notice'
import { Panel } from '@/components/Panel'
import { StatePanel } from '@/components/StatePanel'
import { Tag } from '@/components/Tag'
import { useCopy } from '@/components/useCopy'
import { printable } from '@/domain/ids'
import { daySecond } from '@/domain/time'
import { signChallengeP256 } from './webcrypto'

function statusTone(s: string): 'success' | 'warning' | 'danger' | 'info' {
  if (s === 'sealed') return 'success'
  if (s === 'consumed') return 'info'
  if (s === 'pending_second_seal') return 'warning'
  if (s === 'rejected' || s === 'expired') return 'danger'
  return 'info'
}

function subjectHint(kind: string): { label: string; placeholder: string } {
  if (kind === 'action-execute') return { label: 'Subject (kind:target)', placeholder: 'freeze-process:4242 or isolate-container:<id>' }
  if (kind === 'egress-enforce') return { label: 'Subject (workload ID)', placeholder: 'workload-id' }
  return { label: 'Subject (policy name)', placeholder: 'ometsuke-ai-agent-credential-read' }
}

export function FourEyesPanel() {
  const qc = useQueryClient()
  const auth = useAuthIdentity()
  const activeNode = useActiveNode()
  const [statusFilter, setStatusFilter] = useState('')
  const q = useQuery({
    queryKey: ['governance', 'four-eyes', statusFilter],
    queryFn: () => governanceApi.listFourEyes(statusFilter || undefined),
    refetchInterval: 10_000,
    retry: false,
  })

  const [kind, setKind] = useState('policy-enforce')
  const [subject, setSubject] = useState('ometsuke-ai-agent-credential-read')
  const [nodeOverride, setNodeOverride] = useState<string | undefined>(undefined)
  const nodeId = nodeOverride ?? activeNode ?? ''
  const [ttlMinutes, setTtlMinutes] = useState('30')
  const [actor, setActor] = useState('')
  const [reason, setReason] = useState('')
  const [cosigner, setCosigner] = useState('')
  const [cosignReason, setCosignReason] = useState('')
  const [confirmRejectId, setConfirmRejectId] = useState<string | null>(null)
  const [err, setErr] = useState('')
  const [busy, setBusy] = useState(false)
  const copyId = useCopy()

  const oidcActor = auth.authenticated ? auth.identity.email || auth.identity.name || auth.identity.subject : ''
  const hint = subjectHint(kind)

  async function onCreate(e: FormEvent) {
    e.preventDefault()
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
      setErr(ex instanceof Error ? ex.message : String(ex))
    } finally {
      setBusy(false)
    }
  }

  async function onCosign(id: string, challengeHex?: string) {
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
      setErr(ex instanceof Error ? ex.message : String(ex))
    } finally {
      setBusy(false)
    }
  }

  async function onReject(id: string) {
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
      setErr(ex instanceof Error ? ex.message : String(ex))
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

      <Panel className="p-[16px]">
        <form onSubmit={(e) => void onCreate(e)} className="grid grid-cols-1 gap-[12px] md:grid-cols-6">
          <Field htmlFor="fe-kind" label="Action kind">
            <Select
              id="fe-kind"
              value={kind}
              onChange={(e) => {
                const next = e.currentTarget.value
                setKind(next)
                setSubject(next === 'action-execute' ? 'freeze-process:' : next === 'egress-enforce' ? '' : 'ometsuke-ai-agent-credential-read')
              }}
            >
              <option value="policy-enforce">policy-enforce</option>
              <option value="action-execute">action-execute</option>
              <option value="egress-enforce">egress-enforce</option>
            </Select>
          </Field>
          <Field htmlFor="fe-subject" label={hint.label} className="md:col-span-2">
            <TextInput id="fe-subject" mono value={subject} placeholder={hint.placeholder} onChange={(e) => setSubject(e.currentTarget.value)} required />
          </Field>
          <Field htmlFor="fe-node" label="Target node (optional)">
            <TextInput id="fe-node" mono value={nodeId} placeholder="prod-eu-1" onChange={(e) => setNodeOverride(e.currentTarget.value)} />
          </Field>
          <Field htmlFor="fe-ttl" label="TTL (minutes)">
            <Select id="fe-ttl" value={ttlMinutes} onChange={(e) => setTtlMinutes(e.currentTarget.value)}>
              <option value="15">15 min</option>
              <option value="30">30 min</option>
              <option value="60">60 min</option>
              <option value="240">4 hours</option>
            </Select>
          </Field>
          <Field htmlFor="fe-actor" label={auth.authenticated ? 'Authenticated requester' : 'First operator (optional)'}>
            <TextInput
              id="fe-actor"
              value={auth.authenticated ? oidcActor : actor}
              disabled={auth.authenticated}
              placeholder="alice@acme.io"
              onChange={(e) => setActor(e.currentTarget.value)}
            />
          </Field>
          <Field htmlFor="fe-reason" label="Audit reason" className="md:col-span-4">
            <TextInput
              id="fe-reason"
              value={reason}
              placeholder="Verified monitor telemetry…"
              onChange={(e) => setReason(e.currentTarget.value)}
              required
            />
          </Field>
          <div className="flex items-end md:col-span-2">
            <Button type="submit" variant="primary" disabled={busy}>
              Request Four-Eyes seal
            </Button>
          </div>
          {err !== '' && (
            <span role="alert" className="text-caption text-danger md:col-span-6">
              {err}
            </span>
          )}
        </form>
      </Panel>

      <Panel className="flex flex-wrap items-end justify-between gap-[10px] p-[14px]">
        <div className="flex flex-wrap items-end gap-[10px]">
          <Field htmlFor="fe-cosigner" label={auth.authenticated ? 'Cosigning identity (OIDC)' : 'Second operator (must differ from requester)'}>
            <TextInput id="fe-cosigner" value={auth.authenticated ? oidcActor : cosigner} disabled={auth.authenticated} placeholder="bob@acme.io" onChange={(e) => setCosigner(e.currentTarget.value)} />
          </Field>
          <Field htmlFor="fe-cosign-reason" label="Cosign / reject reason">
            <TextInput id="fe-cosign-reason" value={cosignReason} placeholder="Independent review passed" onChange={(e) => setCosignReason(e.currentTarget.value)} />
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
          {q.error.message}
        </StatePanel>
      )}
      {q.data && q.data.approvals.length === 0 && <StatePanel state="empty">No Four-Eyes seal approvals match the selected filter.</StatePanel>}
      {q.data && q.data.approvals.length > 0 && (
        <div className="flex flex-col gap-[10px]">
          {q.data.approvals.map((item) => (
            <Panel key={item.id} className="flex flex-col gap-[8px] p-[14px]">
              <div className="flex flex-wrap items-center justify-between gap-[8px]">
                <div className="flex flex-wrap items-center gap-[8px]">
                  <Tag tone={statusTone(item.status)}>{item.status}</Tag>
                  <span className="font-mono text-body-strong text-ink">{printable(item.subject)}</span>
                  <Tag tone="info">{printable(item.kind)}</Tag>
                  {item.node_id && <Tag tone="live">{`node:${printable(item.node_id)}`}</Tag>}
                  {item.verified_crypto && (
                    <Tag tone="success" filled>
                      CRYPTO VERIFIED
                    </Tag>
                  )}
                </div>
                <div className="flex items-center gap-[8px]">
                  <span className="font-mono text-caption text-ink-muted">{printable(item.id)}</span>
                  <Button variant="outline" size={28} onClick={() => copyId.copy(item.id)}>
                    {copyId.said || 'Copy ID'}
                  </Button>
                </div>
              </div>
              <div className="font-mono text-caption text-ink-muted">
                {`Requested by ${printable(item.requested_by)} at ${daySecond(item.requested_at)} (expires ${daySecond(item.expires_at)}) — "${printable(item.reason)}" · Challenge ${item.challenge_hex.slice(0, 20)}…`}
              </div>
              {item.cosigned_by && (
                <div className="font-mono text-caption text-success">
                  {`Second seal by ${printable(item.cosigned_by)}${item.cosigned_at ? ` at ${daySecond(item.cosigned_at)}` : ''} — "${printable(item.cosign_reason ?? '')}"`}
                </div>
              )}
              {item.consumed_by && (
                <div className="font-mono text-caption text-live">
                  {`Consumed (single-use) by ${printable(item.consumed_by)}${item.consumed_at ? ` at ${daySecond(item.consumed_at)}` : ''}`}
                </div>
              )}
              {item.status === 'pending_second_seal' && (
                <div className="flex flex-wrap gap-[8px] pt-[4px]">
                  <Button variant="primary" size={28} disabled={busy} onClick={() => void onCosign(item.id, item.challenge_hex)}>
                    Sign with P-256 &amp; cosign
                  </Button>
                  <Button variant="outline" size={28} disabled={busy} onClick={() => void onCosign(item.id)}>
                    Cosign as second operator
                  </Button>
                  {confirmRejectId === item.id ? (
                    <>
                      <Button variant="primary" size={28} disabled={busy} onClick={() => void onReject(item.id)}>Confirm reject</Button>
                      <Button variant="outline" size={28} disabled={busy} onClick={() => setConfirmRejectId(null)}>Cancel</Button>
                    </>
                  ) : (
                    <Button variant="outline" size={28} disabled={busy} onClick={() => setConfirmRejectId(item.id)}>Reject</Button>
                  )}
                </div>
              )}
            </Panel>
          ))}
        </div>
      )}
    </div>
  )
}
