import { usePending } from '@/api/hooks/usePending'
import type { DecisionsView } from '@/api/pending/desk'
import { AppLink } from '@/components/AppLink'
import { NotAvailable } from '@/components/NotAvailable'
import { PageHeader } from '@/components/PageHeader'
import { Panel } from '@/components/Panel'
import { RichText } from '@/components/RichText'
import { SectionSeal } from '@/components/SectionSeal'
import { StatePanel } from '@/components/StatePanel'
import { SealedTable } from './SealedTable'
import { WaitingCase } from './WaitingCase'

const TITLE = 'Decisions'
const NOTHING_WAITING = 'Nothing is waiting for your seal'

function Header() {
  return <PageHeader seal={<SectionSeal char="判" size={32} />} title={TITLE} />
}

function Waiting({ view }: { view: DecisionsView }) {
  return (
    <section aria-label="Waiting" className="flex flex-col gap-[12px]">
      <h2 className="m-0 text-subtitle">Waiting</h2>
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
        <h2 className="m-0 grow text-subtitle">Sealed in the last 7 days</h2>
        <AppLink href="/audit" className="text-[13px] leading-5">
          Full audit log
        </AppLink>
      </div>
      <SealedTable sealed={view.sealed} />
      <p className="m-0 text-caption text-ink-muted">
        <span lang="ja">可</span> approved, <span lang="ja">否</span> rejected. A filled seal means the action was carried out.
      </p>
    </section>
  )
}

/** Decisions (Decisions:25-81): the cases waiting for a seal and the ones sealed in the last 7 days. */
export function DecisionsPage() {
  const view = usePending(['desk', 'list'], (c) => c.desk.list())
  if (view.status === 'unavailable') return <NotAvailable area="decisions" seal="判" title={TITLE} />
  if (view.status === 'loading') {
    return (
      <>
        <Header />
        <StatePanel state="loading">Reading the cases</StatePanel>
      </>
    )
  }
  if (view.status === 'error') {
    return (
      <>
        <Header />
        <StatePanel state="error" onRetry={() => view.retry()}>
          {view.message}
        </StatePanel>
      </>
    )
  }
  return (
    <>
      <Header />
      <p className="m-0 max-w-[78ch] text-[15px] leading-[22px]">
        <RichText value={view.data.summary} />
      </p>
      <Waiting view={view.data} />
      <Sealed view={view.data} />
    </>
  )
}
