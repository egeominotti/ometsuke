import type { HTMLAttributes } from 'react'
import { cx } from './cx'

export interface PanelProps extends HTMLAttributes<HTMLElement> {
  as?: 'div' | 'section' | 'article' | 'aside'
  /** Corner ticks in the `live` colour, for the thing the page is about (Main:60). */
  ticks?: boolean
  /**
   * A table wider than the panel scrolls inside it (a window of 1024px), and the panel takes the
   * focus so the keyboard can scroll it: for content with nothing of its own to focus.
   */
  scroll?: boolean
}

/** A surface with a hairline (Main:31). Padding and layout are the caller's, as in the mockups. */
export function Panel({ as: Element = 'div', ticks = false, scroll = false, className, ...props }: PanelProps) {
  return (
    <Element
      data-ticks={String(ticks)}
      tabIndex={scroll ? 0 : undefined}
      className={cx('border border-border bg-surface', ticks && 'corner-ticks', scroll && 'overflow-x-auto', className)}
      {...props}
    />
  )
}
