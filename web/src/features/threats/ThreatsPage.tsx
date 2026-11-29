import { usePending } from '@/api/hooks/usePending'
import type { components } from '@/api/generated/schema'
import { AppLink } from '@/components/AppLink'
import { ButtonLink } from '@/components/Button'
import { PageHeader } from '@/components/PageHeader'
import { Panel } from '@/components/Panel'
import { SectionSeal } from '@/components/SectionSeal'
import { StatePanel } from '@/components/StatePanel'
import { count, printable } from '@/domain/ids'
import { daySecond } from '@/domain/time'

type Signal = components['schemas']['ThreatSignal']

function Finding({ signal }: { signal: Signal }) {
  const id = encodeURIComponent(signal.id)
  return <Panel as="section" aria-label={printable(signal.title) + ' — ' + printable(signal.id)} className="flex flex-col gap-[12px] p-[20px]">
    <div className="flex flex-wrap items-baseline justify-between gap-[12px]">
      <h2 className="m-0 text-subtitle">{printable(signal.title)}</h2>
      <time dateTime={signal.observed_at} className="font-mono text-code-sm text-ink-muted">{daySecond(signal.observed_at)}</time>
    </div>
    <p className="m-0 max-w-[85ch]">{printable(signal.detail)}</p>
    <div><span className="text-label text-ink-muted uppercase">Observed target</span>
      <p className="m-0 font-mono text-code wrap-anywhere">{printable(signal.target)}</p></div>
    <div className="flex flex-wrap items-baseline gap-[12px]">
      <span className="text-label text-ink-muted uppercase">Ledger evidence</span>
      {signal.evidence.map((e) => <AppLink key={e.entry_id} href={'/events?entry=' + encodeURIComponent(e.entry_id)}>{printable(e.label)}</AppLink>)}
    </div>
    <div className="flex flex-wrap items-center gap-[16px] border-t border-border pt-[12px]">
      <AppLink href={'/assist?section=threats&signal_id=' + id}>Explain with AI</AppLink>
      {signal.response_policy && <AppLink href={'/policies/load?signal=' + id}>Review response policy</AppLink>}
      <AppLink href={'/assist?section=policies&draft=1&signal_id=' + id}>Draft a watch policy</AppLink>
    </div>
  </Panel>
}

export function ThreatsPage() {
  const view = usePending(['threats'], (c) => c.threats(), true, 5_000)
  return <>
    <PageHeader seal={<SectionSeal icon="decision" size={32} />} title="Threat signals">
      <ButtonLink variant="outline" href="/protection">Protection mode</ButtonLink>
    </PageHeader>
    <p className="m-0 max-w-[82ch] text-[15px] leading-[22px]">Review temporary executables, subsequent TCP connection attempts and observed access to protected account files. Open the ledger evidence to investigate a finding.</p>
    {view.status === 'loading' && <StatePanel state="loading">Reading threat signals</StatePanel>}
    {view.status === 'error' && <StatePanel state="error" onRetry={() => view.retry()}>{view.message}</StatePanel>}
    {view.status === 'unavailable' && <StatePanel state="empty">{view.why.text}</StatePanel>}
    {view.status === 'ready' && <>
      {view.failure && <StatePanel state="error" onRetry={() => view.failure?.retry()}>{view.failure.message}</StatePanel>}
      <p className="m-0 text-caption text-ink-muted">{'Reviewed ' + count(view.data.scanned) + ' recent ledger entries (window limit ' + count(view.data.window) + '). Showing ' + count(view.data.signals.length) + ' of ' + count(view.data.total) + ' signals.'}</p>
      {view.data.signals.length === 0 && <Panel className="flex flex-col items-start gap-[12px] p-[24px]">
        <h2 className="m-0 text-subtitle">No matching signals in this sample</h2>
        <p className="m-0 max-w-[74ch]">Other activity may appear in the ledger. Check the collection status and review individual events for context.</p>
        <AppLink href="/events">Open the ledger</AppLink>
      </Panel>}
      {view.data.signals.map((signal) => <Finding key={signal.id} signal={signal} />)}
    </>}
  </>
}
