import type { HTMLAttributes } from 'react'
import { cx } from './cx'

export interface PanelProps extends HTMLAttributes<HTMLElement> {
  as?: 'div' | 'section' | 'article' | 'aside'
  /** Corner ticks in the `live` colour, for the thing the page is about (Main:60). */
  ticks?: boolean
}

/** A surface with a hairline (Main:31). Padding and layout are the caller's, as in the mockups. */
export function Panel({ as: Element = 'div', ticks = false, className, ...props }: PanelProps) {
  return (
    <Element
      data-ticks={String(ticks)}
      className={cx('border border-border bg-surface', ticks && 'corner-ticks', className)}
      {...props}
    />
  )
}
