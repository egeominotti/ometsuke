import { useEffect, useRef } from 'react'
import { useNavigate } from 'react-router'
import type { AssistResponse } from '@/api/client'
import { AppLink } from '@/components/AppLink'
import { Button } from '@/components/Button'
import { Panel } from '@/components/Panel'
import { RefMark } from '@/components/RefMark'
import { printable } from '@/domain/ids'

export function AssistantAnswer({ answer, question, suggest, prefix = 'source-', focus = true }: { answer: AssistResponse; question: string; suggest?: boolean; prefix?: string; focus?: boolean }) {
  const heading = useRef<HTMLHeadingElement>(null)
  useEffect(() => { if (focus) heading.current?.focus() }, [focus])
  const navigate = useNavigate()
  return <Panel as="section" aria-label="Assistant response" className="flex max-w-[760px] min-w-0 flex-col gap-[16px] p-[20px] wrap-anywhere">
    <div className="flex flex-wrap items-baseline gap-[12px]">
      <h2 ref={heading} tabIndex={-1} className="m-0 grow text-subtitle">Assistant response</h2>
      <span className="font-mono text-code-sm text-ink-muted">{printable(answer.model)}</span>
    </div>
    <p className="m-0 font-semibold">{printable(question)}</p>
    {answer.claims.map((claim, index) => <p key={index} className="m-0">
      <span>{printable(claim.text)}</span>{claim.refs.map((n) => <span key={n}>
        {' '}<AppLink href={'#' + prefix + String(n)} aria-label={'Source ' + String(n)}><RefMark n={n} /></AppLink>
      </span>)}
    </p>)}
    <section aria-label="Sources" className="flex flex-col gap-[6px] border-t border-border pt-[12px]">
      <h3 className="m-0 text-subtitle">Sources</h3>
      {answer.sources.map((source) => <div key={source.n} id={prefix + String(source.n)} className="flex items-baseline gap-[8px]">
        <RefMark n={source.n} /><span>{printable(source.label)}</span>
      </div>)}
    </section>
    {suggest && answer.draft && <div><Button variant="outline" onClick={() => {
      void navigate('/policies/load?guide=1', { state: { suggestion: answer.draft } })
    }}>Review policy draft</Button></div>}
  </Panel>
}
