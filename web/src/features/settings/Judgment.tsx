import { AppLink } from '@/components/AppLink'
import type { JudgmentSettings } from '@/api/pending/settings'
import { Meter } from '@/components/Bars'
import { cx } from '@/components/cx'
import { Field, Select, TextInput } from '@/components/Field'
import { Panel } from '@/components/Panel'
import { textTone } from '@/components/tone'
import { printable } from '@/domain/ids'
import { budgetWords } from '@/domain/words'

function Threshold({ id, label, value }: { id: string; label: string; value: string }) {
  return (
    <Field label={label} htmlFor={id} className="flex-[1_1_130px]">
      <TextInput id={id} mono readOnly value={printable(value)} className="w-full" />
    </Field>
  )
}

/**
 * The choice in force; when the settings mark none, or more than one, the field says so instead
 * of picking one. An option's value is its words, as the mockup's options have no value of their own.
 */
function inForce(choices: JudgmentSettings['whenOut']): { value: string; unclear?: string } {
  const marked = choices.filter((choice) => choice.selected)
  if (marked.length === 1) return { value: printable(marked[0]?.label ?? '') }
  return { value: '', unclear: marked.length === 0 ? 'No choice is in force' : 'More than one choice is marked as in force' }
}

/** What happens when the budget runs out (Settings:63-64): the choice in force, read-only. */
function WhenOut({ choices }: { choices: JudgmentSettings['whenOut'] }) {
  const { value, unclear } = inForce(choices)
  return (
    <>
      <label htmlFor="st-cap" className="mt-[6px] text-label text-ink-muted uppercase">
        When the budget runs out
      </label>
      <Select id="st-cap" className="disabled:opacity-100" disabled value={value} title="Change the daily budget and its exhaustion policy in Model providers.">
        {unclear !== undefined && (
          <option value="" disabled>
            {unclear}
          </option>
        )}
        {choices.map((choice, index) => (
          <option key={`${String(index)}:${choice.label}`} value={printable(choice.label)}>
            {printable(choice.label)}
          </option>
        ))}
      </Select>
    </>
  )
}

/**
 * Judgment (Settings:43-67): the default thresholds, and the daily budget with what happens when
 * it runs out. Every control shows the value in force and changes nothing: the thresholds and budget policy are read-only.
 */
export function Judgment({ judgment }: { judgment: JudgmentSettings }) {
  const budget = budgetWords(judgment.budgetPercent)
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
          <span data-tone={budget.tone} className={cx('font-mono text-[13px]', budget.tone !== undefined && textTone(budget.tone))}>
            {budget.used}
          </span>
        </div>
        <Meter percent={judgment.budgetPercent} label={budget.label} />
        <AppLink href="/model-usage" className="self-start">View model usage</AppLink>
        <WhenOut choices={judgment.whenOut} />
        <span className="text-caption text-ink-muted">{printable(judgment.whenOutNote)}</span>
      </div>
    </Panel>
  )
}
