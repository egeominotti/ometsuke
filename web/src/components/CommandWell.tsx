import type { ReactNode } from 'react'
import { printable } from '../domain/ids'
import { CopyIcon } from './icons/generated'
import { canCopy, useCopy } from './useCopy'

/**
 * A command line on the sunken ground (Main:67). With `copyText` and a clipboard it carries the
 * copy button of Events:96-99. The text is always a React child, so markup in it stays text, and a
 * string's control characters are shown by name (`printable`); `copyText` is copied as it came.
 */
export function CommandWell({ children: given, copyText }: { children: ReactNode; copyText?: string }) {
  // A command line is event text: its controls are named, not obeyed. The copy keeps them.
  const children = typeof given === 'string' ? printable(given) : given
  const { said, copy } = useCopy()

  if (copyText === undefined || !canCopy()) {
    return <div className="bg-surface-sunken px-[12px] py-[8px] font-mono text-code wrap-anywhere">{children}</div>
  }

  return (
    <div className="flex items-start gap-[8px] bg-surface-sunken px-[12px] py-[8px]">
      <span className="min-w-0 grow font-mono text-code wrap-anywhere">{children}</span>
      {said !== '' && (
        <span className={said.startsWith('Could') ? 'shrink-0 font-mono text-code-sm text-danger' : 'shrink-0 font-mono text-code-sm text-success'}>
          {said}
        </span>
      )}
      <button
        type="button"
        aria-label="Copy the command line"
        onClick={() => copy(copyText)}
        className="h-[20px] w-[24px] shrink-0 cursor-pointer border-0 bg-transparent p-0 text-ink-muted hover:text-ink"
      >
        <CopyIcon size={16} />
      </button>
      <span role="status" className="sr-only">
        {said}
      </span>
    </div>
  )
}
