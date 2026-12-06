import { createColumnHelper, FlexRender, type Row, tableFeatures } from '@tanstack/react-table'
import { type KeyboardEvent, memo } from 'react'
import type { components } from '@/api/generated/schema'
import { cx } from '@/components/cx'
import { IncompleteMark } from '@/components/IncompleteMark'
import { Mark } from '@/components/Mark'
import { SeverityTag } from '@/components/Tag'
import { commandLine, printable } from '@/domain/ids'
import { severityLook } from '@/domain/severity'
import { clock } from '@/domain/time'
import { gapWords } from '@/domain/words'

type Entry = components['schemas']['Entry']

export const features = tableFeatures({})
const helper = createColumnHelper<typeof features, Entry>()

/** A header the mockup leaves blank, named for assistive technology only (Events:58). */
const unseen = (words: string) => () => <span className="sr-only">{words}</span>

/** The columns of Events:58-80, in the mockup's order; two have no visible header. */
export const columns = helper.columns([
  helper.display({ id: 'time', header: 'Time, UTC', cell: ({ row }) => printable(clock(row.original.at)) }),
  helper.display({
    id: 'mark',
    header: unseen('Severity mark'),
    cell: ({ row }) => <Mark tone={severityLook(row.original.severity).tone} shape="square" size={7} />,
  }),
  helper.display({ id: 'severity', header: 'Severity', cell: ({ row }) => <SeverityTag severity={row.original.severity} /> }),
  helper.display({ id: 'kind', header: 'Kind', cell: ({ row }) => printable(row.original.kind) }),
  helper.display({ id: 'process', header: 'Process', cell: ({ row }) => printable(commandLine(row.original.process)) }),
  helper.display({ id: 'pid', header: 'PID', cell: ({ row }) => String(row.original.process.pid) }),
  helper.display({
    id: 'gap',
    header: unseen('Something missing'),
    cell: ({ row }) => (row.original.gaps.length > 0 ? <IncompleteMark label={printable(gapWords(row.original.gaps))} /> : null),
  }),
])

/** The ID of a row is the entry's: a selection follows the entry when live ones arrive above it. */
export const rowId = (entry: Entry): string => entry.id

// Every class is written whole so Tailwind finds it (Events:58, 68-74).
export const GRID = 'grid grid-cols-[116px_16px_86px_62px_minmax(0,1fr)_60px_20px] gap-x-[12px] gap-y-0'
const SMALL_MONO = 'font-mono text-code-sm text-ink-muted'
const CELL: Record<string, string | undefined> = {
  time: SMALL_MONO,
  mark: 'flex items-center justify-center self-stretch [background:linear-gradient(var(--border),var(--border))_center/1px_100%_no-repeat]',
  kind: SMALL_MONO,
  process: 'truncate font-mono text-code',
  pid: 'font-mono text-code-sm',
}

export interface LedgerRowProps {
  row: Row<typeof features, Entry>
  /** Its place in the grid; the header row is 1. */
  rowIndex: number
  selected: boolean
  /** The one row of the grid that Tab reaches. */
  tabbable: boolean
  onSelect: (id: string) => void
  onKey: (event: KeyboardEvent<HTMLDivElement>, id: string) => void
  register: (id: string, element: HTMLDivElement | null) => void
}

/** One entry of the ledger (Events:68-80): the selected one raised with a `live` mark, a hovered one on `accent-soft`. */
export const LedgerRow = memo(function LedgerRow({ row, rowIndex, selected, tabbable, onSelect, onKey, register }: LedgerRowProps) {
  return (
    <div
      ref={(element) => register(row.id, element)}
      role="row"
      aria-rowindex={rowIndex}
      aria-selected={selected}
      tabIndex={tabbable ? 0 : -1}
      onClick={() => onSelect(row.id)}
      onKeyDown={(event) => onKey(event, row.id)}
      className={cx(
        GRID,
        'h-[32px] cursor-pointer items-center px-[16px]',
        selected ? 'bg-(--figure-selected) shadow-[inset_2px_0_0_var(--live)]' : 'hover:bg-accent-soft',
      )}
    >
      {row.getAllCells().map((cell) => (
        <div
          key={cell.id}
          role="gridcell"
          aria-hidden={cell.column.id === 'mark' ? true : undefined}
          className={CELL[cell.column.id]}
        >
          <FlexRender cell={cell} />
        </div>
      ))}
    </div>
  )
})
