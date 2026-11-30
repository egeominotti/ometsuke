import { AppLink } from '@/components/AppLink'
import { useAuthIdentity } from '@/api/hooks/useAuthIdentity'
import { OPERATOR_ACCESS, useOperatorAccess } from '@/api/hooks/useOperatorAccess'
import { useQuery, useQueryClient } from '@tanstack/react-query'
import { useRef, useState, type FormEvent } from 'react'
import { ProblemError } from '@/api/client'
import { OPEN_THE_LINK, messageOf, toLoadable } from '@/api/hooks/loadable'
import type { ProviderSettings, ProviderUpdate } from '@/api/pending/settings'
import { useClient } from '@/api/provider'
import { Button } from '@/components/Button'
import { Field, Select, TextInput } from '@/components/Field'
import { PageHeader } from '@/components/PageHeader'
import { SectionSeal } from '@/components/SectionSeal'
import { PageStates } from '@/components/PageStates'
import { printable } from '@/domain/ids'
import { Credential, Endpoint, Group, LanguageModel, type KeyChoice, type Model, type Service } from './ProviderFields'

const TITLE = 'Model providers'
const PROVIDERS = ['pending', 'settings', 'providers'] as const
const SERVICES: Service[] = ['llm', 'jev', 'liquid']
const STALE = 'Another operator changed these settings. Reload the saved configuration before editing again.'
const KEEP: Record<Service, KeyChoice> = { llm: 'keep', jev: 'keep', liquid: 'keep' }

function draftOf(config: ProviderSettings): ProviderUpdate {
  const { provider, base_url, model, format } = config.llm
  return {
    revision: config.revision,
    llm: { provider, base_url, model, format },
    jev: { base_url: config.jev.base_url },
    liquid: { base_url: config.liquid.base_url },
    judge: config.judge,
    budget_usd: config.budget_usd,
    when_out: config.when_out,
  }
}

