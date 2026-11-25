import type { WaitingCase as Waiting } from '@/api/pending/desk'
import { ButtonLink } from '@/components/Button'
import { Panel } from '@/components/Panel'
import { Seal } from '@/components/Seal'
import { SeverityTag } from '@/components/Tag'
import { printable } from '@/domain/ids'
import { clockSeconds } from '@/domain/time'

const TRUNCATE = 'overflow-hidden text-ellipsis whitespace-nowrap'

/** The route's confidence as the row prints it: two decimals, and the doubt in words (Decisions:50, :99). */
function confidenceWords(item: Pick<Waiting, 'confidence' | 'uncertain'>): string {
  return `${item.confidence.toFixed(2)}${item.uncertain ? ', uncertain' : ''}`
}

/** One case waiting for a seal (Decisions:35-54): who, what, what the route proposes, the owed seal. */
export function WaitingCase({ item }: { item: Waiting }) {
  return (
    <Panel as="article" aria-label={printable(item.label)} className="flex flex-wrap items-center gap-x-[20px] gap-y-[16px] px-[20px] py-[16px]">
      <div className="flex w-[92px] flex-[0_0_auto] flex-col gap-[2px]">
        <span className="font-mono text-code">{printable(item.label)}</span>
        <span className="font-mono text-code-sm text-ink-muted">{clockSeconds(item.at)}</span>
      </div>
      <div className="flex min-w-0 flex-[1_1_380px] flex-col gap-[6px]">
        <div className="flex flex-wrap items-center gap-[10px]">
          <SeverityTag severity={item.severity} />
          <span className="text-subtitle">{printable(item.title)}</span>
        </div>
        <span className={`font-mono text-code text-ink-muted ${TRUNCATE}`}>{printable(item.command)}</span>
      </div>
      <div className="flex flex-[0_1_240px] flex-col gap-[2px]">
        <span className="text-label text-ink-muted uppercase">Proposed</span>
        <span className="font-semibold">{printable(item.action)}</span>
        <span className="text-caption text-ink-muted">
          route confidence <span className="font-mono text-ink">{confidenceWords(item)}</span>
        </span>
      </div>
      <Seal verdict="owed" size={48} className="flex-[0_0_auto]" />
      <ButtonLink variant="primary" href={item.to} className="flex-[0_0_auto]">
        Read the case
      </ButtonLink>
    </Panel>
  )
}
