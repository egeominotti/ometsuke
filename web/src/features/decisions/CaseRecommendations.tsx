import { usePending } from '@/api/hooks/usePending'
import { Panel } from '@/components/Panel'
import { Tag } from '@/components/Tag'
import { printable } from '@/domain/ids'
import { dayMinute } from '@/domain/time'

function verdictTone(verdict: 'approved' | 'rejected' | 'review') {
  if (verdict === 'approved') return 'warning' as const
  if (verdict === 'rejected') return 'info' as const
  return 'live' as const
}

/** Non-binding MCP agent recommendations for a case (A-5). Hidden when none exist. */
export function CaseRecommendations({ caseId }: { caseId: string }) {
  const recs = usePending(['proposals', 'case-recommendations', caseId], (c) => c.proposals.caseRecommendations(caseId))
  if (recs.status !== 'ready' || recs.data.length === 0) return null
  return (
    <Panel as="section" aria-label="Agent recommendations" className="flex flex-col gap-[12px] p-[20px]">
      <div className="flex flex-wrap items-baseline justify-between gap-[8px]">
        <h2 className="m-0 text-subtitle">Agent recommendations</h2>
        <span className="text-caption text-ink-muted">Non-binding MCP advice · human seal still required</span>
      </div>
      <div className="flex flex-col gap-[10px]">
        {recs.data.map((rec) => (
          <div key={rec.id} className="flex flex-col gap-[4px] border-t border-border pt-[10px] first:border-t-0 first:pt-0">
            <div className="flex flex-wrap items-center gap-[8px]">
              <Tag tone={verdictTone(rec.verdict)}>{printable(rec.verdict)}</Tag>
              <span className="font-mono text-code-sm">{printable(rec.agent_name)}</span>
              <span className="text-caption text-ink-muted">{dayMinute(rec.created_at)}</span>
            </div>
            <p className="m-0 wrap-anywhere">{printable(rec.summary)}</p>
          </div>
        ))}
      </div>
    </Panel>
  )
}
