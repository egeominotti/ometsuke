import { printable } from '../domain/ids'
import type { Area, Why } from '../domain/sentence'
import { AppLink } from './AppLink'
import { PageHeader } from './PageHeader'
import { Panel } from './Panel'
import { SectionSeal, type SectionIcon } from './SectionSeal'

/** An area with a screen of its own. */
export type Screen = Exclude<Area, 'agent'>

const LABEL = 'text-label text-ink-muted uppercase'
const NOT_CONFIGURED = 'Not configured'

/**
 * A whole screen whose source is not configured (contract section 2): the page's header, then one
 * panel with the server's heading and what to set, and a way back to the ledger. It renders the
 * page's content, so it sits where the page's content goes.
 */
export function NotAvailable({ area, why, seal, title }: { area: Screen; why: Why; seal: SectionIcon; title: string }) {
  return (
    <>
      <PageHeader seal={<SectionSeal icon={seal} size={32} />} title={title} />
      <Panel data-area={area} className="flex flex-col items-start gap-[12px] p-[48px]">
        <span className={LABEL}>{NOT_CONFIGURED}</span>
        <h2 className="m-0 font-display text-display text-balance">{printable(why.heading)}</h2>
        {why.text === '' ? null : <p className="m-0 max-w-[56ch] text-[15px] leading-[22px] text-ink-muted">{printable(why.text)}</p>}
        <AppLink href="/events" className="text-[13px] leading-5">
          Open the ledger
        </AppLink>
      </Panel>
    </>
  )
}

/** A section of a live screen whose source is not configured: the label and the server's heading. */
export function NotAvailableInline({ why }: { why: Why }) {
  return (
    <Panel className="flex flex-col gap-[4px] px-[20px] py-[16px]">
      <span className={LABEL}>{NOT_CONFIGURED}</span>
      <span className="text-ink-muted">{`${printable(why.heading)}.`}</span>
    </Panel>
  )
}
