import type { Area } from '../domain/sentence'
import { AppLink } from './AppLink'
import { PageHeader } from './PageHeader'
import { Panel } from './Panel'
import { SectionSeal, type SectionChar } from './SectionSeal'

/** An area with a screen of its own. */
export type Screen = Exclude<Area, 'agent'>

// The words of reference section 5, the only copy of them.
const WORDS: Record<Screen, { heading: string; paragraph: string }> = {
  decisions: {
    heading: 'No cases yet',
    paragraph:
      'Cases are opened by decision graphs, which this release does not run. When it does, each case appears here with its route, its evidence and a place for your seal.',
  },
  graphs: {
    heading: 'No decision graphs yet',
    paragraph: 'This release records and shows events; it does not judge them. Graphs appear here when judging is built.',
  },
  policies: {
    heading: 'No policies to show yet',
    paragraph:
      'This release reads a recorded ledger and is not connected to Tetragon, so it cannot list, load or switch policies. Nothing is enforced from here.',
  },
  health: {
    heading: 'No health readings yet',
    paragraph:
      'Loss by stage and kernel capabilities come from a running Tetragon agent. This release replays a recording, so there is nothing to measure.',
  },
  audit: {
    heading: 'Nothing has been sealed yet',
    paragraph:
      'The audit log records every seal and every change Ometsuke makes. This release changes nothing in the kernel, so there is nothing to record.',
  },
  settings: {
    heading: 'Nothing to set yet',
    paragraph: 'This release is configured by flags when it starts: the listen address, the data directory and the recording to replay.',
  },
}

const LABEL = 'text-label text-ink-muted uppercase'

/**
 * A whole screen whose backend does not exist yet: the page's header, then one panel that says so
 * and points back to the ledger. It renders the page's content, so it sits where the page's content goes.
 */
export function NotAvailable({ area, seal, title }: { area: Screen; seal: SectionChar; title: string }) {
  const { heading, paragraph } = WORDS[area]
  return (
    <>
      <PageHeader seal={<SectionSeal char={seal} size={32} />} title={title} />
      <Panel data-area={area} className="flex flex-col items-start gap-[12px] p-[48px]">
        <span className={LABEL}>Not available yet</span>
        <h2 className="m-0 font-display text-display text-balance">{heading}</h2>
        <p className="m-0 max-w-[56ch] text-[15px] leading-[22px] text-ink-muted">{paragraph}</p>
        <AppLink href="/events" className="text-[13px] leading-5">
          Open the ledger
        </AppLink>
      </Panel>
    </>
  )
}

/** A section of a live screen whose source does not exist yet (reference section 5). */
export function NotAvailableInline({ sentence }: { sentence: string }) {
  return (
    <Panel className="flex flex-col gap-[4px] px-[20px] py-[16px]">
      <span className={LABEL}>Not available yet</span>
      <span className="text-ink-muted">{sentence}</span>
    </Panel>
  )
}
