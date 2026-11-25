import type { HTMLAttributes } from 'react'
import { cx } from './cx'
import { SEAL_FONT, SEAL_FONT_AUDIT } from './sealFont'

export type Verdict = 'approved' | 'rejected' | 'machine' | 'owed'

const SIZE: Record<30 | 48 | 64, string> = { 30: 'size-[30px]', 48: 'size-[48px]', 64: 'size-[64px]' }

// What each verdict looks like and says (Decisions:67 and :90-95, AuditLog:45 and :68-70, Decisions:52, Main:78).
const LOOK: Record<Verdict, { box: string; char: string; name?: string }> = {
  approved: {
    box: 'border-solid border-ink bg-ink text-(color:--figure-on-filled) -rotate-3',
    char: '可',
    name: 'Approved',
  },
  rejected: { box: 'border-solid border-ink text-ink -rotate-3', char: '否', name: 'Rejected' },
  machine: { box: 'border-dashed border-border-strong text-ink-muted', char: '', name: 'Done by Ometsuke' },
  owed: { box: 'border-dashed border-ink-muted', char: '' },
}

export interface SealProps extends Omit<HTMLAttributes<HTMLSpanElement>, 'children'> {
  verdict: Verdict
  size: 30 | 48 | 64
  /** The character's size: 16 in the cases table, 15 in the audit log. */
  glyph?: 15 | 16
}

/**
 * A person's seal, or the dashed square of what Ometsuke did itself. An owed seal is the empty
 * place where a seal will go, so it says nothing to assistive technology and, holding no
 * character, carries no language (Main:78).
 */
export function Seal({ verdict, size, glyph = 16, className, style, ...props }: SealProps) {
  const look = LOOK[verdict]
  return (
    <span
      lang={verdict === 'owed' ? undefined : 'ja'}
      {...(look.name === undefined ? { 'aria-hidden': true } : { role: 'img', 'aria-label': look.name })}
      data-verdict={verdict}
      data-size={size}
      className={cx(
        'box-border inline-flex items-center justify-center border-[1.5px] leading-none',
        glyph === 15 ? 'text-[15px]' : 'text-[16px]',
        SIZE[size],
        look.box,
        className,
      )}
      style={{ fontFamily: glyph === 15 ? SEAL_FONT_AUDIT : SEAL_FONT, ...style }}
      {...props}
    >
      {look.char}
    </span>
  )
}
