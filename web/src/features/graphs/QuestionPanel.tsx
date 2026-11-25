import type { QuestionView } from '@/api/pending/graphs'
import { Field, Select, TextArea, TextInput } from '@/components/Field'
import { useNotYet } from '@/components/NotYet'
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
 * its thresholds. The fields show the graph's values and change nothing: editing a graph is
 * requirement J-9, so choosing another judge says it is not available yet.
 */
export function QuestionPanel({ question }: { question: QuestionView }) {
  const notYet = useNotYet()
  return (
    <Panel as="section" ticks aria-label="Selected question" className="flex min-w-0 flex-[3_1_480px] flex-col gap-[16px] p-[20px]">
      <div className="flex flex-wrap items-baseline gap-[12px]">
        <h2 className="m-0 grow text-subtitle">{printable(question.title)}</h2>
        <span className="text-caption text-ink-muted">{printable(question.judgeNote)}</span>
      </div>
      <Field label="The proposition sent with the entries" htmlFor="g-prop">
        <TextArea id="g-prop" rows={2} readOnly value={printable(question.proposition)} />
      </Field>
      <div className="flex flex-wrap gap-[16px]">
        <Field label="Judge" htmlFor="g-judge" className="flex-[1_1_180px]">
          <Select id="g-judge" aria-readonly="true" value={printable(question.judge)} onChange={notYet}>
            {judgeOptions(question).map((judge, index) => (
              <option key={`${index}:${judge}`} value={judge}>
                {judge}
              </option>
            ))}
          </Select>
        </Field>
        <Field label="No, at or below" htmlFor="g-lo" className="flex-[1_1_140px]">
          <TextInput id="g-lo" mono readOnly value={printable(question.low)} className="w-full" />
        </Field>
        <Field label="Yes, at or above" htmlFor="g-hi" className="flex-[1_1_140px]">
          <TextInput id="g-hi" mono readOnly value={printable(question.high)} className="w-full" />
        </Field>
        <div className="flex flex-[2_1_260px] flex-col gap-[4px]">
          <span className={LABEL}>In between</span>
          <span className="flex h-[32px] items-center text-warning">{printable(question.between)}</span>
        </div>
      </div>
    </Panel>
  )
}
