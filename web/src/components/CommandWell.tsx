import { useEffect, useRef, useState, type ReactNode } from 'react'
import { CopyIcon } from './icons/generated'
import { cx } from './cx'

type Result = 'idle' | 'copied' | 'failed'

function clipboardAvailable(): boolean {
  return typeof navigator !== 'undefined' && typeof navigator.clipboard?.writeText === 'function'
}

/**
 * A command line on the sunken ground (Main:67). With `copyText` and a clipboard it carries the
 * copy button of Events:96-99. The text is always a React child, so markup in it stays text.
 */
export function CommandWell({ children, copyText }: { children: ReactNode; copyText?: string }) {
  const [result, setResult] = useState<Result>('idle')
  const timer = useRef<number | undefined>(undefined)
  useEffect(() => () => window.clearTimeout(timer.current), [])

  if (copyText === undefined || !clipboardAvailable()) {
    return <div className="bg-surface-sunken px-[12px] py-[8px] font-mono text-code wrap-anywhere">{children}</div>
  }

  const copy = () => {
    const done = (next: Result) => {
      setResult(next)
      window.clearTimeout(timer.current)
      timer.current = window.setTimeout(() => setResult('idle'), 3000)
    }
    navigator.clipboard.writeText(copyText).then(
      () => done('copied'),
      () => done('failed'),
    )
  }

  return (
    <div className="flex items-start gap-[8px] bg-surface-sunken px-[12px] py-[8px]">
      <span className="min-w-0 grow font-mono text-code wrap-anywhere">{children}</span>
      <button
        type="button"
        aria-label="Copy the command line"
        onClick={copy}
        className={cx('h-[20px] w-[24px] shrink-0 cursor-pointer border-0 bg-transparent p-0 text-ink-muted')}
      >
        <CopyIcon size={16} />
      </button>
      <span role="status" className="sr-only">
        {result === 'copied' ? 'Copied' : result === 'failed' ? 'Could not copy' : ''}
      </span>
    </div>
  )
}
