import { Tag } from '@/components/Primitives'

export type SealPhase = 'open' | 'first_signed' | 'sealed'

export interface GateNote {
  id: number
  code: string
  tone: 'danger' | 'warning' | 'success'
  rule: string
  text: string
}

export function DashboardApprovalsPanel({
  hostName,
  sealPhase,
  notes,
  onAiAutoBlock,
  onSignOne,
  onSelfCosign,
  onCosignTwo,
}: {
  hostName: string
  sealPhase: SealPhase
  notes: GateNote[]
  onAiAutoBlock: () => void
  onSignOne: () => void
  onSelfCosign: () => void
  onCosignTwo: () => void
}) {
  return (
    <div className="grid grid-cols-1 gap-[16px] lg:grid-cols-12">
      <div className="flex flex-col justify-between border border-border bg-surface p-[16px] lg:col-span-5">
        <div className="space-y-[10px]">
          <div className="flex items-center justify-between gap-[8px] border-b border-border pb-[8px]">
            <span className="font-mono text-label uppercase text-warning">Pending Containment Action</span>
            <Tag tone={sealPhase === 'sealed' ? 'success' : 'critical'}>
              {sealPhase === 'sealed' ? 'Sealed' : 'Locked'}
            </Tag>
          </div>
          <div className="text-subtitle text-ink">Freeze suspicious AI assistant process in memory</div>
          <p className="m-0 text-body leading-[21px] text-ink-muted">
            Pauses the flagged workload on <span className="font-mono text-ink">{hostName}</span> so your team can
            inspect memory and files without losing evidence or disrupting healthy services.
          </p>
          <div className="border border-border bg-surface-sunken p-[10px] text-caption">
            <div className="font-mono text-[10px] uppercase text-success">Impact Preview: Safe</div>
            <div className="mt-[2px] text-ink-muted">
              Zero core system services or production web processes affected.
            </div>
          </div>
        </div>
        <div className="mt-[12px] border-t border-border pt-[8px] text-caption text-ink-muted">
          Works with single-operator confirmation for small teams or mandatory dual approval for regulated fleets.
        </div>
      </div>

      <div className="space-y-[12px] border border-border bg-surface p-[16px] lg:col-span-7">
        <div className="grid grid-cols-1 gap-[8px] sm:grid-cols-2">
          <button
            type="button"
            onClick={onAiAutoBlock}
            className="border border-danger bg-danger-soft px-[12px] py-[9px] text-left font-mono text-code-sm text-danger hover:bg-surface-raised rounded-sm"
          >
            1. AI tries automatic block
          </button>
          <button
            type="button"
            onClick={onSignOne}
            className="border border-warning bg-warning-soft px-[12px] py-[9px] text-left font-mono text-code-sm text-warning hover:bg-surface-raised rounded-sm"
          >
            2. Operator 1 signs request
          </button>
          <button
            type="button"
            onClick={onSelfCosign}
            className="border border-danger bg-surface-sunken px-[12px] py-[9px] text-left font-mono text-code-sm text-danger hover:bg-surface-raised rounded-sm"
          >
            3. Operator 1 tries self-cosign
          </button>
          <button
            type="button"
            onClick={onCosignTwo}
            className="border border-success bg-success-soft px-[12px] py-[9px] text-left font-mono text-code-sm text-success hover:bg-surface-raised rounded-sm"
          >
            4. Operator 2 cosigns and freezes
          </button>
        </div>

        <div className="space-y-[6px] border-t border-border pt-[10px]" aria-live="polite">
          <div className="font-mono text-label uppercase text-ink-muted">Approval Verdicts</div>
          {notes.map((n) => (
            <div key={n.id} className="border border-border bg-surface-sunken px-[12px] py-[8px] text-caption">
              <div className="flex flex-wrap items-center justify-between gap-[6px]">
                <Tag tone={n.tone}>{n.code}</Tag>
                <span className="font-mono text-[11px] text-live">{n.rule}</span>
              </div>
              <p className="mt-[4px] mb-0 leading-[19px] text-ink">{n.text}</p>
            </div>
          ))}
        </div>
      </div>
    </div>
  )
}
