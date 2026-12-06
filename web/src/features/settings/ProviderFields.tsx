import type { ReactNode } from 'react'
import { Button } from '@/components/Button'
import { Field, Select, TextInput } from '@/components/Field'
import { Panel } from '@/components/Panel'
import type { ProviderSettings } from '@/api/pending/settings'

export type Service = 'llm' | 'jev' | 'liquid'
export type KeyChoice = 'keep' | 'replace' | 'clear'
export type Model = Omit<ProviderSettings['llm'], 'has_key'>

const PROTOCOLS = [
  ['off', 'Off'], ['anthropic', 'Anthropic Messages'], ['openai-chat', 'OpenAI Chat Completions'],
  ['openai-responses', 'OpenAI Responses'], ['gemini', 'Gemini'], ['ollama', 'Ollama'],
] as const

export function Group({ title, note, children }: { title: string; note: string; children: ReactNode }) {
  return (
    <Panel as="section" aria-label={title} className="flex min-w-0 flex-col gap-[16px] p-[20px]">
      <div className="flex flex-col gap-[4px]">
        <h2 className="m-0 text-subtitle">{title}</h2>
        <p className="m-0 max-w-[78ch] text-caption text-ink-muted">{note}</p>
      </div>
      {children}
    </Panel>
  )
}

const serviceNames: Record<Service, string> = { llm: 'Language model', jev: 'jev', liquid: 'Liquid AI' }

export function Endpoint({ service, url, setURL, required = true }: {
  service: Service; url: string; setURL: (url: string) => void; required?: boolean
}) {
  return (
    <Field htmlFor={service + '-base'} label={serviceNames[service] + ' endpoint'}>
      <TextInput id={service + '-base'} mono type="url" value={url} required={required} disabled={!required}
        onChange={(event) => setURL(event.currentTarget.value)} autoComplete="off" spellCheck={false} />
    </Field>
  )
}

function safeHostname(url: string): string | undefined {
  try {
    return new URL(url).hostname
  } catch {
    return undefined
  }
}

export function Credential({ service, url, configured, changed, choice, choose }: {
  service: Service; url: string; configured: boolean; changed: boolean; choice: KeyChoice; choose: (value: KeyChoice) => void
}) {
  const host = safeHostname(url)
  const localModel = service === 'llm' && (host === 'localhost' || host === '[::1]' || /^127(?:\.\d{1,3}){3}$/.test(host ?? ''))
  const label = serviceNames[service]
  const needsKey = configured && changed && choice === 'keep'
  return (
    <div className="flex flex-wrap items-start gap-[12px]">
      <Field htmlFor={service + '-credential'} label={label + ' credential'} className="min-w-0 flex-[1_1_240px]">
        <Select id={service + '-credential'} value={choice} aria-describedby={needsKey ? service + '-explain' : undefined}
          onChange={(event) => choose(event.target.value as KeyChoice)}>
          <option value="keep" disabled={configured && changed}>{configured ? 'Keep configured key' : 'No key configured'}</option>
          <option value="replace">{configured ? 'Replace key' : 'Add key'}</option>
          <option value="clear">{localModel ? 'Use without a key' : 'Clear key'}</option>
        </Select>
        {needsKey && <span id={service + '-explain'} className="text-caption text-warning">
          {localModel ? 'The destination changed. Enter a key for the local endpoint or use it without a key.'
            : 'The destination changed. Enter a key for this endpoint or explicitly clear the configured key.'}
        </span>}
      </Field>
      {choice === 'replace' && (
        <Field htmlFor={service + '-new-key'} label={'New ' + (service === 'llm' ? 'language model' : label) + ' API key'} className="min-w-0 flex-[1_1_240px]">
          <TextInput id={service + '-new-key'} name={service + '-key'} required type="password" autoComplete="new-password" spellCheck={false} />
        </Field>
      )}
    </div>
  )
}

export function LanguageModel({ model, change, credential, editable }: {
  model: Model; change: (model: Model) => void; credential: ReactNode; editable: boolean
}) {
  const enabled = model.provider !== 'off'
  return (
    <Group title="Language model" note="The language model explains cases and answers questions using the ledger entries attached to each case.">
      <div className="flex flex-wrap items-end gap-[12px]">
        <Field label="API protocol" htmlFor="model-protocol" className="min-w-0 flex-[1_1_240px]">
          <Select id="model-protocol" value={model.provider} onChange={(event) => change({ ...model, provider: event.target.value, format: model.format || 'schema' })}>
            {PROTOCOLS.map(([value, label]) => <option key={value} value={value}>{label}</option>)}
          </Select>
        </Field>
        {editable && <Button variant="outline" onClick={() => change({ provider: 'openai-chat', base_url: 'https://api.deepseek.com', model: 'deepseek-flash', format: 'json' })}>
          Use DeepSeek preset
        </Button>}
      </div>
      <Endpoint service="llm" url={model.base_url} required={enabled} setURL={(base_url) => change({ ...model, base_url })} />
      <div className="flex flex-wrap gap-[12px]">
        <Field label="Model identifier" htmlFor="model-name" className="min-w-0 flex-[1_1_240px]">
          <TextInput id="model-name" mono value={model.model} required={enabled} disabled={!enabled} onChange={(event) => change({ ...model, model: event.currentTarget.value })} />
        </Field>
        <Field label="Response format" htmlFor="model-format" className="min-w-0 flex-[1_1_200px]">
          <Select id="model-format" disabled={!enabled} value={model.format || 'schema'} onChange={(event) => change({ ...model, format: event.target.value })}>
            <option value="schema">JSON schema</option><option value="json">JSON object</option><option value="prompt">Prompt instructions</option>
          </Select>
        </Field>
      </div>
      {enabled ? credential : <p className="m-0 text-caption text-ink-muted">Saving with the language model off clears its saved endpoint, model and API key.</p>}
    </Group>
  )
}
