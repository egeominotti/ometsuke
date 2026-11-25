import { cx } from './cx'

export interface DensityColumn {
  routine: number
  medium: number
  high: number
}

// Whole class names, so Tailwind finds them (Main:158).
const LEVEL = { routine: 'bg-(--figure-routine)', medium: 'bg-warning', high: 'bg-danger' } as const

function squares(column: DensityColumn): (keyof typeof LEVEL)[] {
  const count = (n: number) => Math.max(0, Math.floor(n))
  return [
    ...Array<'routine'>(count(column.routine)).fill('routine'),
    ...Array<'medium'>(count(column.medium)).fill('medium'),
    ...Array<'high'>(count(column.high)).fill('high'),
  ]
}

/**
 * The events of a window as columns of squares (Main:33-41): each column a slice of time, each
 * square a share of its events, the routine ones at the foot, then medium, then high or critical.
 * A picture of the counts the sentence above it states, so it is hidden from assistive technology.
 */
export function DensityStrip({ columns }: { columns: DensityColumn[] }) {
  return (
    <div aria-hidden="true" className="flex h-[84px] items-end gap-[3px]">
      {columns.map((column, index) => (
        <div key={index} className="flex min-w-0 flex-[1_1_0] flex-col-reverse gap-[2px]">
          {squares(column).map((level, square) => (
            <span key={square} data-level={level} className={cx('block h-[8px]', LEVEL[level])} />
          ))}
        </div>
      ))}
    </div>
  )
}
