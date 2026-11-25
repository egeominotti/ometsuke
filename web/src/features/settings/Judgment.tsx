import type { JudgmentSettings } from '@/api/pending/settings'
import { Meter } from '@/components/Bars'
import { Field, Select, TextInput } from '@/components/Field'
import { useNotYet } from '@/components/NotYet'
import { Panel } from '@/components/Panel'
import { printable } from '@/domain/ids'

function Threshold({ id, label, value }: { id: string; label: string; value: string }) {
  return (
    <Field label={label} htmlFor={id} className="flex-[1_1_130px]">
      <TextInput id={id} mono readOnly value={printable(value)} className="w-full" />
    </Field>
  )
}

/**
 * Judgment (Settings:43-67): the default thresholds, and the daily budget with what happens when
 * it runs out. Every control shows the value in force and changes nothing: the thresholds are
 * read-only and choosing another way to stop says it is not available yet.
 */
export function Judgment({ judgment }: { judgment: JudgmentSettings }) {
  const notYet = useNotYet()
  const used = String(judgment.budgetPercent)
  const choices = judgment.whenOut.map(printable)
  return (
    <Panel as="section" aria-label="Judgment" className="flex min-w-0 flex-[1_1_400px] flex-col gap-[14px] p-[20px]">
      <h2 className="m-0 text-subtitle">Judgment</h2>
      <div className="flex flex-wrap gap-[16px]">
        <Threshold id="st-lo" label="No, at or below" value={judgment.low} />
        <Threshold id="st-hi" label="Yes, at or above" value={judgment.high} />
        <Threshold id="st-cut" label="Route needed to propose a cut" value={judgment.cut} />
      </div>
      <p className="m-0 text-caption text-ink-muted">{printable(judgment.note)}</p>
      <div className="flex flex-col gap-[6px] border-t border-border pt-[14px]">
        <div className="flex items-baseline gap-[12px]">
          <span className="grow font-semibold">Judgment budget for today</span>
          <span className="font-mono text-[13px]">{`${used}% used`}</span>
        </div>
        <Meter percent={judgment.budgetPercent} label={`${used} percent of the daily budget used`} />
        <label htmlFor="st-cap" className="mt-[6px] text-label text-ink-muted uppercase">
          When the budget runs out
        </label>
        <Select id="st-cap" aria-readonly="true" value={choices[0] ?? ''} onChange={notYet}>
          {choices.map((choice, index) => (
            <option key={`${index}:${choice}`} value={choice}>
              {choice}
            </option>
          ))}
        </Select>
        <span className="text-caption text-ink-muted">{printable(judgment.whenOutNote)}</span>
      </div>
    </Panel>
  )
}
