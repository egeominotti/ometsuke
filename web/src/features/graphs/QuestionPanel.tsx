import type { QuestionView } from '@/api/pending/graphs'
import { Field, Select, TextArea, TextInput } from '@/components/Field'
import { Panel } from '@/components/Panel'
import { printable } from '@/domain/ids'

const LABEL = 'text-label text-ink-muted uppercase'

/**
 * The judge's list, with the pinned one among the options even when the list does not name it,
 * so the field never shows a judge other than the one the graph uses.
 */
function judgeOptions(q: QuestionView): string[] {
  const judges = q.judges.map(printable)
  const judge = printable(q.judge)
  return judges.includes(judge) ? judges : [...judges, judge]
}

/**
 * The selected question (Graphs:59-86), framed by corner ticks: its proposition, its judge and
 * its thresholds. This panel displays the loaded revision.
 */
export function QuestionPanel({ question, title }: { question: QuestionView; title?: string }) {
  return (
    <Panel as="section" ticks aria-label={title ?? 'Selected question'} className="flex min-w-0 flex-[3_1_480px] flex-col gap-[16px] p-[20px]">
      <div className="flex flex-wrap items-baseline gap-[12px]">
        <h2 className="m-0 grow text-subtitle">{title ?? printable(question.title)}</h2>
        <span className="text-caption text-ink-muted">{printable(question.judgeNote)}</span>
      </div>
      <Field label="Statement the judge evaluates" htmlFor="g-prop">
        <TextArea id="g-prop" rows={2} readOnly value={printable(question.proposition)} />
      </Field>
      <div className="flex flex-wrap gap-[16px]">
        <Field label="Judge" htmlFor="g-judge" className="flex-[1_1_180px]">
          <Select id="g-judge" title="Read-only pinned judge" className="cursor-not-allowed appearance-none pl-[12px] leading-[20px] opacity-100" disabled value={printable(question.judge)}>
            {judgeOptions(question).map((judge, index) => (
              <option key={`${index}:${judge}`} value={judge}>
                {judge}
              </option>
            ))}
          </Select>
        </Field>
        <Field label="No, at or below" htmlFor="g-lo" className="flex-[1_1_140px]">
          <TextInput id="g-lo" mono readOnly title="Read-only threshold" value={printable(question.low)} className="w-full" />
        </Field>
        <Field label="Yes, at or above" htmlFor="g-hi" className="flex-[1_1_140px]">
          <TextInput id="g-hi" mono readOnly title="Read-only threshold" value={printable(question.high)} className="w-full" />
        </Field>
        <div className="flex flex-[2_1_260px] flex-col gap-[4px]">
          <span className={LABEL}>In between</span>
          <span className="flex h-[32px] items-center text-warning">{printable(question.between)}</span>
        </div>
      </div>
    </Panel>
  )
}
