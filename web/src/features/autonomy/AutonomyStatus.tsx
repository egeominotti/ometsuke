import { useState } from 'react'
import { ApproveTarget } from './ApproveTarget'
import type { components } from '@/api/generated/schema'
import { AppLink } from '@/components/AppLink'
import { Panel } from '@/components/Panel'
import { printable } from '@/domain/ids'
import { policyPath } from '../policies/policyWords'

export type AutonomyView = components['schemas']['AutonomyView']
const headings: Record<AutonomyView['state'], string> = {
  off: 'Autonomous investigation is off', observing: 'Observing the directory', proving: 'Verifying a monitored rule',
  assessing: 'Awaiting the AI assessment', review: 'Executable awaiting approval', enforcing: 'Socket protection is active', paused: 'Autonomous investigation paused', cleanup: 'Cleanup awaiting verification',
}
const stages = { proving: 'Checking monitor evidence', assessing: 'Awaiting AI assessment', review: 'Awaiting operator approval', enforcing: 'Enforcement verified', paused: 'Response paused' }

function Fact({ label, value, to }: { label: string; value: string; to?: string }) {
  if (!value) return null
  return <div className="flex flex-col gap-[4px]">
    <dt className="text-label text-ink-muted uppercase">{label}</dt>
    <dd className="m-0 wrap-anywhere">{to ? <AppLink href={to}>{printable(value)}</AppLink> : printable(value)}</dd>
  </div>
}
const list = 'm-0 flex flex-wrap gap-x-[32px] gap-y-[12px]'

export function AutonomyStatus({ view, reload, current }: { view: AutonomyView; reload: () => Promise<string>; current: boolean }) {
  const [confirmation, setConfirmation] = useState('')
  return <Panel as="section" aria-label="Investigation status" className="flex min-w-0 flex-col items-start gap-[12px] p-[20px]">
    <h2 className="m-0 text-subtitle">{headings[view.state]}</h2>
    {confirmation && <p role="status" className="m-0 text-success">{confirmation}</p>}
    {view.detail && <p className="m-0">{printable(view.detail)}</p>}
    <dl className={list}>
      <Fact label="Agent connection" value={view.agent_connected ? 'Connected' : 'Disconnected'} />
      <Fact label="Executables in use" value={view.targets.length + ' of ' + view.capacity} />
      <Fact label="Delegated directory" value={view.scope} /><Fact label="Operator" value={view.operator} />
      <Fact label="Recorded reason" value={view.reason} />
      <Fact label="Directory observer policy" value={view.observer_policy} to={policyPath(view.observer_policy)} />
      {!view.targets.length && <><Fact label="Monitor policy" value={view.monitor_policy} to={policyPath(view.monitor_policy)} />
        <Fact label="Enforcement policy" value={view.enforcement_policy} to={policyPath(view.enforcement_policy)} /></>}
    </dl>
    {view.saturated && <p role="status" className="m-0 text-warning">The delegation has reached its executable limit. Additional paths cannot receive protection while all slots are in use.</p>}
    {view.targets.map((target) => <section key={target.target} aria-label={'Executable ' + printable(target.target)}
      className="box-border flex w-full min-w-0 flex-col gap-[10px] border-t border-border pt-[12px]">
      <h3 className="m-0 font-mono text-code font-semibold wrap-anywhere">{printable(target.target)}</h3>
      {target.detail && <p className="m-0">{printable(target.detail)}</p>}
      <dl className={list}>
        <Fact label="Stage" value={stages[target.state]} /><Fact label="Assessment model" value={target.model} />
        <Fact label="Withheld in monitor mode" value={String(target.withheld)} /><Fact label="Connections blocked" value={String(target.blocked)} />
        <Fact label="Monitor policy" value={target.monitor_policy} to={policyPath(target.monitor_policy)} />
        <Fact label="Enforcement policy" value={target.enforcement_policy} to={policyPath(target.enforcement_policy)} />
      </dl>
      {target.state === 'review' && current && view.state !== 'paused' && view.state !== 'cleanup' && view.state !== 'off' &&
        <ApproveTarget view={view} path={target.target} reload={reload} onApproved={setConfirmation} />}
    </section>)}
  </Panel>
}
