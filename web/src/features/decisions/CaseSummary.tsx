import type { CaseView } from '@/api/pending/desk'
import { CommandWell } from '@/components/CommandWell'
import { Panel } from '@/components/Panel'
import { RichText } from '@/components/RichText'
import { SeverityTag } from '@/components/Tag'
import { printable } from '@/domain/ids'
import { clock } from '@/domain/time'

const LABEL = 'text-label text-ink-muted uppercase'

/**
 * What the case is about (DecisionDetail:34-53): the entry that opened it, the language model's
 * reading with its references to the evidence, and the route's confidence beside them.
 */
export function CaseSummary({ view }: { view: CaseView }) {
  return (
    <Panel as="section" aria-label="Summary" className="flex flex-wrap gap-[20px] p-[20px]">
      <div className="flex min-w-0 flex-[3_1_420px] flex-col gap-[10px]">
        <div className="flex flex-wrap items-center gap-[10px]">
          <SeverityTag severity={view.severity} size="head" />
          <span className="font-mono text-code-sm text-ink-muted">
            {`opened ${clock(view.openedAt)}, container ${printable(view.container)} on ${printable(view.host)}`}
          </span>
        </div>
        <h2 className="m-0 text-title">{printable(view.title)}</h2>
        <CommandWell>{view.command}</CommandWell>
        <div className="flex flex-col gap-[6px] border-t border-border pt-[12px]">
          <span className={LABEL}>In plain words, from the language model</span>
          <p className="m-0 max-w-[72ch] text-[15px] leading-[22px]">
            <RichText value={view.explanation} refTo="#entries" />
          </p>
          <span className="text-caption text-ink-muted">{printable(view.explanationNote)}</span>
        </div>
      </div>
      <div className="flex flex-[1_1_200px] flex-col gap-[4px] border-l border-border pl-[20px]">
        <span className={LABEL}>Confidence of the route</span>
        <span className="font-mono text-metric">{view.confidence.value.toFixed(2)}</span>
        <span className="text-caption text-ink-muted">{printable(view.confidence.note)}</span>
      </div>
    </Panel>
  )
}
