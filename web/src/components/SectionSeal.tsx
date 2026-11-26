import type { HTMLAttributes } from 'react'
import { cx } from './cx'
import { DecisionIcon, EnforceIcon, RecordIcon, SettingsIcon, WatchIcon } from './icons/generated'

const ICONS = {
  watch: WatchIcon,
  decision: DecisionIcon,
  enforce: EnforceIcon,
  record: RecordIcon,
  settings: SettingsIcon,
}

export type SectionIcon = keyof typeof ICONS

const LOOK: Record<22 | 32, string> = {
  22: 'size-[22px] border border-ink-muted text-ink',
  32: 'size-[32px] border-[1.5px] border-ink',
}

export interface SectionSealProps extends Omit<HTMLAttributes<HTMLSpanElement>, 'children'> {
  icon: SectionIcon
  size: 22 | 32
}

/** The section name is printed beside its icon, so only the name is announced. */
export function SectionSeal({ icon, size, className, ...props }: SectionSealProps) {
  const Icon = ICONS[icon]
  return (
    <span
      aria-hidden="true"
      data-mark={icon}
      data-size={size}
      className={cx('box-border inline-flex items-center justify-center border-solid', LOOK[size], className)}
      {...props}
    >
      <Icon size={size === 22 ? 16 : 20} />
    </span>
  )
}
