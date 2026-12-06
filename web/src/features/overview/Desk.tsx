import type { Loadable } from '@/api/hooks/loadable'
import { useDeskRead } from '@/api/hooks/usePending'
import type { DeskCase, DeskOverview } from '@/api/pending/desk'
import { ButtonLink } from '@/components/Button'
import { CommandWell } from '@/components/CommandWell'
import { NotAvailableInline } from '@/components/NotAvailable'
import { Panel } from '@/components/Panel'
import { RouteLine } from '@/components/RouteStep'
import { Seal } from '@/components/Seal'
import { StatePanel } from '@/components/StatePanel'
import { SeverityTag } from '@/components/Tag'
import { InlineRetry } from '@/components/TextButton'
import { printable } from '@/domain/ids'
import { clock } from '@/domain/time'
import { SectionHead } from './SectionHead'

const NOTHING = 'No cases are awaiting review.'

/** What the desk says on the overview; the watch's sentence reads its clause from the same query. */
export function useDeskOverview(): Loadable<DeskOverview> {
  return useDeskRead(['overview'], (c) => c.desk.overview())
}

/** One case waiting for a seal (Main:60-104); the framed one carries the primary action. */
function Case({ item, framed }: { item: DeskCase; framed: boolean }) {
  return (
    <Panel as="article" ticks={framed} className="flex flex-wrap gap-[16px] px-[20px] py-[16px]">
      <div className="flex min-w-0 flex-[1_1_360px] flex-col gap-[10px]">
        <div className="flex flex-wrap items-center gap-[10px]">
          <SeverityTag severity={item.severity} size="head" />
          <span className="font-mono text-code-sm text-ink-muted">{`${clock(item.at)}, ${printable(item.container)}`}</span>
        </div>
        <h3 className="m-0 text-title">{printable(item.title)}</h3>
        <CommandWell>{item.command}</CommandWell>
        <RouteLine
          hops={item.hops.map((hop) => ({ ...hop, text: printable(hop.text), value: hop.value === undefined ? undefined : printable(hop.value) }))}
        />
        <div>
          <ButtonLink variant={framed ? 'primary' : 'outline'} href={item.to}>
            Read the case
          </ButtonLink>
        </div>
      </div>
      <div className="flex flex-[0_0_auto] flex-col items-center justify-center gap-[6px]">
        <Seal verdict="owed" size={64} />
        <span className="text-[10px] leading-[12px] font-semibold tracking-[0.08em] text-ink-muted uppercase">Your decision</span>
      </div>
    </Panel>
  )
}

function Cases({ desk }: { desk: Loadable<DeskOverview> }) {
  if (desk.status === 'loading') return <StatePanel state="loading">Reading the cases</StatePanel>
  if (desk.status === 'unavailable') return <NotAvailableInline why={desk.why} />
  if (desk.status === 'error') {
    return (
      <StatePanel state="error" onRetry={() => desk.retry()}>
        {desk.message}
      </StatePanel>
    )
  }
  if (desk.data.cases.length === 0) return <StatePanel state="empty">{NOTHING}</StatePanel>
  const first = desk.data.cases.findIndex((c) => c.primary)
  return (
    <>
      {desk.data.cases.map((item, index) => (
        <Case key={item.id} item={item} framed={index === first} />
      ))}
      {desk.failure !== undefined && (
        <div role="alert" className="flex flex-wrap items-center gap-[10px] border border-border bg-surface px-[16px] py-[8px] text-caption text-danger">
          <span>{desk.failure.message}</span>
          <InlineRetry onRetry={() => desk.failure?.retry()} />
        </div>
      )}
    </>
  )
}

/** Cases awaiting review (Main:54-105): the cases waiting for a seal, or why there are none to show. */
export function Desk() {
  const desk = useDeskOverview()
  return (
    <section
      aria-label="Cases awaiting review"
      aria-busy={desk.status === 'loading' ? true : undefined}
      className="flex min-w-0 flex-[2_1_560px] flex-col gap-[12px]"
    >
      <SectionHead title="Cases awaiting review" to="/decisions" link="All decisions" />
      <Cases desk={desk} />
    </section>
  )
}
