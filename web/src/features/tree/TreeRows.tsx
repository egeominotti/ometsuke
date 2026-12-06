import { type KeyboardEvent, memo, type ReactNode, useCallback, useEffect, useMemo, useRef } from 'react'
import { cx } from '@/components/cx'
import { gridMove } from '@/components/gridKeys'
import { IncompleteMark } from '@/components/IncompleteMark'
import { Mark as Square, type MarkTone } from '@/components/Mark'
import { SeverityTag, Tag } from '@/components/Tag'
import { severityLook } from '@/domain/severity'
import { clock, clockMinutes } from '@/domain/time'
import { commandLine, printable } from '@/domain/ids'
import { type Mark, mergeMarks, type TreeRow } from '@/domain/tree'

const FROM_PROCFS = 'from-procfs'
// What a row needs to stay readable (ProcessTree:38-52): the indent, the elbow, the dot and their
// gaps, a floor for the command, the room of a tag, the pid and time columns, and the right padding.
// A grid is never narrower than its widest row needs, so a deep tree scrolls sideways to its command.
const COMMAND_FLOOR = 220
const TAG_ROOM = 80
const NEEDS = 18 + 10 + 9 + 10 + COMMAND_FLOOR + (10 + 76) + (10 + 100) + 16
const BASE_WIDTH = 640

const indent = (depth: number): number => 16 + depth * 28

/** The narrowest grid that shows every row's command: 640px, or what the deepest or most tagged row needs. */
function gridWidth(rows: TreeRow[], rowMarks: (Mark | undefined)[]): number {
  return rows.reduce((wide, row, index) => {
    const mark = rowMarks[index]
    const tagged = mark !== undefined && (mark.severity !== 'low' || mark.gaps.includes(FROM_PROCFS))
    return Math.max(wide, indent(row.depth) + NEEDS + (tagged ? TAG_ROOM : 0))
  }, BASE_WIDTH)
}

const SMALL_MONO = 'shrink-0 text-right font-mono text-code-sm text-ink-muted'

/** What a row says of its process: the dot, the tag, whether it is quiet, from what its mark says (ProcessTree:107-115). */
function look(mark: Mark | undefined): { dot: MarkTone; tag: ReactNode; quiet: boolean; unobserved: boolean } {
  const unobserved = mark?.gaps.includes(FROM_PROCFS) === true
  // Anything above low is loud, a word this interface does not know too; a gap counts as a mark.
  const loud = mark !== undefined && mark.severity !== 'low'
  let tag: ReactNode = null
  if (loud) tag = <SeverityTag severity={mark.severity} className="shrink-0" />
  else if (unobserved) {
    tag = (
      <Tag tone="warning" className="shrink-0">
        not observed
      </Tag>
    )
  }
  return {
    dot: loud ? severityLook(mark.severity).tone : unobserved ? 'warning' : 'neutral',
    tag,
    quiet: !loud && (mark === undefined || mark.gaps.length === 0),
    unobserved,
  }
}

/** The time column: when it started, "before {since}" when procfs gave the start, "unknown" without one. */
function when(row: TreeRow, unobserved: boolean, since: string | undefined): string {
  if (row.kind === 'runs') return `${clockMinutes(row.first)} on`
  if (unobserved && since !== undefined) return `before ${clockMinutes(since)}`
  return row.process.started === null ? 'unknown' : clock(row.process.started)
}

function ElbowAndDot({ depth, onPath, dot }: { depth: number; onPath: boolean; dot: MarkTone }) {
  const elbow = depth === 0 ? undefined : onPath ? 'border-b-2 border-l-2 border-live' : 'border-b border-l border-border'
  return (
    <>
      <span aria-hidden="true" className={cx('-mt-[18px] box-border size-[18px] shrink-0', elbow)} />
      <Square tone={dot} shape="square" size={9} className="shrink-0" />
    </>
  )
}

interface RowProps {
  row: TreeRow
  mark: Mark | undefined
  since: string | undefined
  selected: boolean
  /** True when the next row is one level deeper: the row's children follow it. */
  expanded: boolean
  tabbable: boolean
  onSelect: (execId: string) => void
  onKey: (event: KeyboardEvent<HTMLDivElement>, execId: string) => void
  register: (execId: string, element: HTMLDivElement | null) => void
}

