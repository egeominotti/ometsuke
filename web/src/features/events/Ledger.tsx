import { FlexRender, useTable } from '@tanstack/react-table'
import { useVirtualizer } from '@tanstack/react-virtual'
import { type KeyboardEvent, type ReactNode, useCallback, useEffect, useRef } from 'react'
import type { components } from '@/api/generated/schema'
import { cx } from '@/components/cx'
import { columns, features, GRID, LedgerRow, rowId } from './LedgerRow'

type Entry = components['schemas']['Entry']

/** Every row is 32px tall (Events:68); the header row too (8 + 16 + 8, Events:58). */
const ROW = 32
const HEAD = 32
const KEYS: Record<string, (index: number, last: number) => number> = {
  ArrowDown: (i, last) => Math.min(i + 1, last),
  ArrowUp: (i) => Math.max(i - 1, 0),
  Home: () => 0,
  End: (_, last) => last,
}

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

  // TanStack Virtual returns functions that cannot be memoised; it is used as its examples do.
  // eslint-disable-next-line react-hooks/incompatible-library
  const virtualizer = useVirtualizer({
    count: rows.length,
    getScrollElement: () => scroller.current,
    estimateSize: () => ROW,
    scrollMargin: HEAD,
    overscan: 8,
    getItemKey: (index) => rows[index]?.id ?? index,
  })
  const items = virtualizer.getVirtualItems()
  const lastShown = items.at(-1)?.index

  // The end is reached when the last row is in the window; the effect runs again whenever the
  // ledger can load more, so a request made during a read is not lost.
  const endReached = lastShown !== undefined && lastShown >= rows.length - 1
  useEffect(() => {
    if (endReached && hasOlder) loadOlder()
  }, [endReached, hasOlder, loadOlder, rows.length])

  // A row that took the selection from the keyboard takes the focus once it is drawn.
  useEffect(() => {
    const id = focusNext.current
    const element = id === undefined ? undefined : elements.current.get(id)
    if (element !== undefined) {
      element.focus()
      focusNext.current = undefined
    }
  })

  const register = useCallback((id: string, element: HTMLDivElement | null) => {
    if (element === null) elements.current.delete(id)
    else elements.current.set(id, element)
  }, [])

  const onKey = (event: KeyboardEvent<HTMLDivElement>, id: string) => {
    const step = KEYS[event.key]
    if (step === undefined) return
    event.preventDefault()
    const index = step(
      rows.findIndex((r) => r.id === id),
      rows.length - 1,
    )
    const target = rows[index]
    if (target === undefined) return
    focusNext.current = target.id
    virtualizer.scrollToIndex(index)
    onSelect(target.id)
  }

  const total = virtualizer.getTotalSize()
  const first = items[0]
  const last = items.at(-1)
  const above = first === undefined ? 0 : first.start - HEAD
  const below = last === undefined ? total : total - (last.end - HEAD)
  const selectedShown = items.some((item) => rows[item.index]?.id === selected)

  return (
    <>
      <div ref={scroller} className="max-h-[max(512px,calc(100vh-305px))] overflow-auto">
        <div role="grid" aria-label="Event ledger" aria-rowcount={rows.length + 1} className="min-w-[700px] tabular-nums">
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
          {above > 0 && <div aria-hidden="true" style={{ height: above }} />}
          {items.map((item, k) => {
            const row = rows[item.index]
            if (row === undefined) return null
            return (
              <LedgerRow
                key={row.id}
                row={row}
                rowIndex={item.index + 2}
                selected={row.id === selected}
                tabbable={selectedShown ? row.id === selected : k === 0}
                onSelect={onSelect}
                onKey={onKey}
                register={register}
              />
            )
          })}
          {below > 0 && <div aria-hidden="true" style={{ height: below }} />}
        </div>
      </div>
      {footer}
    </>
  )
}
