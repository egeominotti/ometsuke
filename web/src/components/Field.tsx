import type { InputHTMLAttributes, ReactNode, Ref, SelectHTMLAttributes, TextareaHTMLAttributes } from 'react'
import { cx } from './cx'

// The box every control shares (Events:42, DecisionDetail:151): the sunken ground, the strong border.
const BOX = 'rounded-sm border border-border-strong bg-surface-sunken text-ink'

/** A control with its label above it, 4px apart (Events:33-34). Width and flex are the caller's. */
export function Field({ label, htmlFor, className, children }: { label: string; htmlFor: string; className?: string; children: ReactNode }) {
  return (
    <div className={cx('flex flex-col gap-[4px]', className)}>
      <label htmlFor={htmlFor} className="text-label text-ink-muted uppercase">
        {label}
      </label>
      {children}
    </div>
  )
}

export interface TextInputProps extends InputHTMLAttributes<HTMLInputElement> {
  /** The input itself, for a caller that moves the focus to it. */
  ref?: Ref<HTMLInputElement>
  /** A name, an address, a command: mono 13 (Graphs:75, FirstRun:36). */
  mono?: boolean
  /** The box's height: 32, or 36 in the first-run form (FirstRun:36). */
  height?: 32 | 36
  /** No box of its own, for an `InputWell` that draws it (Events:37). */
  bare?: boolean
}

export function TextInput({ mono = false, height = 32, bare = false, type = 'text', className, ...props }: TextInputProps) {
  return (
    <input
      type={type}
      data-mono={String(mono)}
      className={cx(
        mono ? 'font-mono' : '[font-family:inherit]',
        bare
          ? cx('h-[28px] min-w-0 grow border-0 bg-transparent p-0 text-ink outline-0', mono ? 'text-code' : 'text-[14px]')
          : cx('box-border min-w-0 px-[10px]', BOX, height === 36 ? 'h-[36px]' : 'h-[32px]', mono ? 'text-[13px]' : 'text-[14px]'),
        className,
      )}
      {...props}
    />
  )
}

export interface SelectProps extends SelectHTMLAttributes<HTMLSelectElement> {
  /** No box of its own, for an `InputWell` that draws it (ProcessTree:31). */
  bare?: boolean
}

export function Select({ bare = false, className, ...props }: SelectProps) {
  return (
    <select
      className={cx(
        '[font-family:inherit] text-[14px]',
        bare ? 'h-[28px] border-0 bg-transparent text-ink outline-0' : cx('box-border h-[32px] px-[8px]', BOX),
        className,
      )}
      {...props}
    />
  )
}

export function TextArea({ className, ...props }: TextareaHTMLAttributes<HTMLTextAreaElement> & { ref?: Ref<HTMLTextAreaElement> }) {
  return (
    <textarea className={cx('box-border w-full resize-y px-[10px] py-[8px] text-body [font-family:inherit]', BOX, className)} {...props} />
  )
}

/** The browser's own checkbox, 16px, in the `ink` accent colour (Settings:80). */
export function Checkbox({ className, ...props }: Omit<InputHTMLAttributes<HTMLInputElement>, 'type'>) {
  return <input type="checkbox" className={cx('mx-0 mt-[2px] mb-0 size-[16px] accent-ink', className)} {...props} />
}

/**
 * A box that holds an icon and one bare control; it takes the focus ring when the control has the
 * focus (Events:35-38, ProcessTree:28-32).
 */
export function InputWell({ icon, className, children }: { icon: ReactNode; className?: string; children: ReactNode }) {
  return (
    <div
      className={cx(
        'box-border flex h-[32px] items-center gap-[8px] px-[10px] focus-within:outline-2 focus-within:outline-offset-2 focus-within:outline-focus',
        BOX,
        className,
      )}
    >
      <span aria-hidden="true" className="flex shrink-0 text-ink-muted">
        {icon}
      </span>
      {children}
    </div>
  )
}
