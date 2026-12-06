import { useActiveNode } from '@/api/nodeScope'
import type { PolicyRow } from '@/api/pending/policies'
import { AppLink } from '@/components/AppLink'
import { Panel } from '@/components/Panel'
import { PolicyBlock } from '@/components/PolicyBlock'
import { Tag } from '@/components/Tag'
import { textTone } from '@/components/tone'
import { printable } from '@/domain/ids'
import { policyStandingLook } from '@/domain/words'
import { blockStanding, policyPath } from './policyWords'

// Every class is written whole so Tailwind finds it (Policies:35, 44).
const GRID = 'grid grid-cols-[44px_minmax(0,1fr)_150px_190px_90px_190px] gap-x-[16px] gap-y-0'

/** The next thing to do with a policy: a link inside the interface, else its words alone (AppLink). */
function Next({ next }: { next: PolicyRow['next'] }) {
  return (
    <AppLink href={next.to} className="text-caption">
      {printable(next.label)}
    </AppLink>
  )
}

function Row({ row, remote }: { row: PolicyRow; remote: boolean }) {
  const look = policyStandingLook(row.standing)
  const targetHref = remote ? row.next.to : policyPath(row.name)
  return (
    <div role="row" className={`${GRID} items-center border-t border-border px-[20px] py-[14px]`}>
      <div role="cell">
        <PolicyBlock standing={blockStanding(row.standing)} size={40} strokeWidth={1} />
      </div>
      <div role="cell" className="flex min-w-0 flex-col gap-[2px]">
        <AppLink href={targetHref} className="font-mono text-code text-ink wrap-anywhere">
          {printable(row.name)}
        </AppLink>
        <span className="text-caption text-ink-muted">{printable(row.what)}</span>
      </div>
      <div role="cell" className="flex flex-col gap-[2px]">
        <span className={`font-mono text-code ${textTone(row.hookTone)}`}>{printable(row.hooks)}</span>
        <span className="text-caption text-ink-muted">{printable(row.hookNote)}</span>
      </div>
      <div role="cell" className="text-[13px] leading-5">
        {printable(row.did)}
      </div>
      <div role="cell" className="font-mono text-code-sm text-ink-muted">
        {printable(row.memory)}
      </div>
      <div role="cell" className="flex flex-col items-start gap-[4px]">
        <Tag tone={look.tone} filled={look.filled}>
          {printable(row.standing)}
        </Tag>
        <Next next={row.next} />
      </div>
    </div>
  )
}

/** The policies of the host (Policies:33-63), in the order the API sent them. */
export function PolicyTable({ rows }: { rows: PolicyRow[] }) {
  const remote = useActiveNode() !== null
  return (
    <Panel as="section" scroll label="Policies">
      <div role="table" aria-label="Policies" className="min-w-[920px]">
        <div role="row" className={`${GRID} bg-surface-sunken px-[20px] py-[8px] text-label text-ink-muted uppercase`}>
          <div role="columnheader">
            <span className="sr-only">Block</span>
          </div>
          <div role="columnheader">Policy</div>
          <div role="columnheader">Hooks in the kernel</div>
          <div role="columnheader">What it did</div>
          <div role="columnheader">Memory</div>
          <div role="columnheader">Standing</div>
        </div>
        {rows.map((row, index) => (
          <Row key={`${index}:${row.name}`} row={row} remote={remote} />
        ))}
      </div>
    </Panel>
  )
}
