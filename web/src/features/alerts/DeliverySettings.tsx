import { useQueryClient } from '@tanstack/react-query'
import { type FormEvent, useRef, useState } from 'react'
import { ProblemError } from '@/api/client'
import type { components } from '@/api/generated/schema'
import { OPEN_THE_LINK, messageOf } from '@/api/hooks/loadable'
import { useAuthIdentity } from '@/api/hooks/useAuthIdentity'
import { useOperatorAccess } from '@/api/hooks/useOperatorAccess'
import { useClient } from '@/api/provider'
import { Button } from '@/components/Button'
import { Checkbox } from '@/components/Field'
import { Panel } from '@/components/Panel'
import { StatePanel } from '@/components/StatePanel'
import { printable } from '@/domain/ids'
import { CHANNELS, ChannelFields, LABELS, NAMES, channelUpdate, type Channel, type Settings, type Update } from './ChannelFields'

type View = components['schemas']['AlertOverview']
const queryKey = ['pending', 'alerts'] as const

function settingsFor(view: View, channel: Channel): Settings {
  const current = view.channels?.find((item) => item.channel === channel)
  if (current) return current
  if (channel === 'webhook') return { ...view.settings, channel, configured: Boolean(view.settings.destination_host) }
  return { channel, configured: false, enabled: false, destination_host: '', revision: '' }
}

interface FormProps {
  settings: Settings
  writable: boolean
  busy: boolean
  conflict: boolean
  onEdit: () => void
  review: () => void
  save: (update: Update) => void
}

function DeliveryForm({ settings, writable, busy, conflict, onEdit, review, save }: FormProps) {
  const [enabled, setEnabled] = useState(settings.enabled)
  const [remove, setRemove] = useState(false)
  const channel = LABELS[settings.channel]
  const locked = !writable || busy || conflict
  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (!locked) save(channelUpdate(event.currentTarget, settings, enabled, remove))
  }
  return (
    <form
      aria-label={NAMES[settings.channel] + ' settings'}
      onSubmit={submit}
      onChange={onEdit}
      className="flex w-full max-w-[560px] flex-col items-start gap-[12px]"
    >
      <div className="flex max-w-full flex-wrap items-baseline gap-[12px]">
        <span className="text-label text-ink-muted uppercase">Destination host</span>
        <span className="wrap-anywhere">{printable(settings.destination_host) || 'None configured'}</span>
      </div>
      <fieldset disabled={locked} className="m-0 flex w-full min-w-0 box-border flex-col gap-[12px] border-0 p-0">
        <label className="flex items-start gap-[8px]">
          <Checkbox checked={enabled} disabled={remove} onChange={(e) => setEnabled(e.currentTarget.checked)} />
          {`Enable ${channel} delivery`}
        </label>
        {!enabled && settings.configured && (
          <label className="flex items-start gap-[8px]">
            <Checkbox checked={remove} onChange={(e) => setRemove(e.currentTarget.checked)} />
            {`Remove saved ${channel}`}
          </label>
        )}
        {!remove && (
          <>
            <ChannelFields settings={settings} enabled={enabled} />
            {settings.configured && <span className="text-caption text-ink-muted">Leave fields blank to keep saved values.</span>}
          </>
        )}
      </fieldset>
      {conflict && (
        <>
          <p role="alert" className="m-0 text-warning">
            Delivery settings changed while this form was open. Review the current settings before editing again.
          </p>
          <Button variant="outline" disabled={busy} onClick={review}>
            Review current settings
          </Button>
        </>
      )}
      <Button type="submit" variant={writable ? 'primary' : 'outline'} disabled={locked}>
        {`Save ${channel} settings`}
      </Button>
    </form>
  )
}

