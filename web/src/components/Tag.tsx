import type { HTMLAttributes } from 'react'
import { printable } from '../domain/ids'
import { severityLook } from '../domain/severity'
import type { Tone } from '../domain/sentence'
import { cx } from './cx'

// Every class is written whole so Tailwind finds it. The filled text is the figure variable, not
// `bg`: in light it is white (reference section 3).
const OUTLINE: Record<Tone, string> = {
  danger: 'border-danger text-danger',
  warning: 'border-warning text-warning',
  info: 'border-info text-info',
  live: 'border-live text-live',
  success: 'border-success text-success',
}

const FILLED: Record<Tone, string> = {
  danger: 'border-danger bg-danger text-(color:--figure-on-filled)',
  warning: 'border-warning bg-warning text-(color:--figure-on-filled)',
  info: 'border-info bg-info text-(color:--figure-on-filled)',
  live: 'border-live bg-live text-(color:--figure-on-filled)',
  success: 'border-success bg-success text-(color:--figure-on-filled)',
}

export interface TagProps extends HTMLAttributes<HTMLSpanElement> {
  tone: Tone
  filled?: boolean
  /** `row` is a tag inside a list row (Main:140); `head` is one in a panel's head (Main:63). */
  size?: 'row' | 'head'
}

export function Tag({ tone, filled = false, size = 'row', className, children, ...props }: TagProps) {
  const safeTone: Tone = Object.hasOwn(OUTLINE, tone) ? tone : 'info'
  return (
    <span
      data-tone={safeTone}
      data-filled={String(filled)}
      data-size={size}
      className={cx(
        'border text-label uppercase',
        size === 'head' ? 'px-[6px] py-[1px]' : 'px-[6px] py-0',
        filled ? FILLED[safeTone] : OUTLINE[safeTone],
        className,
      )}
      {...props}
    >
      {children}
    </span>
  )
}

/** A severity as the API sent it: the look comes from `severityLook`, the word is untouched but `printable`. */
export function SeverityTag({ severity, size, ...props }: { severity: string; size?: 'row' | 'head' } & Omit<TagProps, 'tone' | 'filled' | 'children'>) {
  const { tone, filled } = severityLook(severity)
  return (
    <Tag tone={tone} filled={filled} size={size} {...props}>
      {printable(severity)}
    </Tag>
  )
}
