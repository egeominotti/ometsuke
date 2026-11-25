import type { HTMLAttributes, ReactNode } from 'react'
import { cx } from './cx'

export interface NoticeProps extends Omit<HTMLAttributes<HTMLElement>, 'title'> {
  title: string
  /** A section across the page, title and text in a row (Policies:71-75). */
  inline?: boolean
  /** The roomier box of the sealed switch: 14px 16px and 8px gaps (ConfirmEnforce:34). */
  roomy?: boolean
  /** What ends an inline notice: a link (Policies:74). */
  action?: ReactNode
}

/** A warning on the soft warning ground, its title in the `warning` colour (Events:117-120). */
export function Notice({ title, inline = false, roomy = false, action, className, children, ...props }: NoticeProps) {
  if (inline) {
    return (
      <section
        className={cx('flex flex-wrap items-center gap-x-[16px] gap-y-[8px] bg-warning-soft px-[16px] py-[12px]', className)}
        {...props}
      >
        <span className="font-semibold text-warning">{title}</span>
        <span className="grow">{children}</span>
        {action}
      </section>
    )
  }
  return (
    <div
      className={cx('flex flex-col bg-warning-soft', roomy ? 'gap-[8px] px-[16px] py-[14px]' : 'gap-[4px] px-[14px] py-[12px]', className)}
      {...props}
    >
      <div className="font-semibold text-warning">{title}</div>
      {children}
    </div>
  )
}
