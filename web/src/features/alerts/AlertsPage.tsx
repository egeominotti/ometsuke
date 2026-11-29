import { useSearchParams } from 'react-router'
import { useHelpSelection } from '@/features/assistant/helpSelection'
import { Button } from '@/components/Button'
import type { components } from '@/api/generated/schema'
import { usePending } from '@/api/hooks/usePending'
import { AppLink } from '@/components/AppLink'
import { PageHeader } from '@/components/PageHeader'
import { Panel } from '@/components/Panel'
import { SectionSeal } from '@/components/SectionSeal'
import { StatePanel } from '@/components/StatePanel'
import { SeverityTag } from '@/components/Tag'
import { count, printable } from '@/domain/ids'
import { daySecond } from '@/domain/time'
import { NAMES } from './ChannelFields'
import { DeliverySettings } from './DeliverySettings'
import { EmailReview } from './EmailReview'
import { UncertainEmails } from './UncertainEmails'

type AlertRecord = components['schemas']['AlertRecord']
const DELIVERY = {
  pending: 'Pending',
  delivered: 'Delivered',
  failed: 'Failed',
  disabled: 'Disabled',
  uncertain: 'Uncertain',
} satisfies Record<components['schemas']['AlertChannelReceipt']['state'], string>

function AlertEntry({
  record,
  email,
  selected,
  review,
}: {
  record: AlertRecord
  email?: components['schemas']['AlertChannelSettings']
  selected: boolean
  review: () => void
}) {
  const deliveries = record.deliveries?.length
    ? record.deliveries.filter(
        (item) =>
          item.channel === 'webhook' ||
          item.channel === 'email' ||
          item.channel === 'telegram' ||
          item.state !== 'disabled' ||
          item.attempts > 0,
      )
    : [
        {
          channel: 'webhook' as const,
          state: record.delivery_state,
          attempts: record.attempts,
        },
      ]
  const uncertain = record.deliveries?.find((item) => item.channel === 'email' && item.state === 'uncertain')
  return (
    <Panel as="article" ticks={selected} aria-label={printable(record.title)} className="flex flex-col items-start gap-[12px] p-[20px]">
      <div className="flex flex-wrap items-center gap-[12px]">
        <SeverityTag severity={record.severity} />
        <h3 className="m-0 text-subtitle wrap-anywhere">{printable(record.title)}</h3>
      </div>
      <div className="flex flex-wrap items-baseline gap-[12px]">
        <span className="text-label text-ink-muted uppercase">Observed</span>
        <time dateTime={record.observed_at} className="font-mono text-code-sm">
          {daySecond(record.observed_at)}
        </time>
        <span className="text-label text-ink-muted uppercase">Delivery</span>
        {deliveries.map((item) => (
          <span key={item.channel}>
            {`${NAMES[item.channel]} · ${DELIVERY[item.state]} · ${count(item.attempts)} ${item.attempts === 1 ? 'attempt' : 'attempts'}`}
          </span>
        ))}
      </div>
      <Button variant="outline" aria-expanded={selected} onClick={review}>
        {selected ? 'Hide evidence' : 'Review evidence'}
      </Button>
      {selected && (
        <>
          {uncertain?.message_id && email && (
            <EmailReview key={uncertain.attempts + '/' + email.revision} id={record.id} receipt={uncertain} settings={email} />
          )}
          {record.egress && (
            <div className="flex max-w-full flex-wrap items-baseline gap-[12px]">
              <span className="text-label text-ink-muted uppercase">Workload evidence</span>
              <span className="wrap-anywhere">
                {printable(record.egress.address)} · TCP {record.egress.port} · {count(record.egress.count)} attempts · Latest{' '}
                {daySecond(record.egress.last)}
              </span>
              <AppLink
                href={
                  '/protection/egress?' +
                  new URLSearchParams({
                    target: record.egress.key,
                    generation: record.egress.generation,
                    at: record.egress.last,
                  }).toString()
                }
              >
                Review workload egress
              </AppLink>
            </div>
          )}
          {record.evidence_ids.length > 0 && (
            <div className="flex max-w-full flex-wrap items-baseline gap-[12px]">
              <span className="text-label text-ink-muted uppercase">Ledger evidence</span>
              {record.evidence_ids.map((id) => (
                <AppLink key={id} className="wrap-anywhere" href={'/events?entry=' + encodeURIComponent(id)}>
                  {printable(id)}
                </AppLink>
              ))}
            </div>
          )}
          <AppLink href={'/assist?section=alerts&alert_id=' + encodeURIComponent(record.id)}>Explain this alert</AppLink>
        </>
      )}
    </Panel>
  )
}

export function AlertsPage() {
  const view = usePending(['alerts'], (client) => client.alerts.read(), true, 5_000)
  const [params, setParams] = useSearchParams()
  const selected = view.status === 'ready' ? view.data.alerts.find((record) => record.id === params.get('alert_id'))?.id : undefined
  const email = view.status === 'ready' ? view.data.channels?.find((item) => item.channel === 'email') : undefined
  useHelpSelection({ alert_id: selected })
  return (
    <>
      <PageHeader title="Alert" seal={<SectionSeal icon="watch" size={32} />} />
      {view.status === 'loading' && <StatePanel state="loading">Reading alerts</StatePanel>}
      {view.status === 'unavailable' && <StatePanel state="empty">{view.why.text}</StatePanel>}
      {view.status === 'error' && (
        <StatePanel state="error" onRetry={() => view.retry()}>
          {view.message}
        </StatePanel>
      )}
      {view.status === 'ready' && (
        <>
          {view.failure && (
            <StatePanel state="error" onRetry={() => view.failure?.retry()}>
              {view.failure.message}
            </StatePanel>
          )}
          <DeliverySettings view={view.data} />
          {view.data.has_uncertain_email && email && <UncertainEmails settings={email} />}
          <h2 className="m-0 text-subtitle">Recent alerts</h2>
          {view.data.alerts.length === 0 && (
            <Panel className="flex flex-col items-start gap-[12px] p-[20px]">
              <p className="m-0">No alerts recorded</p>
              <AppLink href="/events">Open the ledger</AppLink>
            </Panel>
          )}
          {view.data.alerts.map((record) => (
            <AlertEntry
              key={record.id}
              record={record}
              email={email}
              selected={record.id === selected}
              review={() => setParams(record.id === selected ? {} : { alert_id: record.id }, { preventScrollReset: true })}
            />
          ))}
        </>
      )}
    </>
  )
}
