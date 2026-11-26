import { useEffect, useRef, useState, type FormEvent } from 'react'
import { useNavigate, useSearchParams } from 'react-router'
import { ProblemError, type AssistResponse, type AssistSection } from '@/api/client'
import { messageOf } from '@/api/hooks/loadable'
import { useOperatorAccess } from '@/api/hooks/useOperatorAccess'
import { useClient } from '@/api/provider'
import { AppLink } from '@/components/AppLink'
import { Button } from '@/components/Button'
import { Field, TextInput } from '@/components/Field'
import { PageHeader } from '@/components/PageHeader'
import { Panel } from '@/components/Panel'
import { RefMark } from '@/components/RefMark'
import { SectionSeal } from '@/components/SectionSeal'
import { StatePanel } from '@/components/StatePanel'
import { printable } from '@/domain/ids'
import { CONTEXTS, sectionFrom } from './context'

function Answer({ answer, question, suggest }: { answer: AssistResponse; question: string; suggest: boolean }) {
  const heading = useRef<HTMLHeadingElement>(null)
  useEffect(() => { heading.current?.focus() }, [])
  const navigate = useNavigate()
  return <Panel as="section" aria-label="Assistant response" className="flex max-w-[760px] min-w-0 flex-col gap-[16px] p-[20px] wrap-anywhere">
    <div className="flex flex-wrap items-baseline gap-[12px]">
      <h2 ref={heading} tabIndex={-1} className="m-0 grow text-subtitle">Assistant response</h2>
      <span className="font-mono text-code-sm text-ink-muted">{printable(answer.model)}</span>
    </div>
    <p className="m-0 font-semibold">{printable(question)}</p>
    {answer.claims.map((claim, index) => <p key={index} className="m-0">
      <span>{printable(claim.text)}</span>{claim.refs.map((n) => <span key={n}>
        {' '}<AppLink href={'#source-' + String(n)} aria-label={'Source ' + String(n)}><RefMark n={n} /></AppLink>
      </span>)}
    </p>)}
    <section aria-label="Sources" className="flex flex-col gap-[6px] border-t border-border pt-[12px]">
      <h3 className="m-0 text-subtitle">Sources</h3>
      {answer.sources.map((source) => <div key={source.n} id={'source-' + String(source.n)} className="flex items-baseline gap-[8px]">
        <RefMark n={source.n} /><span>{printable(source.label)}</span>
      </div>)}
    </section>
    {suggest && answer.draft && <div><Button variant="outline" onClick={() => {
      void navigate('/policies/load?guide=1', { state: { suggestion: answer.draft } })
    }}>Review policy draft</Button></div>}
  </Panel>
}

function Question({ section, entry, suggest }: { section: AssistSection; entry?: string; suggest: boolean }) {
  const client = useClient()
  const access = useOperatorAccess()
  const busy = useRef(false)
  const [pending, setPending] = useState(false)
  const [question, setQuestion] = useState('')
  const [answer, setAnswer] = useState<{ response: AssistResponse; question: string }>()
  const [failure, setFailure] = useState<{ message: string; configuration: boolean }>()
  const context = CONTEXTS[section]

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (!access.data || busy.current || !question.trim()) return
    busy.current = true
    setPending(true)
    setFailure(undefined)
    setAnswer(undefined)
    try {
      const text = question.trim()
      const response = await client.assist({ section, question: text, ...(entry && { entry_id: entry }), ...(suggest && { draft_policy: true }) })
      setAnswer({ response, question: text })
    } catch (error) {
      if (error instanceof ProblemError && error.problem.status === 403) void access.refetch()
      setFailure({
        message: printable(error instanceof ProblemError && error.problem.detail ? error.problem.detail : messageOf(error)),
        configuration: error instanceof ProblemError && ['not_configured', 'budget_exhausted'].includes(error.problem.code ?? ''),
      })
    } finally {
      busy.current = false
      setPending(false)
    }
  }

  return <>
    <PageHeader seal={<SectionSeal icon={context.icon} size={32} />} title={suggest ? 'Policy assistant' : 'Section assistant'} crumb={{ label: context.title, to: section === 'events' && entry ? '/events?entry=' + encodeURIComponent(entry) : context.path }} />
    <p className="m-0 max-w-[78ch] text-[15px] leading-[22px]">{suggest
      ? 'Ask for a watch policy based on activity recorded on this host. Review its evidence and observation settings before loading it.'
      : 'Ask about the evidence available for this section. The assistant cites the host records used in its answer.'}</p>
    {access.isPending ? <StatePanel state="loading">Checking operator access</StatePanel>
      : access.isError ? <StatePanel state="error" onRetry={() => void access.refetch()}>{messageOf(access.error)}</StatePanel>
      : !access.data ? <StatePanel state="empty">Open the operator link printed by Ometsuke to ask the assistant a question.</StatePanel>
      : <Panel as="section" aria-label="Ask the assistant" className="flex max-w-[760px] flex-col gap-[12px] p-[20px]">
        <form onSubmit={(event) => void submit(event)} className="flex flex-col items-start gap-[12px]">
          <Field htmlFor="assist-question" label="Your question" className="w-full">
            <TextInput id="assist-question" aria-describedby="assist-hint" maxLength={500} required placeholder={context.example} value={question} readOnly={pending}
              onChange={(event) => setQuestion(event.currentTarget.value)} />
            <span id="assist-hint" className="text-caption text-ink-muted">{suggest
              ? 'You can include the absolute path of a recorded file or executable. The path stays on this host.'
              : 'Describe the activity in words. File paths and URLs stay on this host.'}</span>
          </Field>
          <div className="flex flex-wrap items-center gap-[12px]">
            <Button variant="primary" type="submit" disabled={pending || !question.trim()}>Ask assistant</Button>
            {pending && <span role="status">Reading the available evidence…</span>}
          </div>
        </form>
        {failure && <div role="alert" className="flex flex-col items-start gap-[4px]">
          <span className="text-danger">{failure.message}</span>
          {failure.configuration && <AppLink href="/settings/providers">Model provider settings</AppLink>}
        </div>}
      </Panel>}
    {answer && access.data && <Answer answer={answer.response} question={answer.question} suggest={suggest} />}
  </>
}

export function AssistantPage() {
  const [query] = useSearchParams()
  const section = sectionFrom(query.get('section'))
  if (!section) return <StatePanel state="empty">Open the assistant from a console section to choose its evidence.</StatePanel>
  const entry = section === 'events' || section === 'tree' ? query.get('entry_id') ?? undefined : undefined
  const suggest = section === 'policies' && query.get('draft') === '1'
  return <Question key={JSON.stringify([section, entry, suggest])} section={section} entry={entry} suggest={suggest} />
}
