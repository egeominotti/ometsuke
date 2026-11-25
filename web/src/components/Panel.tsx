import type { HTMLAttributes } from 'react'
import { cx } from './cx'

interface PanelBase extends HTMLAttributes<HTMLElement> {
  as?: 'div' | 'section' | 'article' | 'aside'
  /** Corner ticks in the `live` colour, for the thing the page is about (Main:60). */
  ticks?: boolean
}

/**
 * A table wider than the panel scrolls inside it (a window of 1024px), and the panel takes the
 * focus so the keyboard can scroll it: for content with nothing of its own to focus. A place the
 * focus stops is a named region, so `scroll` needs a `label` or the id of the element that names it.
 */
type Scroll =
  | { scroll?: false; label?: never; labelledBy?: never }
  | { scroll: true; label: string; labelledBy?: never }
  | { scroll: true; labelledBy: string; label?: never }

export type PanelProps = PanelBase & Scroll

/** A surface with a hairline (Main:31). Padding and layout are the caller's, as in the mockups. */
export function Panel({ as: Element = 'div', ticks = false, scroll = false, label, labelledBy, className, ...props }: PanelProps) {
  const region = scroll ? { role: 'region', tabIndex: 0, 'aria-label': label, 'aria-labelledby': labelledBy } : {}
  return (
    <Element
      data-ticks={String(ticks)}
      className={cx('border border-border bg-surface', ticks && 'corner-ticks', scroll && 'overflow-x-auto', className)}
      {...props}
      // Last, so a caller cannot take the role, the tab stop or the name a scrolling panel needs.
      {...region}
    />
  )
}