/**
 * Whether a line draws the same: rows are made anew on every selection (flatten lights the path),
 * so they are compared by what they show, the process by identity (it is the tree's own object).
 */
function sameRow(a: TreeRow, b: TreeRow): boolean {
  if (a.kind === 'process' && b.kind === 'process') {
    return (
      a.process === b.process &&
      a.depth === b.depth &&
      a.onPath === b.onPath &&
      a.replacedCount === b.replacedCount &&
      a.foldedExecIds?.length === b.foldedExecIds?.length
    )
  }
  if (a.kind === 'runs' && b.kind === 'runs') {
    return a.depth === b.depth && a.command === b.command && a.count === b.count && a.everySeconds === b.everySeconds && a.first === b.first
  }
  return false
}

function sameLine(a: RowProps, b: RowProps): boolean {
  return (
    sameRow(a.row, b.row) &&
    a.mark === b.mark &&
    a.since === b.since &&
    a.selected === b.selected &&
    a.expanded === b.expanded &&
    a.tabbable === b.tabbable &&
    a.onSelect === b.onSelect &&
    a.onKey === b.onKey &&
    a.register === b.register
  )
}

/**
 * One line of the lineage (ProcessTree:38-52): 36px high, indented by depth, the lit path in `live`.
 * Memoised: a step of the selection draws again only the lines whose selection or path changed.
 */
const TreeLine = memo(function TreeLine({ row, mark, since, selected, expanded, tabbable, onSelect, onKey, register }: RowProps) {
  const { dot, tag, quiet, unobserved } = look(row.kind === 'process' ? mark : undefined)
  const process = row.kind === 'process' ? row.process : undefined
  const onPath = row.kind === 'process' && row.onPath
  return (
    <div
      ref={process === undefined ? undefined : (element) => register(process.exec_id, element)}
      role="row"
      aria-level={row.depth + 1}
      aria-selected={process === undefined ? undefined : selected}
      // The tree cannot be collapsed, so a row with children is always expanded.
      aria-expanded={expanded ? true : undefined}
      data-on-path={onPath ? 'true' : undefined}
      tabIndex={process === undefined ? undefined : tabbable ? 0 : -1}
      onClick={process === undefined ? undefined : () => onSelect(process.exec_id)}
      onKeyDown={process === undefined ? undefined : (event) => onKey(event, process.exec_id)}
      onFocus={(event) => {
        // A deep row is scrolled to its command, not to its padding.
        const command = event.currentTarget.querySelector('[data-command]')
        if (command instanceof HTMLElement && typeof command.scrollIntoView === 'function') command.scrollIntoView({ block: 'nearest', inline: 'nearest' })
      }}
      style={{ paddingLeft: indent(row.depth) }}
      className={cx(
        'flex min-h-[36px] items-center gap-[10px] pr-[16px]',
        process !== undefined && 'cursor-pointer',
        selected ? 'bg-(--figure-selected) shadow-[inset_2px_0_0_var(--live)]' : process !== undefined && 'hover:bg-accent-soft',
      )}
    >
      <ElbowAndDot depth={row.depth} onPath={onPath} dot={dot} />
      <span
        role="gridcell"
        data-command=""
        className={cx('min-w-[220px] grow truncate font-mono text-code', quiet ? 'text-ink-muted' : 'text-ink')}
      >
        {row.kind === 'runs'
          ? `${printable(row.command)} ${String(row.count)} runs, one every ${String(row.everySeconds)} s`
          : printable(commandLine(row.process))}
      </span>
      {row.kind === 'process' && (row.replacedCount ?? 0) > 0 && (
        <span role="gridcell" className="contents">
          <Tag tone="info" className="shrink-0">{`exec ×${String((row.replacedCount ?? 0) + 1)}`}</Tag>
        </span>
      )}
      {tag !== null && <span role="gridcell" className="contents">{tag}</span>}
      <span role="gridcell" className={cx(SMALL_MONO, 'w-[76px]')}>
        {process === undefined ? '' : `pid ${String(process.pid)}`}
      </span>
      <span role="gridcell" className={cx(SMALL_MONO, 'w-[100px]')}>
        {when(row, unobserved, since)}
      </span>
    </div>
  )
}, sameLine)

