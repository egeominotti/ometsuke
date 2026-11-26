export const VERDICT_MARKS = { approved: '✓', rejected: '×' } as const
export type HumanVerdict = keyof typeof VERDICT_MARKS

/** A mark next to its written meaning, in a button or table legend. */
export function VerdictMark({ verdict, className }: { verdict: HumanVerdict; className?: string }) {
  return <span aria-hidden="true" data-mark={verdict} className={className}>{VERDICT_MARKS[verdict]}</span>
}
