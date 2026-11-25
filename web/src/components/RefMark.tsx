import { AppLink } from './AppLink'

const BOX =
  'inline-block min-w-[16px] border border-border-strong px-[3px] py-0 text-center font-mono text-[11px] leading-[14px]'

/** The numbered box that points an explanation at an entry: a link with a target (DecisionDetail:44), plain without (:116). */
export function RefMark({ n, to }: { n: number; to?: string }) {
  if (to === undefined) return <span className={BOX}>{n}</span>
  return (
    <AppLink href={to} className={`${BOX} text-ink no-underline`}>
      {n}
    </AppLink>
  )
}