export function DeliverySettings({ view }: { view: View }) {
  const client = useClient()
  const cache = useQueryClient()
  const access = useOperatorAccess()
  const auth = useAuthIdentity()
  const [channel, setChannel] = useState<Channel>('webhook')
  const [draft, setDraft] = useState<Settings>()
  const [version, setVersion] = useState(0)
  const [conflict, setConflict] = useState(false)
  const [feedback, setFeedback] = useState('')
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)
  const inFlight = useRef(false)
  const channelButton = useRef<HTMLButtonElement>(null)
  const settings = draft ?? settingsFor(view, channel)
  const legacy = view.channels === undefined
  const available = !legacy || channel === 'webhook'
  const writable = access.data === true && !access.isError && available && auth.canAdmin

  function reset() {
    setVersion((value) => value + 1)
    setDraft(undefined)
    setError('')
    setFeedback('')
    setConflict(false)
  }
  async function save(update: Update) {
    if (inFlight.current || conflict || !writable) return
    inFlight.current = true
    setDraft(settings)
    setBusy(true)
    setError('')
    setFeedback('')
    try {
      let updated: Settings
      if (legacy) {
        const old = await client.alerts.update({
          enabled: update.enabled,
          expected_revision: update.expected_revision,
          webhook_url: update.remove ? '' : update.webhook_url,
        })
        updated = { ...old, channel: 'webhook', configured: Boolean(old.destination_host) }
      } else updated = await client.alerts.updateChannel(channel, update)
      await cache.cancelQueries({ queryKey })
      cache.setQueryData<View>(
        queryKey,
        (old) =>
          old && {
            ...old,
            settings: channel === 'webhook' ? updated : old.settings,
            channels: old.channels?.map((item) => (item.channel === channel ? updated : item)),
          },
      )
      reset()
      setFeedback(NAMES[channel] + ' settings saved.')
      requestAnimationFrame(() => {
        if (document.activeElement === document.body) channelButton.current?.focus()
      })
      void cache.invalidateQueries({ queryKey })
      void cache.invalidateQueries({ queryKey: ['pending', 'audit'] })
    } catch (failure) {
      if (failure instanceof ProblemError && failure.problem.status === 409) {
        setConflict(true)
        void cache.invalidateQueries({ queryKey })
      } else {
        if (failure instanceof ProblemError && failure.problem.status === 403) void access.refetch()
        setError(messageOf(failure))
      }
    } finally {
      inFlight.current = false
      setBusy(false)
    }
  }
  async function review() {
    if (inFlight.current) return
    inFlight.current = true
    setBusy(true)
    try {
      await cache.cancelQueries({ queryKey })
      await cache.fetchQuery({ queryKey, queryFn: () => client.alerts.read(), staleTime: 0 })
      reset()
      requestAnimationFrame(() => channelButton.current?.focus())
    } catch (failure) {
      setError(messageOf(failure))
    } finally {
      inFlight.current = false
      setBusy(false)
    }
  }
  return (
    <Panel as="section" aria-label="Notification channels" className="flex flex-col items-start gap-[12px] p-[20px]">
      <h2 className="m-0 text-subtitle">Notification channels</h2>
      <div role="group" aria-label="Choose a notification channel" className="flex flex-wrap gap-[8px]">
        {CHANNELS.map((name) => (
          <Button
            key={name}
            variant="outline"
            disabled={busy}
            aria-pressed={channel === name}
            ref={channel === name ? channelButton : undefined}
            className="aria-pressed:border-live aria-pressed:text-live"
            onClick={() => {
              if (channel !== name) {
                reset()
                setChannel(name)
              }
            }}
          >
            {`${NAMES[name]} · ${settingsFor(view, name).enabled ? 'On' : 'Off'}`}
          </Button>
        ))}
      </div>
      {access.isError && (
        <StatePanel state="error" onRetry={() => void access.refetch()}>
          {messageOf(access.error)}
        </StatePanel>
      )}
      {auth.authenticated && !auth.canAdmin && (
        <p className="m-0 text-ink-muted">Changing notification settings requires the admin role (current role: {auth.identity.role}).</p>
      )}
      {!auth.authenticated && access.data === false && (
        <p className="m-0 text-ink-muted">To change notification settings, use operator access. {OPEN_THE_LINK}</p>
      )}
      {!available && <p className="m-0 text-ink-muted">This server supports webhook delivery only.</p>}
      <DeliveryForm
        key={channel + settings.revision + String(version)}
        settings={settings}
        writable={writable}
        busy={busy}
        conflict={conflict}
        onEdit={() => {
          setDraft(settings)
          setFeedback('')
        }}
        review={() => void review()}
        save={(update) => void save(update)}
      />
      {busy && <span role="status">Updating settings…</span>}
      {feedback && <span role="status">{feedback}</span>}
      {error && (
        <p role="alert" className="m-0 text-danger">
          {error}
        </p>
      )}
    </Panel>
  )
}
