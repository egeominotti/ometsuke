import { FlexRender, useTable } from '@tanstack/react-table'
import { defaultRangeExtractor, type Range, useVirtualizer } from '@tanstack/react-virtual'
import { type KeyboardEvent, type ReactNode, useCallback, useEffect, useRef } from 'react'
import type { components } from '@/api/generated/schema'
import { cx } from '@/components/cx'
import { gridMove } from '@/components/gridKeys'
import { columns, features, GRID, LedgerRow, rowId } from './LedgerRow'

type Entry = components['schemas']['Entry']

/** Every row is 32px tall (Events:68); the header row too (8 + 16 + 8, Events:58). */
const ROW = 32
const HEAD = 32

export interface LedgerProps {
  entries: Entry[]
  selected: string | undefined
  onSelect: (id: string) => void
  hasOlder: boolean
  loadOlder: () => void
  /** The line under the rows (Events:84-87). */
  footer: ReactNode
}

/**
 * The ledger (Events:55-88): a grid over TanStack Table's row model, virtualised at a fixed row
 * height inside a viewport that scrolls. Rows above and below the window are spacers, so the
 * rendered rows stay in the normal flow. Reaching the last row asks for older entries.
 */
export function Ledger({ entries, selected, onSelect, hasOlder, loadOlder, footer }: LedgerProps) {
  const table = useTable({ features, columns, data: entries, getRowId: rowId })
  const rows = table.getRowModel().rows
  const scroller = useRef<HTMLDivElement>(null)
  const elements = useRef(new Map<string, HTMLDivElement>())
  const focusNext = useRef<string | undefined>(undefined)

  // The selected row is always drawn, also when it is scrolled out of the window: it is the
  // grid's one tab stop.
  const selectedIndex = rows.findIndex((r) => r.id === selected)
  const rangeExtractor = useCallback(
    (range: Range) => {
      const shown = defaultRangeExtractor(range)
      return selectedIndex < 0 || shown.includes(selectedIndex) ? shown : [...shown, selectedIndex].sort((a, b) => a - b)
    },
    [selectedIndex],
  )

  // TanStack Virtual returns functions that cannot be memoised; it is used as its examples do.
  // eslint-disable-next-line react-hooks/incompatible-library
  const virtualizer = useVirtualizer({
    count: rows.length,
    getScrollElement: () => scroller.current,
    estimateSize: () => ROW,
    scrollMargin: HEAD,
    // A row scrolled into view stops below the sticky header, not under it.
    scrollPaddingStart: HEAD,
    overscan: 8,
    rangeExtractor,
    getItemKey: (index) => rows[index]?.id ?? index,
  })
  const items = virtualizer.getVirtualItems()
  const lastInWindow = virtualizer.range?.endIndex

  // The end is reached when the last row is in the window; the effect runs again whenever the
  // ledger can load more, so a request made during a read is not lost.
  const endReached = lastInWindow !== undefined && lastInWindow >= rows.length - 1
  useEffect(() => {
    if (endReached && hasOlder) loadOlder()
  }, [endReached, hasOlder, loadOlder, rows.length])

  // A row that took the selection from the keyboard takes the focus once it is drawn.
  useEffect(() => {
    const id = focusNext.current
    if (id === undefined) return
    const element = elements.current.get(id)
    if (element !== undefined) {
      element.focus()
      focusNext.current = undefined
    } else if (!rows.some((r) => r.id === id)) {
      focusNext.current = undefined
    }
  })

  const latest = useRef({ rows, onSelect, virtualizer })
  useEffect(() => {
    latest.current = { rows, onSelect, virtualizer }
  })

  const register = useCallback((id: string, element: HTMLDivElement | null) => {
    if (element === null) elements.current.delete(id)
    else elements.current.set(id, element)
  }, [])

  const onKey = useCallback((event: KeyboardEvent<HTMLDivElement>, id: string) => {
    const step = gridMove(event.key)
    if (step === undefined) return
    event.preventDefault()
    const { rows: currentRows, onSelect: selectRow, virtualizer: currentVirt } = latest.current
    const index = step(
      currentRows.findIndex((r) => r.id === id),
      currentRows.length - 1,
    )
    const target = currentRows[index]
    if (target === undefined || target.id === id) return
    focusNext.current = target.id
    currentVirt.scrollToIndex(index)
    selectRow(target.id)
  }, [])

  // Spacers stand for the rows not drawn, before each drawn row that does not follow the last one.
  const total = virtualizer.getTotalSize()
  let drawnTo = 0
  const drawn: ReactNode[] = []
  items.forEach((item, k) => {
    const row = rows[item.index]
    if (row === undefined) return
    const gap = item.start - HEAD - drawnTo
    if (gap > 0) drawn.push(<div key={`gap-${String(item.index)}`} aria-hidden="true" style={{ height: gap }} />)
    drawnTo = item.end - HEAD
    drawn.push(
      <LedgerRow
        key={row.id}
        row={row}
        rowIndex={item.index + 2}
        selected={row.id === selected}
        tabbable={selectedIndex < 0 ? k === 0 : row.id === selected}
        onSelect={onSelect}
        onKey={onKey}
        register={register}
      />,
    )
  })
  if (total > drawnTo) drawn.push(<div key="gap-end" aria-hidden="true" style={{ height: total - drawnTo }} />)

  return (
    <>
      <div ref={scroller} className="max-h-[max(512px,calc(100vh-305px))] scroll-pt-[32px] overflow-auto">
        {/* While older pages remain the number of rows is unknown: -1, as ARIA says. */}
        <div role="grid" aria-label="Event ledger" aria-rowcount={hasOlder ? -1 : rows.length + 1} className="min-w-[700px] tabular-nums">
          {table.getHeaderGroups().map((group) => (
            <div
              key={group.id}
              role="row"
              aria-rowindex={1}
              className={cx(GRID, 'sticky top-0 bg-surface-sunken px-[16px] py-[8px] text-label text-ink-muted uppercase')}
            >
              {group.headers.map((header) => (
                <div key={header.id} role="columnheader">
                  <FlexRender header={header} />
                </div>
              ))}
            </div>
          ))}
          {drawn}
        </div>
      </div>
      {footer}
    </>
  )
}
