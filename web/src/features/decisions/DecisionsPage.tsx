import { useDeskRead } from '@/api/hooks/usePending'
import type { DecisionsView } from '@/api/pending/desk'
import { AppLink } from '@/components/AppLink'
import { PageHeader } from '@/components/PageHeader'
import { PageStates } from '@/components/PageStates'
import { Panel } from '@/components/Panel'
import { RichText } from '@/components/RichText'
import { SectionSeal } from '@/components/SectionSeal'
import { VerdictMark } from '@/components/VerdictMark'
import { SealedTable } from './SealedTable'
import { WaitingCase } from './WaitingCase'

const TITLE = 'Decisions'
const NOTHING_WAITING = 'No cases are awaiting review'

function Header() {
  return <PageHeader seal={<SectionSeal icon="decision" size={32} />} title={TITLE}><AppLink href="/threats">Threat signals</AppLink></PageHeader>
}

function Waiting({ view }: { view: DecisionsView }) {
  return (
    <section aria-label="Waiting" className="flex flex-col gap-[12px]">
      <h2 className="m-0 text-subtitle">Awaiting review</h2>
      {view.waiting.length === 0 ? (
        <Panel className="p-[48px]">
          <p className="m-0 font-display text-display text-balance">{NOTHING_WAITING}</p>
        </Panel>
      ) : (
        view.waiting.map((item) => <WaitingCase key={item.id} item={item} />)
      )}
    </section>
  )
}

function Sealed({ view }: { view: DecisionsView }) {
  return (
    <section aria-label="Sealed" className="flex min-w-0 flex-col gap-[12px]">
      <div className="flex flex-wrap items-baseline gap-[12px]">
        <h2 className="m-0 grow text-subtitle">Decisions recorded in the last 7 days</h2>
        <AppLink href="/audit" className="text-[13px] leading-5">
          Full audit log
        </AppLink>
      </div>
      <SealedTable sealed={view.sealed} />
      <p className="m-0 text-caption text-ink-muted">
        <VerdictMark verdict="approved" /> approved, <VerdictMark verdict="rejected" /> rejected. The audit log records the operator’s decision and reason.
      </p>
    </section>
  )
}

/** Decisions (Decisions:25-81): the cases waiting for a seal and the ones sealed in the last 7 days. */
export function DecisionsPage() {
  const view = useDeskRead(['list'], (c) => c.desk.list())
  return (
    <PageStates view={view} area="decisions" seal="decision" title={TITLE} header={<Header />} reading="Reading the cases">
      {(data) => (
        <>
          <Header />
          <p className="m-0 max-w-[78ch] text-[15px] leading-[22px]">
            <RichText value={data.summary} />
          </p>
          <Waiting view={data} />
          <Sealed view={data} />
        </>
      )}
    </PageStates>
  )
}