function Editor({ initial, editable, adminNotice }: { initial: ProviderSettings; editable: boolean; adminNotice?: string }) {
  const client = useClient()
  const cache = useQueryClient()
  const [editing, setEditing] = useState<{ base: ProviderSettings; draft: ProviderUpdate }>()
  const base = editing?.base ?? initial
  const draft = editing?.draft ?? draftOf(initial)
  const [choices, setChoices] = useState(KEEP)
  const [busy, setBusy] = useState(false)
  const [saved, setSaved] = useState(false)
  const [error, setError] = useState('')
  const [rejectedRevision, setRejectedRevision] = useState(false)
  const inFlight = useRef(false)

  function update(next: ProviderUpdate) {
    setSaved(false)
    setEditing({ base, draft: next })
  }
  function changeModel(next: Model) {
    if (next.base_url !== draft.llm.base_url || next.provider !== draft.llm.provider) {
      setChoices({ ...choices, llm: 'keep' })
    }
    update({ ...draft, llm: next })
  }
  const changed = (service: Service) =>
    draft[service].base_url !== base[service].base_url || (service === 'llm' && draft.llm.provider !== base.llm.provider)
  const needsKey = SERVICES.some(
    (service) =>
      (service !== 'llm' || draft.llm.provider !== 'off') && base[service].has_key && changed(service) && choices[service] === 'keep',
  )
  const dirty =
    SERVICES.some((service) => changed(service) || choices[service] !== 'keep') ||
    draft.llm.model !== base.llm.model ||
    draft.llm.format !== base.llm.format ||
    draft.judge !== base.judge ||
    draft.budget_usd !== base.budget_usd ||
    draft.when_out !== base.when_out

  // Once all local edits are undone the form can follow the server again.
  if (editing && !dirty) setEditing(undefined)
  const conflict = rejectedRevision || (dirty && initial.revision !== base.revision)
  const problem = conflict ? STALE : error

  function accept(current: ProviderSettings) {
    void cache.cancelQueries({ queryKey: PROVIDERS }, { revert: false })
    cache.setQueryData(PROVIDERS, current)
    setEditing(undefined)
    setChoices(KEEP)
    setRejectedRevision(false)
    setError('')
  }
  async function reload() {
    if (inFlight.current) return
    inFlight.current = true
    setBusy(true)
    try {
      accept(await client.settings.providers())
      setSaved(false)
    } catch (cause) {
      setError(messageOf(cause))
    } finally {
      inFlight.current = false
      setBusy(false)
    }
  }
  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (inFlight.current || !editable || !dirty || needsKey || conflict) return
    const fields = new FormData(event.currentTarget)
    const keyFor = (service: Service): { key?: string } => {
      if (choices[service] === 'keep') return {}
      const value = fields.get(service + '-key')
      return { key: choices[service] === 'replace' && typeof value === 'string' ? value : '' }
    }
    inFlight.current = true
    setBusy(true)
    setError('')
    try {
      // A credential lives only in its password input and this request. Mutation caches would retain its variables.
      const current = await client.settings.saveProviders({
        ...draft,
        llm: { ...draft.llm, ...keyFor('llm') },
        jev: { ...draft.jev, ...keyFor('jev') },
        liquid: { ...draft.liquid, ...keyFor('liquid') },
      })
      accept(current)
      setSaved(true)
      for (const queryKey of [['pending', 'settings', 'read'], ['pending', 'graphs'], ['pending', 'desk'], ['instruments']]) {
        void cache.invalidateQueries({ queryKey })
      }
    } catch (cause) {
      const stale = cause instanceof ProblemError && cause.problem.status === 409
      setRejectedRevision(stale)
      if (cause instanceof ProblemError && cause.problem.status === 403) void cache.invalidateQueries({ queryKey: OPERATOR_ACCESS })
      setError(
        cause instanceof ProblemError && cause.problem.status === 400 && cause.problem.detail
          ? printable(cause.problem.detail)
          : messageOf(cause),
      )
    } finally {
      inFlight.current = false
      setBusy(false)
    }
  }
  const credential = (service: Service) => (
    <Credential
      service={service}
      url={draft[service].base_url}
      configured={base[service].has_key}
      changed={changed(service)}
      choice={choices[service]}
      choose={(choice) => {
        setChoices({ ...choices, [service]: choice })
        update(draft)
      }}
    />
  )

  return (
    <form onSubmit={(event) => void submit(event)} className="flex max-w-[960px] flex-col items-start gap-[16px]">
      {!editable && <p className="m-0 text-ink-muted">{adminNotice ?? OPEN_THE_LINK}</p>}
      <fieldset disabled={!editable || busy} className="m-0 flex w-full min-w-0 flex-col gap-[16px] border-0 p-0">
        <legend className="sr-only">Model provider configuration</legend>
        <LanguageModel model={draft.llm} change={changeModel} credential={credential('llm')} editable={editable} />
        <Group
          title="Decision judges"
          note="The judge estimates a probability for a graph question. Each graph revision pins its judge and model version. Configure an API key before selecting a judge."
        >
          <Field label="Selected judge" htmlFor="active-judge">
            <Select
              id="active-judge"
              value={draft.judge}
              onChange={(event) => update({ ...draft, judge: event.target.value as ProviderUpdate['judge'] })}
            >
              <option value="none">Off</option>
              <option value="jev">jev (TypeSafe)</option>
              <option value="liquid">Liquid AI d1-ultra</option>
            </Select>
          </Field>
          {(['jev', 'liquid'] as const).map((service) => (
            <div key={service} className="grid gap-[12px] border-t border-border pt-[14px]">
              <Endpoint
                service={service}
                url={draft[service].base_url}
                setURL={(base_url) => {
                  setChoices({ ...choices, [service]: 'keep' })
                  update({ ...draft, [service]: { base_url } })
                }}
              />
              {credential(service)}
            </div>
          ))}
        </Group>
        <Group
          title="Daily budget"
          note="Set the daily spending limit and choose how Ometsuke handles events when the judgment budget runs out."
        >
          <div className="flex flex-wrap gap-[12px]">
            <Field label="Daily limit (USD)" htmlFor="daily-limit" className="min-w-0 flex-[1_1_180px]">
              <TextInput
                id="daily-limit"
                mono
                inputMode="decimal"
                required
                pattern="[0-9]+(\.[0-9]{1,2})?"
                value={draft.budget_usd}
                onChange={(event) => update({ ...draft, budget_usd: event.currentTarget.value })}
              />
            </Field>
            <Field label="When the budget runs out" htmlFor="budget-policy" className="min-w-0 flex-[2_1_280px]">
              <Select
                id="budget-policy"
                value={draft.when_out}
                onChange={(event) => update({ ...draft, when_out: event.target.value as ProviderUpdate['when_out'] })}
              >
                <option value="person">Send uncertain events for review</option>
                <option value="record">Record events only</option>
              </Select>
            </Field>
          </div>
          <AppLink href="/model-usage" className="self-start">
            View model usage
          </AppLink>
        </Group>
      </fieldset>
      {problem && (
        <p role="alert" className="m-0 text-danger">
          {problem}
        </p>
      )}
      {saved && (
        <p role="status" className="m-0 text-success">
          Model settings saved.
        </p>
      )}
      {editable && (
        <div className="flex flex-wrap gap-[12px]">
          <Button type="submit" variant="primary" disabled={busy || !dirty || needsKey || conflict}>
            {busy ? 'Working…' : 'Save settings'}
          </Button>
          {(dirty || conflict) && (
            <Button variant="outline" disabled={busy} onClick={() => void reload()}>
              {conflict ? 'Reload saved settings' : 'Discard changes'}
            </Button>
          )}
        </div>
      )}
    </form>
  )
}

export function ProvidersPage() {
  const client = useClient()
  const auth = useAuthIdentity()
  const view = toLoadable(useQuery({ queryKey: PROVIDERS, queryFn: () => client.settings.providers(), refetchOnWindowFocus: true }))
  const { data: operatorAccess = false } = useOperatorAccess()
  const editable = operatorAccess && auth.canAdmin
  const adminNotice =
    auth.authenticated && !auth.canAdmin
      ? `Editing model provider settings requires the admin role (current role: ${auth.identity.role}).`
      : undefined
  const header = (
    <PageHeader seal={<SectionSeal icon="settings" size={32} />} title={TITLE} crumb={{ label: 'Settings', to: '/settings' }} />
  )
  return (
    <PageStates title={TITLE} area="settings" seal="settings" view={view} header={header} reading="Reading model settings">
      {(config) => (
        <>
          {header}
          <Editor key={String(editable)} initial={config} editable={editable} adminNotice={adminNotice} />
        </>
      )}
    </PageStates>
  )
}
