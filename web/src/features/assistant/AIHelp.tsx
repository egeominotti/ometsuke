import { useEffect, useId, useRef, useState } from 'react'
import { useLocation } from 'react-router'
import { useAuthIdentity } from '@/api/hooks/useAuthIdentity'
import { OPEN_THE_LINK, messageOf } from '@/api/hooks/loadable'
import { AppLink } from '@/components/AppLink'
import { Button } from '@/components/Button'
import { Field, TextArea } from '@/components/Field'
import { printable } from '@/domain/ids'
import { AssistantAnswer } from './AssistantAnswer'
import { HELP, type GuideKey } from '@/domain/helpGuides'
import { helpRoute, type HelpRequest } from './helpRoute'
import { useSelectedHelpRecords } from './helpSelection'
import { useAssistantQuestion } from './useAssistantQuestion'

interface ContentProps { id: string; guide: GuideKey; request: HelpRequest; close: () => void }

function HelpPanel({ id, guide, request, close }: ContentProps) {
  const heading = useRef<HTMLHeadingElement>(null)
  const input = useRef<HTMLTextAreaElement>(null)
  const text = HELP[guide]
  const auth = useAuthIdentity()
  const { access, pending, question, setQuestion, answer, failure, submit } = useAssistantQuestion(request)
  const deniedNotice =
    auth.authenticated && !auth.canOperate
      ? `Asking the AI assistant requires the operator or admin role (current role: ${printable(auth.identity.role)}).`
      : OPEN_THE_LINK
  useEffect(() => { heading.current?.focus({ preventScroll: true }) }, [])
  return <div id={id} role="dialog" aria-labelledby={id + '-title'}
    className="fixed right-[16px] bottom-[16px] z-30 box-border flex max-h-[min(75dvh,720px)] w-[400px] max-w-[calc(100vw-32px)] flex-col gap-[16px] overflow-auto overscroll-contain border border-border-strong bg-surface p-[20px] font-sans text-body text-ink shadow-overlay">
    <div className="flex items-center justify-between gap-[12px]">
      <h2 tabIndex={-1} ref={heading} id={id + '-title'} className="m-0 text-title">AI help</h2>
      <Button size={28} variant="outline" onClick={close}>Close help</Button>
    </div>
    <div className="flex flex-col gap-[4px]">
      <p className="m-0 text-label text-ink-muted uppercase">{text.title}</p>
      <h3 className="m-0 text-subtitle">Page guide</h3>
      <p className="m-0">{text.guide}</p>
    </div>
    {access.isPending ? <p role="status" className="m-0">Checking operator access…</p>
      : access.isError ? <div role="alert"><p className="m-0">{messageOf(access.error)}</p><Button variant="outline" size={28} onClick={() => void access.refetch()}>Try again</Button></div>
      : !access.data ? <p className="m-0">{deniedNotice}</p>
      : <form onSubmit={(event) => void submit(event)} className="flex min-w-0 flex-col items-start gap-[12px]">
        <div className="flex flex-col items-start gap-[6px]">
          <h3 className="m-0 text-subtitle">Suggested questions</h3>
          {text.prompts.map((prompt) => <button key={prompt} type="button"
            className="cursor-pointer border-0 bg-transparent p-0 text-left text-link underline [font:inherit]"
            disabled={pending} onClick={() => { setQuestion(prompt); input.current?.focus() }}>{prompt}</button>)}
        </div>
        <Field htmlFor={id + '-question'} label="Ask a question" className="w-full">
          <TextArea ref={input} id={id + '-question'} rows={2} maxLength={500} required readOnly={pending}
            value={question} onChange={(event) => setQuestion(event.currentTarget.value)} />
        </Field>
        <Button type="submit" variant="primary" disabled={pending || !question.trim()}>Ask AI</Button>
        {pending && <span role="status">Reading the available evidence…</span>}
      </form>}
    {failure && <p role="alert" className="m-0 text-danger">{failure.message}</p>}
    <span aria-live="polite" className="sr-only">{answer && 'Assistant response ready.'}</span>
    {access.data && answer && <AssistantAnswer answer={answer.response} question={answer.question} prefix={id + '-source-'} focus={false} />}
    <AppLink href="/settings/providers" target="_blank" rel="noopener noreferrer" className="self-start">Model provider settings<span className="sr-only"> (opens in a new tab)</span></AppLink>
  </div>
}

function RouteHelp({ id, firstRun, close }: { id: string; firstRun?: boolean; close: () => void }) {
  const { pathname, search } = useLocation()
  const route = helpRoute(pathname, new URLSearchParams(search), firstRun)
  const selected = useSelectedHelpRecords()
  const request = { ...route.request }
  if (request.topic === 'model-usage' && selected.usage_from && selected.usage_to) {
    request.usage_from = selected.usage_from
    request.usage_to = selected.usage_to
  }
  if (request.section === 'alerts' && selected.alert_id) request.alert_id = selected.alert_id
  if (request.section === 'tree' && selected.entry_id) request.entry_id = selected.entry_id
  if (request.section === 'graphs' && selected.graph_name) {
    request.graph_name = selected.graph_name
    if (selected.graph_step) request.graph_step = selected.graph_step
  }
  if (request.section === 'threats' && selected.signal_id) request.signal_id = selected.signal_id
  // Key by page/resource rather than transient record selection so moving across rows or steps keeps drafts and focus.
  const panelKey = JSON.stringify([route.guide, route.request.case_id ?? '', route.request.policy_name ?? ''])
  return <HelpPanel key={panelKey} id={id} guide={route.guide} request={request} close={close} />
}

export function AIHelp({ firstRun }: { firstRun?: boolean }) {
  const [open, setOpen] = useState(false)
  const trigger = useRef<HTMLButtonElement>(null)
  const id = useId()
  function close() {
    setOpen(false)
  }
  useEffect(() => {
    if (!open) return
    const button = trigger.current
    function escape(event: KeyboardEvent) {
      if (event.key !== 'Escape' || event.isComposing || event.defaultPrevented) return
      if (document.querySelector('[role="dialog"][aria-modal="true"]') !== null) return
      event.preventDefault()
      close()
    }
    document.addEventListener('keydown', escape, true)
    return () => {
      document.removeEventListener('keydown', escape, true)
      // Restore focus after the panel closes and any pending navigation effects have run.
      button?.focus({ preventScroll: true })
    }
  }, [open])
  return <>
    <button ref={trigger} type="button" aria-haspopup="dialog" aria-expanded={open} aria-controls={open ? id : undefined}
      className="box-border h-[28px] shrink-0 cursor-pointer rounded-sm border border-border-strong bg-transparent px-[10px] py-0 text-[13px] leading-5 text-ink [font-family:inherit]"
      onClick={() => setOpen(!open)}>AI help</button>
    {open && <RouteHelp id={id} firstRun={firstRun} close={close} />}
  </>
}
