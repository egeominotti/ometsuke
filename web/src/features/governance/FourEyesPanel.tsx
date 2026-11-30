import { useQuery, useQueryClient } from '@tanstack/react-query'
import { type FormEvent, useState } from 'react'
import { governanceApi } from '@/api/governance'
import { useActiveNode } from '@/api/nodeScope'
import { Button } from '@/components/Button'
import { Field, Select, TextInput } from '@/components/Field'
import { Notice } from '@/components/Notice'
import { Panel } from '@/components/Panel'
import { StatePanel } from '@/components/StatePanel'
import { Tag } from '@/components/Tag'
import { printable } from '@/domain/ids'
import { signChallengeP256 } from './webcrypto'

function statusTone(s: string): 'success' | 'warning' | 'danger' | 'info' {
  if (s === 'sealed') return 'success'
  if (s === 'consumed') return 'info'
  if (s === 'pending_second_seal') return 'warning'
  if (s === 'rejected' || s === 'expired') return 'danger'
  return 'info'
}

export function FourEyesPanel() {
  const qc = useQueryClient()
  const q = useQuery({
    queryKey: ['governance', 'four-eyes'],
    queryFn: () => governanceApi.listFourEyes(),
    refetchInterval: 10_000,
    retry: false,
  })

  const activeNode = useActiveNode()
  const [kind, setKind] = useState('policy-enforce')
  const [subject, setSubject] = useState('ometsuke-ai-agent-credential-read')
  const [nodeId, setNodeId] = useState(() => activeNode ?? '')
  const [actor, setActor] = useState('')
  const [reason, setReason] = useState('')
  const [cosigner, setCosigner] = useState('')
  const [cosignReason, setCosignReason] = useState('')
  const [err, setErr] = useState('')
  const [busy, setBusy] = useState(false)

  async function onCreate(e: FormEvent) {
    e.preventDefault()
    setErr('')
    setBusy(true)
    try {
      await governanceApi.createFourEyes({
        kind,
        subject: subject.trim(),
        node_id: nodeId.trim() || undefined,
        reason: reason.trim(),
        actor: actor.trim() || undefined,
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
    if (cosigner.trim() === '' || cosignReason.trim() === '') {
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
        actor: cosigner.trim(),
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
        actor: cosigner.trim() || 'reviewer',
        reason: cosignReason.trim() || 'Rejected during Four-Eyes review',
      })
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
        <form onSubmit={(e) => void onCreate(e)} className="grid grid-cols-1 gap-[12px] md:grid-cols-5">
          <Field htmlFor="fe-kind" label="Action kind">
            <Select id="fe-kind" value={kind} onChange={(e) => setKind(e.currentTarget.value)}>
              <option value="policy-enforce">policy-enforce</option>
              <option value="action-execute">action-execute</option>
              <option value="fleet-rollout">fleet-rollout</option>
            </Select>
          </Field>
          <Field htmlFor="fe-subject" label="Subject / Policy / PID">
            <TextInput id="fe-subject" mono value={subject} onChange={(e) => setSubject(e.currentTarget.value)} required />
          </Field>
          <Field htmlFor="fe-node" label="Target node (optional)">
            <TextInput id="fe-node" mono value={nodeId} placeholder="prod-eu-1" onChange={(e) => setNodeId(e.currentTarget.value)} />
          </Field>
          <Field htmlFor="fe-actor" label="First operator (optional)">
            <TextInput id="fe-actor" value={actor} placeholder="alice@acme.io" onChange={(e) => setActor(e.currentTarget.value)} />
          </Field>
          <Field htmlFor="fe-reason" label="Audit reason">
            <TextInput
              id="fe-reason"
              value={reason}
              placeholder="Verified monitor telemetry…"
              onChange={(e) => setReason(e.currentTarget.value)}
              required
            />
          </Field>
          <div className="md:col-span-5 flex flex-wrap items-center gap-[10px]">
            <Button type="submit" variant="primary" disabled={busy}>
              Request Four-Eyes seal
            </Button>
            {err !== '' && <span className="text-caption text-danger">{err}</span>}
          </div>
        </form>
      </Panel>

      <Panel className="flex flex-wrap items-end gap-[10px] p-[14px]">
        <Field htmlFor="fe-cosigner" label="Second operator (must differ from requester)">
          <TextInput id="fe-cosigner" value={cosigner} placeholder="bob@acme.io" onChange={(e) => setCosigner(e.currentTarget.value)} />
        </Field>
        <Field htmlFor="fe-cosign-reason" label="Cosign / reject reason">
          <TextInput
            id="fe-cosign-reason"
            value={cosignReason}
            placeholder="Independent review passed"
            onChange={(e) => setCosignReason(e.currentTarget.value)}
          />
        </Field>
      </Panel>

      {q.isLoading && <StatePanel state="loading">Loading Four-Eyes seal queue</StatePanel>}
      {q.isError && (
        <StatePanel state="error" onRetry={() => void q.refetch()}>
          {q.error.message}
        </StatePanel>
      )}
      {q.data && q.data.approvals.length === 0 && <StatePanel state="empty">No Four-Eyes seal approvals requested yet.</StatePanel>}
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
                <span className="font-mono text-caption text-ink-muted">{printable(item.id)}</span>
              </div>
              <div className="font-mono text-caption text-ink-muted">
                {`Requested by ${printable(item.requested_by)} — "${printable(item.reason)}" · Challenge ${item.challenge_hex.slice(0, 20)}…`}
              </div>
              {item.cosigned_by && (
                <div className="font-mono text-caption text-success">
                  {`Second seal by ${printable(item.cosigned_by)} — "${printable(item.cosign_reason ?? '')}"`}
                </div>
              )}
              {item.consumed_by && (
                <div className="font-mono text-caption text-live">{`Consumed (single-use) by ${printable(item.consumed_by)}`}</div>
              )}
              {item.status === 'pending_second_seal' && (
                <div className="flex flex-wrap gap-[8px] pt-[4px]">
                  <Button variant="primary" size={28} disabled={busy} onClick={() => void onCosign(item.id, item.challenge_hex)}>
                    Sign with P-256 &amp; cosign
                  </Button>
                  <Button variant="outline" size={28} disabled={busy} onClick={() => void onCosign(item.id)}>
                    Cosign as second operator
                  </Button>
                  <Button variant="outline" size={28} disabled={busy} onClick={() => void onReject(item.id)}>
                    Reject
                  </Button>
                </div>
              )}
            </Panel>
          ))}
        </div>
      )}
    </div>
  )
}
