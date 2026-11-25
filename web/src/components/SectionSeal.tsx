import type { HTMLAttributes } from 'react'
import { cx } from './cx'
import { SEAL_FONT } from './sealFont'

export type SectionChar = '見' | '判' | '令' | '録' | '機'

const LOOK: Record<22 | 32, string> = {
  // Sidebar:20
  22: 'size-[22px] border border-ink-muted text-ink text-[13px]',
  // Main:26
  32: 'size-[32px] border-[1.5px] border-ink text-[18px]',
}

export interface SectionSealProps extends Omit<HTMLAttributes<HTMLSpanElement>, 'children'> {
  char: SectionChar
  size: 22 | 32
}

/** The character that names a section of the interface: decoration, so it is hidden from assistive technology. */
export function SectionSeal({ char, size, className, ...props }: SectionSealProps) {
  return (
    <span
      lang="ja"
      aria-hidden="true"
      data-size={size}
      className={cx('box-border inline-flex items-center justify-center border-solid font-medium leading-none', LOOK[size], className)}
      style={{ fontFamily: SEAL_FONT }}
      {...props}
    >
      {char}
    </span>
  )
}
