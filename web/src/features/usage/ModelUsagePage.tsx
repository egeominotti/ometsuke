import { useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import type { UsageFilter } from '@/api/client'
import { toLoadable } from '@/api/hooks/loadable'
import { useClient } from '@/api/provider'
import { Button, ButtonLink } from '@/components/Button'
import { Field, Select, TextInput } from '@/components/Field'
import { PageHeader } from '@/components/PageHeader'
import { SectionSeal } from '@/components/SectionSeal'
import { StatePanel } from '@/components/StatePanel'
import { InlineRetry } from '@/components/TextButton'
import { useHelpSelection } from '../assistant/helpSelection'
import { UsageFilters } from './UsageFilters'
import { UsageReport } from './UsageReport'

interface Dates { from: string; to: string }
const day = 86_400_000
function period(now: Date, days: number): Dates {
  return { from: new Date(now.getTime() - (days - 1) * day).toISOString().slice(0, 10), to: now.toISOString().slice(0, 10) }
}

export function ModelUsagePage() {
  const client = useClient()
  const [range, setRange] = useState('7')
  const [active, setActive] = useState(() => period(client.now(), 7))
  const [custom, setCustom] = useState(active)
  const [filters, setFilters] = useState<UsageFilter>({})
  const filtered = Object.keys(filters).length > 0
  const span = (Date.parse(custom.to) - Date.parse(custom.from)) / day + 1
  const validDates = span >= 1 && span <= 90
  useHelpSelection({ usage_from: active.from, usage_to: active.to })
  const periodUsage = useQuery({ queryKey: ['model-usage', active], queryFn: () => client.modelUsage(active.from, active.to) })
  const filterUsage = useQuery({ queryKey: ['model-usage', active, filters], queryFn: () => client.modelUsage(active.from, active.to, filters), enabled: filtered })
  const view = toLoadable(filtered ? filterUsage : periodUsage)
  function changeRange(value: string) {
    setRange(value)
    if (value === 'custom') setCustom(active)
    else setActive(period(client.now(), Number(value)))
  }
  return <>
    <PageHeader seal={<SectionSeal icon="settings" size={32} />} title="Model usage">
      <ButtonLink variant="outline" href="/settings/providers">Model providers</ButtonLink>
    </PageHeader>
    <p className="m-0 max-w-[80ch] text-[15px] leading-[22px]">Review provider calls, token counts and estimated spending for language models and decision judges.</p>
    <div className="flex flex-wrap items-end gap-[16px]">
      <Field label="Date range" htmlFor="usage-period">
        <Select id="usage-period" value={range} onChange={(event) => changeRange(event.target.value)}>
          <option value="1">Today</option><option value="7">Last 7 days</option><option value="30">Last 30 days</option><option value="90">Last 90 days</option><option value="custom">Custom dates</option>
        </Select>
      </Field>
      {range === 'custom' && <>
        <Field label="From, UTC" htmlFor="usage-from"><TextInput type="date" id="usage-from" value={custom.from} onChange={(event) => setCustom({ ...custom, from: event.target.value })} /></Field>
        <Field label="Through, UTC" htmlFor="usage-to"><TextInput type="date" id="usage-to" value={custom.to} onChange={(event) => setCustom({ ...custom, to: event.target.value })} /></Field>
        <Button variant="outline" disabled={!validDates} onClick={() => setActive(custom)}>Apply dates</Button>
        {!validDates && <p role="status" className="m-0 text-warning">Choose an inclusive range of 1 to 90 days.</p>}
      </>}
      <UsageFilters groups={periodUsage.data?.groups ?? []} filters={filters} change={setFilters} />
      <span className="pb-[6px] font-mono text-code-sm text-ink-muted">{active.from} – {active.to} UTC</span>
    </div>
    {view.status === 'loading' && <StatePanel state="loading">Reading model usage</StatePanel>}
    {view.status === 'error' && <StatePanel state="error" onRetry={() => view.retry()}>{view.message}</StatePanel>}
    {view.status === 'ready' && (
      <>
        {view.failure !== undefined && (
          <div role="alert" className="flex flex-wrap items-center gap-[12px] border border-danger bg-surface px-[14px] py-[8px] text-caption text-danger">
            <span>{view.failure.message}</span>
            <InlineRetry onRetry={() => view.failure?.retry()} />
          </div>
        )}
        {view.data.totals.calls ? (
          <UsageReport report={view.data} />
        ) : (
          <StatePanel state="empty">
            {filtered ? (
              <span className="flex flex-col items-start gap-[10px]">
                <span>No provider calls matched these filters in this period.</span>
                <Button variant="outline" size={28} onClick={() => setFilters({})}>
                  Clear filters
                </Button>
              </span>
            ) : (
              'No provider calls were recorded in this period.'
            )}
          </StatePanel>
        )}
      </>
    )}
  </>
}
