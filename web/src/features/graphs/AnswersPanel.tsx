import type { AnswersView } from '@/api/pending/graphs'
import { ShareBar } from '@/components/Bars'
import { cx } from '@/components/cx'
import { Panel } from '@/components/Panel'
import { fillTone } from '@/components/tone'
import { count, printable } from '@/domain/ids'

/**
 * How the selected question answered (Graphs:88-100): how many events reached it, the share of
 * each answer as one bar named by `barLabel`, and a legend that counts them, in the API's order.
 */
export function AnswersPanel({ answers }: { answers: AnswersView }) {
  return (
    <Panel as="section" aria-label="How this question answered" className="flex min-w-0 flex-[2_1_340px] flex-col gap-[12px] p-[20px]">
      <h2 className="m-0 text-subtitle">{printable(answers.title)}</h2>
      <p className="m-0 text-ink-muted">{printable(answers.reached)}</p>
      <ShareBar label={printable(answers.barLabel)} parts={answers.parts} />
      <div className="grid grid-cols-[auto_minmax(0,1fr)_auto] items-center gap-x-[12px] gap-y-[6px]">
        {answers.parts.map((part, index) => (
          <Legend key={index} label={part.label} value={part.value} tone={part.tone} />
        ))}
      </div>
      <p className="m-0 text-caption text-ink-muted">{printable(answers.note)}</p>
    </Panel>
  )
}

function Legend({ label, value, tone }: { label: string; value: number; tone: string }) {
  return (
    <>
      <span aria-hidden="true" className={cx('size-[8px]', fillTone(tone))} />
      <span>{printable(label)}</span>
      <span className="font-mono text-[13px]">{count(value)}</span>
    </>
  )
}
