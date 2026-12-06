import { useCallback, useEffect, useRef, useState } from 'react'

/** Whether this page may write to the clipboard; without it a copy control is not drawn. */
export function canCopy(): boolean {
  return typeof navigator !== 'undefined' && typeof navigator.clipboard?.writeText === 'function'
}

const SAID_FOR = 3000

/**
 * The one copy to the clipboard of the console: `copy` writes the text as it came, and `said` is
 * what a polite status says for three seconds after, "Copied" or "Could not copy", else empty.
 */
export function useCopy(): { said: string; copy: (text: string) => void } {
  const [said, setSaid] = useState('')
  const timer = useRef<number | undefined>(undefined)
  useEffect(() => () => window.clearTimeout(timer.current), [])
  const copy = useCallback((text: string) => {
    const say = (words: string) => {
      setSaid(words)
      window.clearTimeout(timer.current)
      timer.current = window.setTimeout(() => setSaid(''), SAID_FOR)
    }
    if (!canCopy()) {
      say('Could not copy')
      return
    }
    navigator.clipboard.writeText(text).then(
      () => say('Copied'),
      () => say('Could not copy'),
    )
  }, [])
  return { said, copy }
}
