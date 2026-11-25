import { useId } from 'react'
import type { PolicyView } from '@/api/pending/policies'
import { Panel } from '@/components/Panel'
import { StepMark } from '@/components/StepMark'
import { fillTone } from '@/components/tone'
import { printable } from '@/domain/ids'
import { dayMinute } from '@/domain/time'

const LIST = 'm-0 flex list-none flex-col p-0'

/** The proof a policy owes before it may enforce (PolicyDetail:76-87), in the API's order. */
function Proof({ proof }: { proof: PolicyView['proof'] }) {
  return (
    <Panel as="section" aria-label="Proof" className="flex flex-col gap-[12px] p-[20px]">
      <h2 className="m-0 text-subtitle">Proof before enforcing</h2>
      <ul className={`${LIST} gap-[12px]`}>
        {proof.map((step, index) => (
          <li key={index} className="flex items-start gap-[12px]">
            <StepMark done={step.done} />
            <div className="flex min-w-0 grow flex-col">
              {/* The box shows whether the step is done; this says it. */}
              <span className="sr-only">{step.done ? 'Done: ' : 'Not done: '}</span>
              <span className="font-semibold">{printable(step.step)}</span>
              <span className="text-caption text-ink-muted">{printable(step.note)}</span>
            </div>
          </li>
        ))}
      </ul>
    </Panel>
  )
}

/** The hooks of the policy and what each covers (PolicyDetail:89-101). */
function Hooks({ hooks, memory }: { hooks: PolicyView['hooks']; memory: string }) {
  return (
    <Panel as="section" aria-label="Hooks" className="flex flex-col gap-[10px] p-[20px]">
      <div className="flex items-baseline gap-[12px]">
        <h2 className="m-0 grow text-subtitle">Hooks in the kernel</h2>
        <span className="font-mono text-code-sm text-ink-muted">{printable(memory)}</span>
      </div>
      <ul className={`${LIST} gap-[10px]`}>
        {hooks.map((hook, index) => (
          <li key={index} className="flex items-center gap-[10px]">
            <span aria-hidden="true" className={`size-[7px] ${fillTone(hook.tone)}`} />
            <span className="min-w-0 grow font-mono text-code wrap-anywhere">{printable(hook.name)}</span>
            {/* The square shows whether the hook is in the kernel; this says it. */}
            <span className="sr-only">{hook.attached ? 'attached' : 'not attached'}</span>
            <span className="text-caption text-ink-muted">{printable(hook.covers)}</span>
          </li>
        ))}
      </ul>
    </Panel>
  )
}

/** What the policy would have stopped while it watched (PolicyDetail:103-112), newest first as sent. */
function WouldHave({ would }: { would: PolicyView['would'] }) {
  const title = useId()
  return (
    <Panel as="section" aria-labelledby={title} className="flex flex-col gap-[10px] p-[20px]">
      <h2 id={title} className="m-0 text-subtitle">
        {printable(would.title)}
      </h2>
      <ul className={`${LIST} gap-[10px]`}>
        {would.rows.map((row, index) => (
          <li key={index} className="grid grid-cols-[96px_minmax(0,1fr)] items-baseline gap-x-[12px] gap-y-0">
            <time dateTime={row.at} className="font-mono text-code-sm text-ink-muted">
              {printable(dayMinute(row.at, false))}
            </time>
            <span className="font-mono text-code wrap-anywhere">{printable(row.command)}</span>
          </li>
        ))}
      </ul>
      {would.warning !== undefined && <p className="m-0 text-warning">{printable(would.warning)}</p>}
    </Panel>
  )
}

/** The column beside the text: the proof, the hooks and what the policy would have done. */
export function PolicyProof({ view }: { view: PolicyView }) {
  return (
    <div className="flex min-w-0 flex-[2_1_360px] flex-col gap-[16px]">
      <Proof proof={view.proof} />
      <Hooks hooks={view.hooks} memory={view.memory} />
      <WouldHave would={view.would} />
    </div>
  )
}
