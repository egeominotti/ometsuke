import type { components } from '@/api/generated/schema'
import { Field, Select, TextInput, type TextInputProps } from '@/components/Field'

type S = components['schemas']
export type Channel = S['AlertChannel']
export type Settings = S['AlertChannelSettings']
export type Update = S['AlertChannelUpdate']
export const CHANNELS = ['webhook', 'email', 'telegram'] as const
export const NAMES = { webhook: 'Webhook', email: 'Email', telegram: 'Telegram' } satisfies Record<Channel, string>
export const LABELS = { webhook: 'webhook', email: 'email', telegram: 'Telegram' } satisfies Record<Channel, string>

function Input({ name, label, ...props }: TextInputProps & { name: keyof Update; label: string }) {
  const id = 'alert-' + name
  return (
    <Field htmlFor={id} label={label} className="min-w-0">
      <TextInput {...props} id={id} name={name} mono autoComplete="off" spellCheck={false} />
    </Field>
  )
}

export function ChannelFields({ settings, enabled }: { settings: Settings; enabled: boolean }) {
  const required = enabled && !settings.configured
  if (settings.channel === 'webhook') return <Input name="webhook_url" label="Webhook URL" type="password" required={required} />
  if (settings.channel === 'telegram')
    return (
      <div className="grid gap-[12px] sm:grid-cols-2">
        <Input name="bot_token" label="Bot token" type="password" required={required} />
        <Input name="chat_id" label="Chat ID" required={required} />
      </div>
    )
  return (
    <div className="grid gap-[12px] sm:grid-cols-2">
      <Input name="smtp_host" label="SMTP host" required={required} />
      <Input name="smtp_port" label="SMTP port" type="number" min={1} max={65535} defaultValue={settings.configured ? '' : 587} />
      <Field htmlFor="alert-smtp-mode" label="SMTP security" className="sm:col-span-2">
        <Select id="alert-smtp-mode" name="smtp_mode" defaultValue={settings.configured ? '' : 'starttls'}>
          {settings.configured && <option value="">Keep saved mode</option>}
          <option value="starttls">STARTTLS</option>
          <option value="tls">Implicit TLS</option>
          <option value="loopback">Plaintext on loopback</option>
        </Select>
      </Field>
      <Input name="smtp_user" label="SMTP username" />
      <Input name="smtp_password" label="SMTP password" type="password" />
      <Input name="from" label="From address" type="email" required={required} />
      <Input name="to" label="To address" type="email" required={required} />
    </div>
  )
}

/** Blank fields leave the corresponding value in the operator's private configuration. */
export function channelUpdate(form: HTMLFormElement, settings: Settings, enabled: boolean, remove: boolean): Update {
  if (remove) return { expected_revision: settings.revision, enabled: false, remove: true }
  const data = new FormData(form)
  const update: Update = { expected_revision: settings.revision, enabled }
  for (const key of ['webhook_url', 'smtp_host', 'smtp_user', 'smtp_password', 'from', 'to', 'bot_token', 'chat_id'] as const) {
    const field = data.get(key)
    if (typeof field !== 'string') continue
    const value = key === 'smtp_password' ? field : field.trim()
    if (value) update[key] = value
  }
  const port = data.get('smtp_port')
  if (port) update.smtp_port = Number(port)
  const mode = data.get('smtp_mode')
  if (mode === 'starttls' || mode === 'tls' || mode === 'loopback') update.smtp_mode = mode
  return update
}
