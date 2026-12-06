import { useState } from 'react'
import type { components } from '@/api/generated/schema'
import { Checkbox, Field, Select, TextInput, type TextInputProps } from '@/components/Field'

type S = components['schemas']
export type Channel = S['AlertChannel']
export type Settings = S['AlertChannelSettings']
export type Update = S['AlertChannelUpdate']
export const CHANNELS = ['webhook', 'email', 'telegram', 'slack', 'pagerduty', 'syslog', 'otlp'] as const
export const NAMES = {
  webhook: 'Webhook',
  email: 'Email',
  telegram: 'Telegram',
  slack: 'Slack',
  pagerduty: 'PagerDuty',
  syslog: 'Syslog',
  otlp: 'OTLP',
} satisfies Record<Channel, string>
export const LABELS = {
  webhook: 'webhook',
  email: 'email',
  telegram: 'Telegram',
  slack: 'Slack',
  pagerduty: 'PagerDuty',
  syslog: 'Syslog',
  otlp: 'OTLP',
} satisfies Record<Channel, string>

function Input({ name, label, ...props }: TextInputProps & { name: keyof Update; label: string }) {
  const id = 'alert-' + name
  return (
    <Field htmlFor={id} label={label} className="min-w-0">
      <TextInput {...props} id={id} name={name} mono autoComplete="off" spellCheck={false} />
    </Field>
  )
}

export function ChannelFields({ settings, enabled }: { settings: Settings; enabled: boolean }) {
  const [clearAuth, setClearAuth] = useState(false)
  const required = enabled && !settings.configured
  if (settings.channel === 'webhook') return <Input name="webhook_url" label="Webhook URL" type="password" required={required} />
  if (settings.channel === 'telegram')
    return (
      <div className="grid gap-[12px] sm:grid-cols-2">
        <Input name="bot_token" label="Bot token" type="password" required={required} />
        <Input name="chat_id" label="Chat ID" required={required} />
      </div>
    )
  if (settings.channel === 'slack') return <Input name="slack_webhook_url" label="Slack webhook URL" type="password" required={required} />
  if (settings.channel === 'pagerduty')
    return (
      <div className="grid gap-[12px] sm:grid-cols-2">
        <Input name="pagerduty_routing_key" label="Routing key" type="password" required={required} />
        <Input name="pagerduty_endpoint" label="Events endpoint (optional)" placeholder="https://events.pagerduty.com/v2/enqueue" />
      </div>
    )
  if (settings.channel === 'syslog')
    return (
      <div className="grid gap-[12px] sm:grid-cols-2">
        <Input name="syslog_host" label="Syslog host" required={required} />
        <Input name="syslog_port" label="Syslog port" type="number" min={1} max={65535} defaultValue={settings.configured ? '' : 6514} />
        <Field htmlFor="alert-syslog-tls" label="Syslog transport" className="sm:col-span-2">
          <Select id="alert-syslog-tls" name="syslog_tls" defaultValue={settings.configured ? '' : 'true'}>
            {settings.configured && <option value="">Keep saved transport</option>}
            <option value="true">TCP with TLS (RFC 5424)</option>
            <option value="false">Plaintext TCP (RFC 5424)</option>
          </Select>
        </Field>
      </div>
    )
  if (settings.channel === 'otlp')
    return (
      <div className="grid gap-[12px] sm:grid-cols-2">
        <Input name="otlp_endpoint" label="OTLP/HTTP logs endpoint" required={required} />
        <Input name="otlp_bearer_token" label="Bearer token (optional)" type="password" disabled={clearAuth} />
        {settings.configured && (
          <label htmlFor="alert-clear-otlp-token" className="flex items-start gap-[8px] sm:col-span-2">
            <Checkbox
              id="alert-clear-otlp-token"
              name="clear_otlp_bearer_token"
              value="1"
              checked={clearAuth}
              onChange={(e) => setClearAuth(e.currentTarget.checked)}
            />
            Clear saved bearer token
          </label>
        )}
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
      <Input name="smtp_user" label="SMTP username" disabled={clearAuth} />
      <Input name="smtp_password" label="SMTP password" type="password" disabled={clearAuth} />
      {settings.configured && (
        <label htmlFor="alert-clear-smtp-auth" className="flex items-start gap-[8px] sm:col-span-2">
          <Checkbox
            id="alert-clear-smtp-auth"
            name="clear_smtp_credentials"
            value="1"
            checked={clearAuth}
            onChange={(e) => setClearAuth(e.currentTarget.checked)}
          />
          Clear saved SMTP username and password
        </label>
      )}
      <Input name="from" label="From address" type="email" required={required} />
      <Input name="to" label="To address" type="email" required={required} />
    </div>
  )
}

const STRING_KEYS = [
  'webhook_url',
  'smtp_host',
  'smtp_user',
  'smtp_password',
  'from',
  'to',
  'bot_token',
  'chat_id',
  'slack_webhook_url',
  'pagerduty_routing_key',
  'pagerduty_endpoint',
  'syslog_host',
  'otlp_endpoint',
  'otlp_bearer_token',
] as const

/** Blank fields leave the corresponding value in the operator's private configuration. */
export function channelUpdate(form: HTMLFormElement, settings: Settings, enabled: boolean, remove: boolean): Update {
  if (remove) return { expected_revision: settings.revision, enabled: false, remove: true }
  const data = new FormData(form)
  const update: Update = { expected_revision: settings.revision, enabled }
  const clearSmtp = data.get('clear_smtp_credentials') === '1'
  const clearOtlp = data.get('clear_otlp_bearer_token') === '1'
  for (const key of STRING_KEYS) {
    if (clearSmtp && (key === 'smtp_user' || key === 'smtp_password')) continue
    if (clearOtlp && key === 'otlp_bearer_token') continue
    const field = data.get(key)
    if (typeof field !== 'string') continue
    const value = key === 'smtp_password' || key === 'otlp_bearer_token' ? field : field.trim()
    if (value) update[key] = value
  }
  if (clearSmtp) {
    update.smtp_user = ''
    update.smtp_password = ''
  }
  if (clearOtlp) {
    update.otlp_bearer_token = ''
  }
  const port = data.get('smtp_port')
  if (port) update.smtp_port = Number(port)
  const mode = data.get('smtp_mode')
  if (mode === 'starttls' || mode === 'tls' || mode === 'loopback') update.smtp_mode = mode
  const syslogPort = data.get('syslog_port')
  if (syslogPort) update.syslog_port = Number(syslogPort)
  const syslogTls = data.get('syslog_tls')
  if (syslogTls === 'true' || syslogTls === 'false') update.syslog_tls = syslogTls === 'true'
  return update
}
