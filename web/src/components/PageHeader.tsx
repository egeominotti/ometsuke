import type { ReactNode } from 'react'
import { AppLink } from './AppLink'
import { cx } from './cx'

export interface PageHeaderProps {
  /** A `SectionSeal`, or the icon of the thing the page is about (PolicyDetail:25). */
  seal?: ReactNode
  title: string
  /** The page this one belongs to, drawn above the title (DecisionDetail:27). */
  crumb?: { label: string; to: string }
  /** The title is a name, not a word: mono 22/30 (PolicyDetail:30). */
  mono?: boolean
  /** What sits at the end of the row: a tag, a button, a live marker. */
  children?: ReactNode
}

/** The head of a screen (Main:25-29, DecisionDetail:25-32, PolicyDetail:25-33). */
export function PageHeader({ seal, title, crumb, mono = false, children }: PageHeaderProps) {
  const heading = (
    <h1
      data-mono={String(mono)}
      className={cx(
        'm-0',
        mono ? 'font-mono text-[22px] leading-[30px] font-medium wrap-anywhere' : 'font-display text-heading',
        crumb === undefined && 'grow',
      )}
    >
      {title}
    </h1>
  )
  return (
    <div className="flex flex-wrap items-center gap-[12px]">
      {seal}
      {crumb === undefined ? (
        heading
      ) : (
        <div className={cx('flex grow flex-col', mono && 'min-w-0')}>
          <AppLink href={crumb.to} className="text-caption">
            {crumb.label}
          </AppLink>
          {heading}
        </div>
      )}
      {children}
    </div>
  )
}
