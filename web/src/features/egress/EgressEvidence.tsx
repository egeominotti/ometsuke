import { useId, useState } from 'react'
import { Panel } from '@/components/Panel'
import { count, printable } from '@/domain/ids'
import { daySecond } from '@/domain/time'
import { code, panel, row, type View } from './review'

const verdicts: Record<string, string> = {
  observed: 'Observed', allowed: 'Allowed by policy', outside: 'Would deny', denied: 'Denied by policy', unknown: 'Unknown',
}

function Destination({ destination }: { destination: View['destinations'][number] }) {
  const [open, setOpen] = useState(false)
  const id = useId()
  const d = destination
  return <div className="border-t border-border pt-[8px]">
    <button type="button" aria-expanded={open} aria-controls={id} onClick={() => setOpen(!open)}
      className="cursor-pointer border-0 bg-transparent p-0 [font-family:inherit] text-body text-link underline">
      {`${printable(d.address)} · TCP ${String(d.port)}`}
    </button>
    <p className="m-0 text-ink-muted">{`${count(d.count)} ${d.count === 1 ? 'attempt' : 'attempts'} · ${daySecond(d.first)} – ${daySecond(d.last)}`}</p>
    <div id={id} hidden={!open}>
      <ul className="my-[8px] pl-[20px]">{d.attempts.map((a, i) => <li key={i}>
        <time dateTime={a.at}>{daySecond(a.at)}</time> · <strong>{verdicts[a.verdict] ?? printable(a.verdict)}</strong> · {count(a.count)} recorded
        {a.revision && <> · <span className={code}>{printable(a.revision)}</span></>}
      </li>)}</ul>
      {!d.attempts.length && <p className="m-0">No retained samples for this destination.</p>}
    </div>
  </div>
}

export function EgressEvidence({ view }: { view: View }) {
  const p = view.preview
  return <Panel as="section" aria-label="Historical TCP evidence" className={panel}>
    <h2 className="m-0 text-subtitle">Allowlist preview</h2>
    <p className={'m-0 ' + code}>{`${daySecond(p.from)} – ${daySecond(p.until)} · ${printable(view.policy_revision) || 'No saved revision'}`}</p>
    <div className={row}><strong>{`${count(p.allowed)} allowed`}</strong><strong>{`${count(p.outside)} outside policy`}</strong><strong>{`${count(p.unknown)} unknown`}</strong></div>
    <p className="m-0 text-ink-muted">{`Reported drops in window ${count(p.lost)} · Records evicted from this generation ${count(p.evicted)}`}</p>
    {p.insufficient && <p className="m-0 text-warning">Insufficient history for this preview.</p>}
    {p.gaps && <p className="m-0 text-warning">Coverage gaps in this interval. The number of missing attempts is unknown.</p>}
    <h2 className="m-0 text-subtitle">Observed destinations</h2>
    <p className="m-0">Each record describes an outbound TCP connect attempt. Success and transferred bytes are unknown.</p>
    {view.destinations.map((d) => <Destination key={d.address + '/' + String(d.port)} destination={d} />)}
    {!view.destinations.length && <p className="m-0">No destination evidence in this window.</p>}
  </Panel>
}
