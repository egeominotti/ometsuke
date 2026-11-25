import type { SealedCase } from '@/api/pending/desk'
import { Panel } from '@/components/Panel'
import { Seal } from '@/components/Seal'
import { StatePanel } from '@/components/StatePanel'
import { printable } from '@/domain/ids'
import { dayMinute } from '@/domain/time'

const NOTHING = 'No case was sealed in the last 7 days.'

// Every class is written whole so Tailwind finds it (Decisions:66).
const GRID = 'grid grid-cols-[36px_60px_120px_minmax(0,1fr)_220px_110px] gap-x-[16px] gap-y-0'
const TRUNCATE = 'overflow-hidden text-ellipsis whitespace-nowrap'

function Row({ item }: { item: SealedCase }) {
  return (
    <div role="row" className={`${GRID} min-h-[48px] items-center border-b border-border px-[20px]`}>
      <div role="cell">
        <Seal verdict={item.verdict} size={30} glyph={16} />
      </div>
      <div role="cell" className="font-mono text-code">
        {printable(item.id)}
      </div>
      <div role="cell" className="font-mono text-code-sm text-ink-muted">
        {dayMinute(item.at)}
      </div>
      <div role="cell" className="flex min-w-0 flex-col">
        <span className={TRUNCATE}>{printable(item.title)}</span>
        <span className={`text-caption text-ink-muted ${TRUNCATE}`}>{printable(item.reason)}</span>
      </div>
      <div role="cell" className="font-semibold">
        {printable(item.action)}
      </div>
      <div role="cell" className="text-ink-muted">
        {printable(item.by)}
      </div>
    </div>
  )
}

/** The cases sealed in the last 7 days (Decisions:63-78), newest first as the API sent them. */
export function SealedTable({ sealed }: { sealed: SealedCase[] }) {
  if (sealed.length === 0) return <StatePanel state="empty">{NOTHING}</StatePanel>
  return (
    <Panel scroll label="Table of sealed cases">
      <div role="table" aria-label="Sealed cases" className="min-w-[860px]">
        {sealed.map((item) => (
          <Row key={item.id} item={item} />
        ))}
      </div>
    </Panel>
  )
}
