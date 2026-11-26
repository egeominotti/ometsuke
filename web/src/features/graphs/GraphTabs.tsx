import type { GraphTab } from '@/api/pending/graphs'
import { cx } from '@/components/cx'
import { AppLink } from '@/components/AppLink'
import { printable } from '@/domain/ids'

const TAB = cx(
  'm-0 box-content flex min-w-0 flex-[1_1_240px] cursor-pointer flex-col gap-[2px]',
  'border-t-0 border-r border-b-0 border-l-0 border-solid border-border',
  'px-[20px] py-[12px] no-underline text-start text-ink [font:inherit]',
)
const CURRENT = 'bg-(--figure-selected) shadow-[inset_0_-2px_0_var(--live)]'
const OTHER = 'bg-transparent shadow-[inset_0_-2px_0_transparent]'

export function GraphTabs({ graphs }: { graphs: GraphTab[] }) {
  return (
    <div role="group" aria-label="Graphs" className="flex flex-wrap gap-0 border border-border bg-surface">
      {graphs.map((g, index) => (
        <AppLink
          key={`${index}:${g.name}`}
          href={g.to}
          aria-current={g.selected ? 'true' : undefined}
          className={cx(TAB, g.selected ? CURRENT : OTHER)}
        >
          <span className="font-mono text-[13px] leading-5">{printable(g.name)}</span>
          <span className="text-caption text-ink-muted">{printable(g.note)}</span>
        </AppLink>
      ))}
    </div>
  )
}
