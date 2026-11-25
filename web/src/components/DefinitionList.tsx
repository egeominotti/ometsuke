import type { ReactNode } from 'react'
import { printable } from '../domain/ids'
import { cx } from './cx'

export interface DefinitionRow {
  label: string
  value: ReactNode
  /** A value the entry or the host sent: mono 13 (Events:101). */
  mono?: boolean
}

/** Rows whose labels and values are the server's words: each is made printable (Health:64-72, Settings:71-78). */
export function textRows(rows: readonly { label: string; value: string; mono?: boolean }[]): DefinitionRow[] {
  return rows.map((row) => ({ label: printable(row.label), value: printable(row.value), mono: row.mono }))
}

// Whole class names, so Tailwind finds them.
const COLUMNS = { 112: 'grid-cols-[112px_minmax(0,1fr)]', 170: 'grid-cols-[170px_minmax(0,1fr)]' }
const ROW_GAP = { 8: 'gap-y-[8px]', 10: 'gap-y-[10px]' }

/** Terms in `ink-muted` and their values on a two-column grid (Events:100-111, Health:64-72, Settings:71-78). */
export function DefinitionList({
  labelWidth,
  gap = 8,
  rows,
}: {
  labelWidth: 112 | 170
  gap?: 8 | 10
  rows: DefinitionRow[]
}) {
  return (
    <dl data-label-width={labelWidth} className={cx('m-0 grid gap-x-[12px]', COLUMNS[labelWidth], ROW_GAP[gap])}>
      {rows.map((row, index) => (
        <Row key={`${index}:${row.label}`} {...row} />
      ))}
    </dl>
  )
}

function Row({ label, value, mono = false }: DefinitionRow) {
  return (
    <>
      <dt className="text-ink-muted">{label}</dt>
      <dd className={cx('m-0 wrap-anywhere', mono && 'font-mono text-[13px]')}>{value}</dd>
    </>
  )
}
