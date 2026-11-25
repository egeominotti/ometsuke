import { count } from '@/domain/ids'

export interface FooterCounts {
  /** The rows the ledger holds. */
  shown: number
  /** The counts' window once read: its total and its words, "In the last 15 minutes". */
  window?: { total: number; span: string }
  /** The container the ledger is filtered to, as its column names it. */
  container?: string
}

const lowerFirst = (s: string): string => s.charAt(0).toLowerCase() + s.slice(1)

/**
 * The sentence under the ledger (Events:124), one piece of text: "16 of 6,180 entries in the last 15
 * minutes." It never claims more rows of the window than the window holds: rows loaded beyond it
 * (older pages, live rows before the counts are read again) make it "140 entries shown; 12 in the
 * window." A container filter is named in it.
 */
export function footerWords({ shown, window, container }: FooterCounts): string {
  const rows = `${count(shown)} entries${container === undefined ? '' : ` of container ${container}`}`
  if (window === undefined) return `${rows}.`
  if (shown > window.total) return `${rows} shown; ${count(window.total)} in the window.`
  const span = lowerFirst(window.span)
  if (container === undefined) return `${count(shown)} of ${count(window.total)} entries ${span}.`
  return `${rows}, of ${count(window.total)} entries ${span}.`
}
