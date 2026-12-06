import { useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { useSearchParams } from 'react-router'
import { code, panel, row, type View } from './review'
import { isPermanentError } from '@/api/enterprise'
import { useClient } from '@/api/provider'
import { OPEN_THE_LINK, messageOf } from '@/api/hooks/loadable'
import { useOperatorAccess } from '@/api/hooks/useOperatorAccess'
import { AppLink } from '@/components/AppLink'
import { Field, Select } from '@/components/Field'
import { PageHeader } from '@/components/PageHeader'
import { Panel } from '@/components/Panel'
import { SectionSeal } from '@/components/SectionSeal'
import { StatePanel } from '@/components/StatePanel'
import { printable } from '@/domain/ids'
import { daySecond } from '@/domain/time'
import { EgressEvidence } from './EgressEvidence'
import { Allowlist } from './Allowlist'
import { ObservationWindow, type Period } from './ObservationWindow'

const sourceDescription = {
  simulated: 'Simulated firewall data. Changes apply only to this demo.',
  demo: 'Simulated firewall records from the bundled demo.',
  replay: 'Recorded data from replay.',
  stored: 'Stored firewall records.',
  live: 'Data from the local host.',
} satisfies Record<NonNullable<View['data_source']>, string>

function Identity({ view }: { view: View }) {
  const { target, status } = view
  if (!target) return null
  const modes: Record<string, string> = { inactive: 'Inactive', observe: 'Observing', trial: 'Trial', enforced: 'Enforced' }
  return <>
    <p className={'m-0 ' + code}>{`${printable(target.key)} · ${printable(target.generation)}`}</p>
    <p className="m-0"><strong>{modes[status.mode] ?? printable(status.mode)}</strong>{` · IPv4 ${status.ipv4 ? 'attached' : 'unverified'} · IPv6 ${status.ipv6 ? 'attached' : 'unverified'}`}</p>
    <p className="m-0 text-ink-muted">{`${view.observed_since ? `Observed since ${daySecond(view.observed_since)} · ` : ''}Coverage ${printable(view.coverage)}`}</p>
    {target.limitation && <p className="m-0 text-warning">{printable(target.limitation)}</p>}
    {status.deadline && <p className="m-0 text-warning">Trial expires {daySecond(status.deadline)}</p>}
    <details>
      <summary className="cursor-pointer">Workload identity and coverage</summary>
      <p className={'my-[8px] ' + code}>Cgroup {printable(target.cgroup)} · Inode {printable(target.inode)} · Boot {printable(target.boot_id)}</p>
      <p className="my-[8px]">New outbound IPv4 and IPv6 TCP connects from sockets in this workload and its descendants. Established connections, inbound traffic, UDP and Unix sockets are outside coverage. Shared proxies appear as the destination.</p>
      {status.revision && <p className={'my-[8px] ' + code}>Effective revision · {printable(status.revision)}</p>}
    </details>
  </>
}

export function EgressPage() {
  const client = useClient()
  const [params, setParams] = useSearchParams()
  const target = params.get('target') || undefined
  const generation = params.get('generation') || undefined
  const at = Date.parse(params.get('at') ?? '')
  const [period, setPeriod] = useState<Period>(60)
  const access = useOperatorAccess()
  const inventory = useQuery({
    queryKey: ['egress', 'inventory'],
    queryFn: ({ signal }) => client.egress.read({}, signal),
    refetchInterval: (q) => (isPermanentError(q.state.error) ? false : 20_000),
  })
  const detail = useQuery({
    enabled: !!target,
    queryKey: ['egress', 'detail', target, generation, period, Number.isFinite(at) ? at : 'live'],
    queryFn: ({ signal }) => {
      const now = Number.isFinite(at) ? new Date(at + 1) : client.now()
      const interval = typeof period === 'number'
        ? { from: new Date(now.getTime() - period * 60_000).toISOString(), until: now.toISOString() }
        : period
      return client.egress.read({ target, generation, ...interval }, signal)
    },
    refetchInterval: (q) => (isPermanentError(q.state.error) ? false : 5_000),
  })
  const query = target ? detail : inventory
  const view = query.data
  const choices = new Map((inventory.data?.targets ?? []).map((item) => [item.key, item]))
  for (const item of view?.targets ?? []) if (!choices.has(item.key)) choices.set(item.key, item)
  const issues = new Set([inventory.data?.discovery_issue, view?.discovery_issue])
  const selected = view?.target
  const historical = !!generation && (selected?.generation !== generation || view?.coverage === 'historical')
  const key = [selected?.key, selected?.generation, view?.revision, view?.status.mode, view?.status.revision, view?.coverage, selected?.enforceable].join('/')
  return <>
    <PageHeader title="Firewall" crumb={{ label: 'Protection mode', to: '/protection' }} seal={<SectionSeal icon="enforce" size={32} />}>
      <AppLink href="/alerts">Alert history</AppLink>
    </PageHeader>
    {query.isPending && <StatePanel state="loading">Reading workload egress</StatePanel>}
    {query.isError && <StatePanel state="error" onRetry={() => void query.refetch()}>{printable(messageOf(query.error))}
      {target && <> · <AppLink href="/protection/egress">Choose another workload</AppLink></>}
    </StatePanel>}
    {view && <>
      <Panel as="section" aria-label="Workload selection and coverage" className={panel}>
        {view.data_source && <div className={row}>
          <span className="text-label text-ink-muted uppercase">Data source</span>
          <strong>{sourceDescription[view.data_source]}</strong>
        </div>}
        <div className={row}>
          <Field htmlFor="eg-workload" label="Workload" className="min-w-[200px] max-w-full">
            <Select id="eg-workload" value={target ?? ''} onChange={(e) => setParams(e.target.value ? { target: e.target.value } : {})}>
              <option value="">Select a workload</option>
              {selected && !choices.has(selected.key) && <option value={selected.key}>{printable(selected.name)} · archived</option>}
              {[...choices.values()].map((item) => <option key={item.key} value={item.key}>{printable(item.name)} · {printable(item.kind)}</option>)}
            </Select>
          </Field>
          <ObservationWindow period={period} preview={view.preview} apply={setPeriod} />
          {Number.isFinite(at) && typeof period === 'number' && <p className="m-0">Window ends at the alert · {daySecond(new Date(at).toISOString())}</p>}
        </div>
        {[...issues].map((issue) => issue && <p key={issue} className="m-0 text-warning" role="status">{printable(issue)}</p>)}
        {target && inventory.isError && <p className="m-0 text-warning">Workload discovery failed. {printable(messageOf(inventory.error))}</p>}
        {selected ? <Identity view={view} /> : <p className="m-0">{view.read_only ? 'Read-only evidence. Host control is unavailable.' : view.targets.length ? 'Select a workload to inspect its identity and TCP destinations.' : 'No eligible workloads found.'}</p>}
      </Panel>
      {selected && <>
        <EgressEvidence view={view} />
        <Allowlist key={key} view={view} refresh={() => query.refetch({ throwOnError: true })}
          writable={!!access.data && !access.isError && !view.read_only && !query.isError && !historical}
          message={historical ? 'Historical alert for a different workload generation. Choose a running workload to make changes.'
            : view.read_only ? 'Read-only evidence. Host control is unavailable.'
            : access.isPending ? 'Checking operator access…'
            : access.isError ? printable(messageOf(access.error))
            : !access.data ? OPEN_THE_LINK : ''} />
      </>}
    </>}
  </>
}