export interface TreeRowsProps {
  rows: TreeRow[]
  marks: Map<string, Mark>
  /** The earliest observed start, for "before {since}". */
  since: string | undefined
  selected: string | undefined
  onSelect: (execId: string) => void
  /** The line under the rows (ProcessTree:53-55). */
  footer: ReactNode
}

/**
 * The lineage (ProcessTree:37-55): a `treegrid` of rows in the order the API sent them. Up and
 * Down step over the processes (a `runs` row is not one), Enter or a click selects.
 */
export function TreeRows({ rows, marks, since, selected, onSelect, footer }: TreeRowsProps) {
  const elements = useRef(new Map<string, HTMLDivElement>())
  const { ids, idIndex } = useMemo(() => {
    const list: string[] = []
    const index = new Map<string, number>()
    for (const r of rows) {
      if (r.kind === 'process') {
        index.set(r.process.exec_id, list.length)
        list.push(r.process.exec_id)
      }
    }
    return { ids: list, idIndex: index }
  }, [rows])
  const rowMarks = useMemo(
    () => rows.map((row) => (row.kind === 'process' ? mergeMarks(marks, row.foldedExecIds, row.process.exec_id) : undefined)),
    [rows, marks],
  )
  const minWidth = useMemo(() => gridWidth(rows, rowMarks), [rows, rowMarks])
  // The one row Tab reaches: the selected process, else the first.
  const tabbable = selected !== undefined && idIndex.has(selected) ? selected : ids[0]

  // The handlers stay the same function across renders, so the memoised lines are not drawn again
  // for them; they read the rows and the caller's onSelect of the latest render.
  const latest = useRef({ ids, idIndex, onSelect })
  useEffect(() => {
    latest.current = { ids, idIndex, onSelect }
  })
  const register = useCallback((id: string, element: HTMLDivElement | null) => {
    if (element === null) elements.current.delete(id)
    else elements.current.set(id, element)
  }, [])
  const select = useCallback((id: string) => latest.current.onSelect(id), [])
  const onKey = useCallback((event: KeyboardEvent<HTMLDivElement>, id: string) => {
    if (event.key === 'Enter') {
      event.preventDefault()
      latest.current.onSelect(id)
      return
    }
    const step = gridMove(event.key)
    if (step === undefined) return
    event.preventDefault()
    const { ids: all, idIndex: index } = latest.current
    const target = all[step(index.get(id) ?? -1, all.length - 1)]
    if (target === undefined) return
    elements.current.get(target)?.focus()
    latest.current.onSelect(target)
  }, [])

  return (
    <>
      <div role="treegrid" aria-label="Process lineage" style={{ minWidth }} className="py-[12px]">
        {rows.map((row, index) => (
          <TreeLine
            key={row.kind === 'process' ? row.process.exec_id : `runs-${String(index)}`}
            row={row}
            mark={rowMarks[index]}
            since={since}
            selected={row.kind === 'process' && row.process.exec_id === selected}
            expanded={row.kind === 'process' && (rows[index + 1]?.depth ?? 0) > row.depth}
            tabbable={row.kind === 'process' && row.process.exec_id === tabbable}
            onSelect={select}
            onKey={onKey}
            register={register}
          />
        ))}
      </div>
      {footer}
    </>
  )
}

/** The words under the rows; each is a sentence of its own (ProcessTree:53-55). */
export function TreeFooter({ unobserved, children }: { unobserved: boolean; children?: ReactNode }) {
  return (
    <div className="flex flex-wrap items-center gap-x-[16px] gap-y-[6px] border-t border-border px-[16px] py-[8px] text-caption text-ink-muted">
      {unobserved && (
        <span className="inline-flex items-center gap-[6px]">
          <IncompleteMark label="read from procfs" size={14} decorative />
          The first process was already running when Tetragon started, so its start was read from procfs, not observed.
        </span>
      )}
      {children}
    </div>
  )
}
