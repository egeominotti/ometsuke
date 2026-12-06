import { useSearchParams } from 'react-router'
import { useAuthIdentity } from '@/api/hooks/useAuthIdentity'
import { OPEN_THE_LINK, messageOf } from '@/api/hooks/loadable'
import { AppLink } from '@/components/AppLink'
import { Button } from '@/components/Button'
import { Field, TextInput } from '@/components/Field'
import { PageHeader } from '@/components/PageHeader'
import { Panel } from '@/components/Panel'
import { SectionSeal } from '@/components/SectionSeal'
import { StatePanel } from '@/components/StatePanel'
import { AssistantAnswer } from './AssistantAnswer'
import { useAssistantQuestion } from './useAssistantQuestion'
import { printable } from '@/domain/ids'
import { selectedAnchors } from './helpRoute'
import { CONTEXTS, sectionFrom } from './context'

type Section = keyof typeof CONTEXTS

function Question({ section, entry, suggest, anchors }: { section: Section; entry?: string; suggest: boolean; anchors: ReturnType<typeof selectedAnchors> }) {
  const context = CONTEXTS[section]
  const auth = useAuthIdentity()
  const { access, pending, question, setQuestion, answer, failure, submit } = useAssistantQuestion({ section, ...anchors, ...(entry && { entry_id: entry }), ...(suggest && { draft_policy: true }) })
  const deniedNotice =
    auth.authenticated && !auth.canOperate
      ? `Asking the AI assistant requires the operator or admin role (current role: ${printable(auth.identity.role)}).`
      : OPEN_THE_LINK
  let crumb = { label: context.title, to: context.path }
  if (section === 'events' && entry) crumb = { label: context.title, to: '/events?entry=' + encodeURIComponent(entry) }
  if (anchors.alert_id) crumb = { label: context.title, to: '/alerts?alert_id=' + encodeURIComponent(anchors.alert_id) }
  if (anchors.signal_id) crumb = { label: 'Threats', to: '/threats' }
  if (anchors.graph_name) {
    const params = new URLSearchParams({ graph: anchors.graph_name })
    if (anchors.graph_step) params.set('step', anchors.graph_step)
    crumb = { label: context.title, to: '/graphs?' + params.toString() }
  }
  return <>
    <PageHeader seal={<SectionSeal icon={context.icon} size={32} />} title={suggest ? 'Policy assistant' : 'Section assistant'} crumb={crumb} />
    <p className="m-0 max-w-[78ch] text-[15px] leading-[22px]">{suggest
      ? 'Ask for a watch policy based on activity recorded on this host. Review its evidence and observation settings before loading it.'
      : 'Ask about the evidence available for this section. The assistant cites the host records used in its answer.'}</p>
    {entry && <p className="m-0 text-caption text-ink-muted">Selected entry · <span className="font-mono wrap-anywhere">{printable(entry)}</span></p>}
    {anchors.alert_id && <p className="m-0 text-caption text-ink-muted">Selected alert · <span className="font-mono wrap-anywhere">{printable(anchors.alert_id)}</span></p>}
    {anchors.signal_id && <p className="m-0 text-caption text-ink-muted">Selected finding · <span className="font-mono">{printable(anchors.signal_id)}</span></p>}
    {anchors.graph_name && <p className="m-0 text-caption text-ink-muted">Selected graph · <span className="font-mono">{printable(anchors.graph_name)}{anchors.graph_step && ' / ' + printable(anchors.graph_step)}</span></p>}
    {access.isPending ? <StatePanel state="loading">Checking operator access</StatePanel>
      : access.isError ? <StatePanel state="error" onRetry={() => void access.refetch()}>{messageOf(access.error)}</StatePanel>
      : !access.data ? <StatePanel state="empty">{deniedNotice}</StatePanel>
      : <Panel as="section" aria-label="Ask the assistant" className="flex max-w-[760px] flex-col gap-[12px] p-[20px]">
        <form onSubmit={(event) => void submit(event)} className="flex flex-col items-start gap-[12px]">
          <Field htmlFor="assist-question" label="Your question" className="w-full">
            <TextInput id="assist-question" aria-describedby="assist-hint" maxLength={500} required placeholder={anchors.signal_id ? 'What evidence supports monitoring the selected finding?' : context.example} value={question} readOnly={pending}
              onChange={(event) => setQuestion(event.currentTarget.value)} />
            <span id="assist-hint" className="text-caption text-ink-muted">{anchors.signal_id ? 'Ask about the selected finding in words. Its recorded target is looked up on this host.' : suggest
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
    {answer && access.data && <AssistantAnswer answer={answer.response} question={answer.question} suggest={suggest} />}
  </>
}

export function AssistantPage() {
  const [query] = useSearchParams()
  const section = sectionFrom(query.get('section'))
  if (!section) return <>
    <PageHeader seal={<SectionSeal icon="watch" size={32} />} title="Section assistant" />
    <StatePanel state="empty">
      <span className="flex flex-col items-start gap-[12px]">
        <span>Open the assistant from a console section to choose its evidence.</span>
        <span className="flex flex-wrap gap-x-[14px] gap-y-[6px]">
          {(Object.entries(CONTEXTS) as [Section, (typeof CONTEXTS)[Section]][]).map(([key, item]) => (
            <AppLink key={key} href={`/assist?section=${encodeURIComponent(key)}`}>
              {item.title}
            </AppLink>
          ))}
        </span>
      </span>
    </StatePanel>
  </>
  const entry = section === 'events' || section === 'tree' ? query.get('entry_id') ?? undefined : undefined
  const suggest = section === 'policies' && query.get('draft') === '1'
  const anchors = selectedAnchors(section, query, suggest)
  return <Question key={JSON.stringify([section, entry, suggest, anchors])} section={section} entry={entry} suggest={suggest} anchors={anchors} />
}
