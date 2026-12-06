import type { ReactNode } from 'react'
import type { components } from '@/api/generated/schema'
import { Panel } from '@/components/Panel'
import { printable } from '@/domain/ids'
import { daySecond } from '@/domain/time'
import { protocolName, words } from './usageWords'

type S = components['schemas']
type Totals = S['ModelUsageTotals']
const integer = new Intl.NumberFormat('en-US', { maximumFractionDigits: 0 })
const dollars = new Intl.NumberFormat('en-US', { style: 'currency', currency: 'USD', minimumFractionDigits: 2, maximumFractionDigits: 6 })
function cost(micros: number, incomplete: boolean) { return dollars.format(micros / 1_000_000) + (incomplete ? ' (partial)' : '') }
function latency(ms: number) { return ms < 1_000 ? integer.format(ms) + ' ms' : (ms / 1_000).toFixed(2) + ' s' }
function average(totals: Totals) { return totals.latency_samples ? latency(totals.duration_ms / totals.latency_samples) : 'Unknown' }
function tokens(count: number, source: S['TokenSource']) { return source === 'unknown' ? 'Unknown' : integer.format(count) + ' ' + printable(source) }
function groupTokens(reported: number, estimated: number, missing: number) {
  const parts = []
  if (reported || (!estimated && !missing)) parts.push(integer.format(reported) + ' reported')
  if (estimated) parts.push(integer.format(estimated) + ' estimated')
  if (missing) parts.push(integer.format(missing) + (missing === 1 ? ' unknown call' : ' unknown calls'))
  return parts.join(' · ')
}

function Table({ name, headers, rows, wide = false }: { name: string; headers: string[]; rows: ReactNode[][]; wide?: boolean }) {
  return <table aria-label={name} className={'w-full border-collapse text-left text-[13px] leading-[18px] ' + (wide ? 'min-w-[890px]' : 'min-w-[440px]')}>
      <thead className="bg-surface-sunken text-label text-ink-muted uppercase">
        <tr>{headers.map((label) => <th key={label} scope="col" className="border-y border-border px-[12px] py-[8px] font-semibold">{label}</th>)}</tr>
      </thead>
      <tbody>{rows.map((cells, i) => <tr key={i}>{cells.map((cell, j) => <td key={j} className="border-b border-border px-[12px] py-[10px] align-top wrap-anywhere">{cell}</td>)}</tr>)}</tbody>
    </table>
}

function Section({ title, note, children }: { title: string; note?: string; children: ReactNode }) {
  return <Panel as="section" scroll label={title} className="min-w-0">
    <div className="flex flex-col gap-[4px] px-[16px] py-[12px]">
      <h2 className="m-0 text-subtitle">{title}</h2>
      {note && <p className="m-0 text-caption text-ink-muted">{note}</p>}
    </div>
    {children}
  </Panel>
}

function TotalsPanel({ totals }: { totals: Totals }) {
  const metrics = [
    ['Calls', integer.format(totals.calls)], ['Failures', integer.format(totals.failures)],
    ['HTTP attempts', integer.format(totals.http_attempts)], ['Retries', integer.format(totals.retries)],
    ['Average latency', average(totals)], ['Estimated cost', cost(totals.estimated_cost_micros, totals.incomplete_cost_calls > 0)],
  ]
  return <Section title="Period totals">
    <dl className="m-0 flex flex-wrap gap-x-[32px] gap-y-[12px] px-[16px] pb-[16px]">
      {metrics.map(([label, value]) => <div key={label} className="flex flex-col gap-[2px]">
        <dt className="text-label text-ink-muted uppercase">{label}</dt><dd className="m-0 font-mono text-code">{value}</dd>
      </div>)}
    </dl>
    <Table name="Token counts" headers={['Tokens', 'Provider-reported', 'Locally estimated', 'Calls with unknown count']} rows={[
      ['Input', integer.format(totals.reported_input_tokens), integer.format(totals.estimated_input_tokens), integer.format(totals.unknown_input_calls)],
      ['Output', integer.format(totals.reported_output_tokens), integer.format(totals.estimated_output_tokens), integer.format(totals.unknown_output_calls)],
    ]} />
  </Section>
}

export function UsageReport({ report }: { report: S['ModelUsageReport'] }) {
  return <>
    <TotalsPanel totals={report.totals} />
    <Section title="Usage by provider, model and operation" note="Totals across the selected period. Costs are local estimates in USD. A partial cost excludes charges with unknown token counts.">
      <Table name="Usage by provider, model and operation" wide headers={['Provider protocol', 'Model', 'Operation', 'Calls', 'Failures', 'Input tokens', 'Output tokens', 'Average latency', 'Est. cost']}
        rows={report.groups.map(({ protocol, model, operation, totals: t }) => [
          protocolName(protocol), printable(model), words(operation), integer.format(t.calls), integer.format(t.failures),
          groupTokens(t.reported_input_tokens, t.estimated_input_tokens, t.unknown_input_calls), groupTokens(t.reported_output_tokens, t.estimated_output_tokens, t.unknown_output_calls),
          average(t), cost(t.estimated_cost_micros, t.incomplete_cost_calls > 0),
        ])} />
    </Section>
    <Section title="Recent calls" note={'Up to 50 calls, newest first. Usage records are retained for ' + integer.format(report.retention_days) + ' days.'}>
      <Table name="Recent calls" wide headers={['Started, UTC', 'Provider / model', 'Operation', 'Outcome', 'HTTP attempts', 'Input tokens', 'Output tokens', 'Latency', 'Est. cost']}
        rows={report.recent.map((call) => [daySecond(call.started_at),
          <><span className="block">{protocolName(call.protocol)}</span><span className="font-mono text-code-sm text-ink-muted">{printable(call.model)}</span></>,
          words(call.operation), <span className={call.outcome === 'success' ? 'text-success' : 'text-warning'}>{words(call.outcome)}</span>,
          integer.format(call.http_attempts), tokens(call.input_tokens, call.input_source), tokens(call.output_tokens, call.output_source), call.duration_known ? latency(call.duration_ms) : 'Unknown', cost(call.estimated_cost_micros, !call.cost_complete),
        ])} />
    </Section>
  </>
}
