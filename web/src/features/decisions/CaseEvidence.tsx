import { useQueryClient } from '@tanstack/react-query'
import { useEffect, useRef, useState } from 'react'
import { messageOf } from '@/api/hooks/loadable'
import type { CaseAnswer, CaseView, EvidenceRow } from '@/api/pending/desk'
import { useClient } from '@/api/provider'
import { Button } from '@/components/Button'
import { TextInput } from '@/components/Field'
import { Panel } from '@/components/Panel'
import { Rail } from '@/components/Rail'
import { RefMark } from '@/components/RefMark'
import { RichText } from '@/components/RichText'
import { StatePanel } from '@/components/StatePanel'
import { textTone } from '@/components/tone'
import { printable } from '@/domain/ids'
import { severityLook } from '@/domain/severity'
import { clock } from '@/domain/time'

// Every class is written whole so Tailwind finds it (DecisionDetail:115).
const GRID = 'grid grid-cols-[22px_116px_16px_56px_minmax(0,1fr)_60px] gap-x-[12px] gap-y-0'
const SMALL_MONO = 'font-mono text-code-sm'

function Row({ entry }: { entry: EvidenceRow }) {
  if (entry.at === undefined || entry.kind === undefined || entry.pid === undefined || entry.severity === undefined) {
    return (
      <div role="row" className={`${GRID} min-h-[32px] items-center px-[16px]`}>
        <div role="cell"><RefMark n={entry.n} /></div>
        <div role="cell" aria-colspan={5} className="col-span-5 text-ink-muted">{printable(entry.text)}</div>
      </div>
    )
  }
  return (
    <div role="row" className={`${GRID} min-h-[32px] items-center px-[16px]`}>
      <div role="cell">
        <RefMark n={entry.n} />
      </div>
      <div role="cell" className={`${SMALL_MONO} text-ink-muted`}>
        {clock(entry.at)}
      </div>
      <Rail role="cell" tone={severityLook(entry.severity).tone} />
      <div role="cell" className={`${SMALL_MONO} text-ink-muted`}>
        {printable(entry.kind)}
      </div>
      <div role="cell" className="overflow-hidden font-mono text-code text-ellipsis whitespace-nowrap">
        {printable(entry.text)}
      </div>
      <div role="cell" className={SMALL_MONO}>
        {String(entry.pid)}
      </div>
    </div>
  )
}

function Answer({ item }: { item: CaseAnswer }) {
  return (
    <div className="flex flex-col gap-[4px] border-t border-border pt-[10px]">
      <span className="font-semibold">{printable(item.question)}</span>
      <span>
        <RichText value={item.answer} />
      </span>
    </div>
  )
}

const answerKey = (item: CaseAnswer): string => JSON.stringify([item.question, item.answer])

interface PendingAnswer {
  item: CaseAnswer
  key: string
  seenBefore: number
}

/**
 * The question field (DecisionDetail:127-138): a question to the language model about the case,
 * the answers so far above its note. The model only reads the ledger; it cannot act.
 */
