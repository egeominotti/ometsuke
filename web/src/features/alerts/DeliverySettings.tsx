import { useQueryClient } from '@tanstack/react-query'
import { type FormEvent, useRef, useState } from 'react'
import { ProblemError } from '@/api/client'
import type { components } from '@/api/generated/schema'
import { messageOf } from '@/api/hooks/loadable'
import { useOperatorAccess } from '@/api/hooks/useOperatorAccess'
import { useClient } from '@/api/provider'
import { Button } from '@/components/Button'
import { Checkbox, Field, TextInput } from '@/components/Field'
import { Panel } from '@/components/Panel'
import { StatePanel } from '@/components/StatePanel'
import { printable } from '@/domain/ids'

type Settings = components['schemas']['AlertSettings']
type View = components['schemas']['AlertOverview']
const queryKey = ['pending', 'alerts'] as const

function DeliveryForm({ settings, close }: { settings: Settings; close: (saved: boolean) => void }) {
  const client = useClient()
  const cache = useQueryClient()
  const [enabled, setEnabled] = useState(settings.enabled)
  const [url, setUrl] = useState('')
  const [remove, setRemove] = useState(false)
  const [saving, setSaving] = useState(false)
  const [conflict, setConflict] = useState(false)
  const [refreshing, setRefreshing] = useState(false)
  const [error, setError] = useState('')
  const busy = useRef(false)
  async function save(event: FormEvent) {
    event.preventDefault()
    if (busy.current || conflict) return
    busy.current = true
    setSaving(true)
    setError('')
    try {
      const destination = remove ? '' : url.trim() || undefined
      const update = await client.alerts.update({ enabled, webhook_url: destination, expected_revision: settings.revision })
      await cache.cancelQueries({ queryKey })
      cache.setQueryData<View>(queryKey, (old) => old && { ...old, settings: update })
      close(true)
      void cache.invalidateQueries({ queryKey })
    } catch (failure) {
      if (failure instanceof ProblemError && failure.problem.status === 409) {
        setConflict(true)
        void cache.invalidateQueries({ queryKey })
      } else setError(messageOf(failure))
    } finally {
      busy.current = false
      setSaving(false)
    }
  }
  async function reviewCurrent() {
    setRefreshing(true)
    setError('')
    try {
      await cache.cancelQueries({ queryKey })
      await cache.fetchQuery({ queryKey, queryFn: () => client.alerts.read(), staleTime: 0 })
      close(false)
    } catch (failure) {
      setError(messageOf(failure))
    } finally {
      setRefreshing(false)
    }
  }
  return <form onSubmit={(e) => void save(e)} className="flex w-full max-w-[560px] flex-col items-start gap-[12px]">
    <label htmlFor="alert-delivery-enabled" className="flex items-start gap-[8px]">
      <Checkbox id="alert-delivery-enabled" checked={enabled} disabled={saving || conflict || remove} onChange={(e) => setEnabled(e.currentTarget.checked)} />Enable webhook delivery
    </label>
    {!enabled && settings.destination_host && <label htmlFor="alert-remove" className="flex items-start gap-[8px]">
      <Checkbox id="alert-remove" checked={remove} disabled={saving || conflict} onChange={(e) => { setRemove(e.currentTarget.checked); setUrl('') }} />Remove saved webhook
    </label>}
    {!remove && <Field htmlFor="alert-webhook" label="Webhook URL" className="w-full">
      <TextInput id="alert-webhook" type="password" autoComplete="off" spellCheck={false} mono value={url}
        aria-describedby="alert-webhook-hint" required={enabled && !settings.destination_host} readOnly={saving || conflict}
        onChange={(e) => setUrl(e.currentTarget.value)} />
      <span id="alert-webhook-hint" className="text-caption text-ink-muted">{settings.destination_host
        ? 'Leave blank to keep the saved URL.' : 'Enter the receiving service’s webhook URL.'}</span>
    </Field>}
    {conflict && <p role="alert" className="m-0 text-warning">Delivery settings changed while this form was open. Review the current settings before editing again.</p>}
    <div className="flex flex-wrap items-center gap-[12px]">
      {conflict && <Button variant="primary" disabled={refreshing} onClick={() => void reviewCurrent()}>Review current settings</Button>}
      <Button type="submit" variant={conflict ? 'outline' : 'primary'} disabled={saving || conflict}>Save delivery settings</Button>
      <Button variant="outline" disabled={saving || refreshing} onClick={() => close(false)}>Cancel</Button>
    </div>
    {saving && <span role="status">Saving settings…</span>}
    {error && <p role="alert" className="m-0 text-danger">{error}</p>}
  </form>
}

export function DeliverySettings({ settings }: { settings: Settings }) {
  const access = useOperatorAccess()
  const [editing, setEditing] = useState<Settings>()
  const shown = editing ?? settings
  const [saved, setSaved] = useState(false)
  const editButton = useRef<HTMLButtonElement>(null)
  function close(wasSaved: boolean) {
    setEditing(undefined)
    setSaved(wasSaved)
    requestAnimationFrame(() => editButton.current?.focus())
  }
  return <Panel as="section" aria-label="Webhook delivery" className="flex flex-col items-start gap-[12px] p-[20px]">
    <h2 className="m-0 text-subtitle">Webhook delivery</h2>
    <div className="flex max-w-full flex-wrap items-baseline gap-[12px]">
      <span className="text-label text-ink-muted uppercase">Status</span><span>{shown.enabled ? 'On' : 'Off'}</span>
      <span className="text-label text-ink-muted uppercase">Destination host</span><span className="wrap-anywhere">{printable(shown.destination_host) || 'None configured'}</span>
    </div>
    {access.isError ? <StatePanel state="error" onRetry={() => void access.refetch()}>{messageOf(access.error)}</StatePanel>
      : access.data ? (editing ? <DeliveryForm settings={editing} close={close} />
        : <Button ref={editButton} variant="outline" onClick={() => { setSaved(false); setEditing(settings) }}>Edit delivery</Button>)
      : !access.isPending && <p className="m-0 text-ink-muted">Open the operator link printed by Ometsuke to edit delivery settings.</p>}
    {saved && <span role="status">Delivery settings saved.</span>}
  </Panel>
}
