import type { GraphTab } from '@/api/pending/graphs'
import { cx } from '@/components/cx'
import { useNotYet } from '@/components/NotYet'
import { printable } from '@/domain/ids'

// Graphs:33: the box of a link, rebuilt on a button. The button's own font, alignment, border,
// margin and box-sizing are reset to what the mockup's anchor has by default.
const TAB = cx(
  'm-0 box-content flex min-w-0 flex-[1_1_240px] cursor-pointer flex-col gap-[2px]',
  'border-t-0 border-r border-b-0 border-l-0 border-solid border-border',
  'px-[20px] py-[12px] text-start text-ink [font:inherit]',
)
const CURRENT = 'bg-(--figure-selected) shadow-[inset_0_-2px_0_var(--live)]'
const OTHER = 'bg-transparent shadow-[inset_0_-2px_0_transparent]'

/**
 * The graphs (Graphs:31-38), the one shown on the selection ground with a `live` line at its
 * foot. The API answers for one graph only, so choosing another says it is not available yet.
 */
export function GraphTabs({ graphs }: { graphs: GraphTab[] }) {
  const notYet = useNotYet()
  return (
    <div role="group" aria-label="Graphs" className="flex flex-wrap gap-0 border border-border bg-surface">
      {graphs.map((g, index) => (
        <button
          key={`${index}:${g.name}`}
          type="button"
          aria-current={g.selected ? 'true' : undefined}
          onClick={g.selected ? undefined : notYet}
          className={cx(TAB, g.selected ? CURRENT : OTHER)}
        >
          <span className="font-mono text-[13px] leading-5">{printable(g.name)}</span>
          <span className="text-caption text-ink-muted">{printable(g.note)}</span>
        </button>
      ))}
    </div>
  )
}