function Ask({ view }: { view: CaseView }) {
  const client = useClient()
  const queryClient = useQueryClient()
  const field = useRef<HTMLInputElement>(null)
  const [question, setQuestion] = useState(view.ask.draft)
  const [asked, setAsked] = useState<PendingAnswer[]>([])
  const [busy, setBusy] = useState(false)
  const [failure, setFailure] = useState<string | undefined>(undefined)
  // The state is read one render late; the ref stops a second press within the same moment.
  const asking = useRef(false)
  const serverAnswers = useRef(view.ask.answers)
  useEffect(() => {
    serverAnswers.current = view.ask.answers
  })

  const ask = () => {
    const text = question.trim()
    if (text === '') {
      field.current?.focus()
      return
    }
    if (asking.current) return
    asking.current = true
    setBusy(true)
    setFailure(undefined)
    const done = () => {
      asking.current = false
      setBusy(false)
    }
    client.desk.ask(view.id, text).then(
      (answer) => {
        // The question now stands above its answer; the field is ready for the next one.
        const key = answerKey(answer)
        const seenBefore = serverAnswers.current.filter((a) => answerKey(a) === key).length
        setAsked((list) => [...list, { item: answer, key, seenBefore }])
        setQuestion('')
        void queryClient.invalidateQueries({ queryKey: ['pending', 'desk', 'case', view.id] })
        done()
      },
      (error: unknown) => {
        setFailure(messageOf(error))
        done()
      },
    )
  }

  const counts = new Map<string, number>()
  for (const item of view.ask.answers) {
    const key = answerKey(item)
    counts.set(key, (counts.get(key) ?? 0) + 1)
  }
  const extra: CaseAnswer[] = []
  const matched = new Map<string, number>()
  for (const entry of asked) {
    const used = matched.get(entry.key) ?? 0
    const serverCount = counts.get(entry.key) ?? 0
    if (serverCount > entry.seenBefore + used) {
      matched.set(entry.key, used + 1)
      continue
    }
    extra.push(entry.item)
  }

  return (
    <Panel aria-busy={busy ? true : undefined} className="flex flex-col gap-[10px] px-[20px] py-[16px]">
      <label htmlFor="case-ask" className="text-label text-ink-muted uppercase">
        Ask the language model about this case
      </label>
      <div className="flex flex-wrap gap-[8px]">
        <TextInput
          ref={field}
          id="case-ask"
          value={question}
          onChange={(event) => setQuestion(event.target.value)}
          onKeyDown={(event) => {
            // Enter while an input method composes a word confirms the word, not the question.
            if (event.key === 'Enter' && !event.nativeEvent.isComposing) ask()
          }}
          className="flex-[1_1_280px]"
        />
        {/* While the question is on its way the button keeps the focus but does nothing (aria-disabled). */}
        <Button variant="outline" strong aria-disabled={busy ? true : undefined} onClick={ask}>
          Ask
        </Button>
      </div>
      {/* The answers are read out as they arrive. The list takes the panel's gap; empty, it takes
          it back (-10px), so the note keeps its place. */}
      <div aria-live="polite" className="flex flex-col gap-[10px] empty:-mt-[10px]">
        {[...view.ask.answers, ...extra].map((item, index) => (
          <Answer key={index} item={item} />
        ))}
      </div>
      {failure !== undefined && (
        <p role="alert" className="m-0 text-danger">
          {failure}
        </p>
      )}
      <span className="text-caption text-ink-muted">{printable(view.ask.note)}</span>
    </Panel>
  )
}

/**
 * The entries the case rests on (DecisionDetail:107-139), numbered as the explanation's references
 * are, and the question field. The section is `#entries`, where every reference points.
 */
export function CaseEvidence({ view }: { view: CaseView }) {
  return (
    <section id="entries" aria-label="Evidence" className="flex min-w-0 flex-[3_1_480px] flex-col gap-[12px]">
      <div className="flex flex-wrap items-baseline gap-[12px]">
        <h2 className="m-0 grow text-subtitle">Supporting ledger entries</h2>
        <span className={`${textTone(view.backing.tone)} text-[13px] leading-5 font-semibold`}>{printable(view.backing.text)}</span>
      </div>
      {view.evidence.length === 0 ? (
        <StatePanel state="empty">No supporting ledger entries were recorded for this case.</StatePanel>
      ) : (
        <Panel scroll label="Table of the evidence">
          <div role="table" aria-label="Evidence" className="min-w-[560px]">
            {view.evidence.map((entry) => (
              <Row key={entry.n} entry={entry} />
            ))}
          </div>
        </Panel>
      )}
      <p className="m-0 text-caption text-ink-muted">{printable(view.evidenceNote)}</p>
      <Ask view={view} />
    </section>
  )
}
