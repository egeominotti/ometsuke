import type { FourEyesApproval } from '@/api/governance'
import { Button } from '@/components/Button'
import { Panel } from '@/components/Panel'
import { Tag } from '@/components/Tag'
import { useCopy } from '@/components/useCopy'
import { printable } from '@/domain/ids'
import { daySecond } from '@/domain/time'

function statusTone(s: string): 'success' | 'warning' | 'danger' | 'info' {
  if (s === 'sealed') return 'success'
  if (s === 'consumed') return 'info'
  if (s === 'pending_second_seal') return 'warning'
  if (s === 'rejected' || s === 'expired') return 'danger'
  return 'info'
}

export interface FourEyesApprovalCardProps {
  item: FourEyesApproval
  canOperate: boolean
  busy: boolean
  currentActor: string
  confirmRejectId: string | null
  onCosign: (id: string, challengeHex?: string) => void
  onReject: (id: string) => void
  onRequestReject: (id: string | null) => void
}

export function FourEyesApprovalCard({
  item,
  canOperate,
  busy,
  currentActor,
  confirmRejectId,
  onCosign,
  onReject,
  onRequestReject,
}: FourEyesApprovalCardProps) {
  const copyId = useCopy()
  const isSelfCosign = currentActor !== '' && item.requested_by.trim().toLowerCase() === currentActor.toLowerCase()

  return (
    <Panel className="flex flex-col gap-[8px] p-[14px]">
      <div className="flex flex-wrap items-center justify-between gap-[8px]">
        <div className="flex flex-wrap items-center gap-[8px]">
          <Tag tone={statusTone(item.status)}>{printable(item.status)}</Tag>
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
        <div className="flex flex-wrap items-center gap-[8px] pt-[4px]">
          <Button
            variant="primary"
            size={28}
            disabled={!canOperate || busy || isSelfCosign}
            onClick={() => onCosign(item.id, item.challenge_hex)}
          >
            Sign with P-256 &amp; cosign
          </Button>
          <Button variant="outline" size={28} disabled={!canOperate || busy || isSelfCosign} onClick={() => onCosign(item.id)}>
            Cosign as second operator
          </Button>
          {confirmRejectId === item.id ? (
            <>
              <Button variant="primary" size={28} disabled={!canOperate || busy} onClick={() => onReject(item.id)}>
                Confirm reject
              </Button>
              <Button variant="outline" size={28} disabled={busy} onClick={() => onRequestReject(null)}>
                Cancel
              </Button>
            </>
          ) : (
            <Button variant="outline" size={28} disabled={!canOperate || busy} onClick={() => onRequestReject(item.id)}>
              Reject
            </Button>
          )}
          {isSelfCosign && (
            <span className="text-caption text-warning">Self-cosign forbidden (a distinct second operator is required).</span>
          )}
        </div>
      )}
    </Panel>
  )
}
